package otari

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// sseDecoder is a Server-Sent-Events decoder over a raw HTTP response body.
//
// The generated client buffers full responses and cannot stream, so streaming
// is hand-written here. This decoder mirrors the official openai-go
// packages/ssestream eventStreamDecoder: it scans line by line, accumulates
// "data:" lines into the current event's payload, records the "event:" name,
// ignores ":"-comments and unknown fields, and dispatches an event on a blank
// line. The gateway emits single-line events, but mirroring openai-go's
// framing keeps the decoder robust to multi-line data and named events.
type sseDecoder struct {
	rc  io.ReadCloser
	scn *bufio.Scanner
	evt sseEvent
	err error
}

// sseEvent is one decoded SSE event: an optional event name and the raw data
// payload (newline-joined when the event spanned multiple "data:" lines).
type sseEvent struct {
	Type string
	Data []byte
}

// newSSEDecoder builds a decoder over res.Body. The buffer is enlarged the same
// way openai-go does so large single-line JSON events are not truncated.
func newSSEDecoder(res *http.Response) *sseDecoder {
	scn := bufio.NewScanner(res.Body)
	scn.Buffer(nil, bufio.MaxScanTokenSize<<9)
	return &sseDecoder{rc: res.Body, scn: scn}
}

// Next advances to the next event, returning false at end-of-stream or on error.
// Mirrors openai-go's eventStreamDecoder.Next framing.
func (d *sseDecoder) Next() bool {
	if d.err != nil {
		return false
	}

	event := ""
	data := bytes.NewBuffer(nil)

	for d.scn.Scan() {
		txt := d.scn.Bytes()

		// A blank line dispatches the accumulated event.
		if len(txt) == 0 {
			d.evt = sseEvent{Type: event, Data: data.Bytes()}
			return true
		}

		// Split "field: value"; consume a single optional leading space.
		name, value, _ := bytes.Cut(txt, []byte(":"))
		if len(value) > 0 && value[0] == ' ' {
			value = value[1:]
		}

		switch string(name) {
		case "":
			// ": comment" line — ignore.
			continue
		case "event":
			event = string(value)
		case "data":
			if _, err := data.Write(value); err != nil {
				d.err = err
				break
			}
			if _, err := data.WriteRune('\n'); err != nil {
				d.err = err
				break
			}
		}
	}

	if d.scn.Err() != nil {
		d.err = d.scn.Err()
	}
	return false
}

// Event returns the most recently decoded event.
func (d *sseDecoder) Event() sseEvent { return d.evt }

// Close closes the underlying response body.
func (d *sseDecoder) Close() error { return d.rc.Close() }

// Err returns the terminal decode error, if any.
func (d *sseDecoder) Err() error { return d.err }

// eventData returns the trimmed payload of an event, dropping the trailing
// newline the decoder appends. Returns ("", true) for the [DONE] sentinel.
func eventData(e sseEvent) (payload []byte, done bool) {
	p := bytes.TrimRight(e.Data, "\n")
	if bytes.HasPrefix(p, []byte("[DONE]")) {
		return nil, true
	}
	return p, false
}

// streamKind selects the terminal rules consumeSSE applies to a stream.
type streamKind int

const (
	// streamChat is /chat/completions: ends with [DONE], or at EOF once a
	// choice has reported a finish_reason.
	streamChat streamKind = iota
	// streamResponses is /responses: ends with [DONE], or at a
	// response.completed, response.incomplete or response.failed event.
	streamResponses
	// streamMessages is /messages: ends at message_stop (or [DONE]).
	streamMessages
)

// errStreamTruncated is the cause of the ProviderError returned when a stream
// closes cleanly before reaching its terminal event.
var errStreamTruncated = errors.New("stream ended before completion; the response was truncated")

// startSSE sends optional response metadata before decoding any events.
func startSSE[T any](
	ctx context.Context,
	c *Client,
	kind streamKind,
	path string,
	prepare func() (any, error),
	decode func([]byte) (T, error),
	withMetadata bool,
) (<-chan T, <-chan error, <-chan ResponseMetadata) {
	events := make(chan T)
	errs := make(chan error, 1)
	var metadata chan ResponseMetadata
	if withMetadata {
		metadata = make(chan ResponseMetadata, 1)
	}

	go func() {
		defer close(events)
		defer close(errs)

		body, err := prepare()
		var resp *http.Response
		if err == nil {
			resp, err = c.doRaw(ctx, "POST", path, body, true, "")
		}
		if metadata != nil {
			if resp != nil {
				metadata <- responseMetadata(resp.Header)
			}
			close(metadata)
		}
		if err != nil {
			errs <- err
			return
		}
		if resp.StatusCode >= http.StatusBadRequest {
			errBody, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			errs <- mapHTTPError(resp.StatusCode, resp.Header, errBody, "")
			return
		}

		if err := consumeSSE(ctx, resp, kind, func(payload []byte) error {
			event, err := decode(payload)
			if err != nil {
				return err
			}
			select {
			case events <- event:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}); err != nil {
			// A stream error belongs to this call: carry its request ID.
			if oe, ok := AsOtariError(err); ok && oe.RequestID == "" {
				oe.RequestID = validHeaderID(resp.Header.Get(headerRequestID))
			}
			errs <- err
		}
	}()

	return events, errs, metadata
}

// consumeSSE decodes events and hands each payload to onEvent until the stream
// reaches the terminal point for its kind. It returns nil only for a stream
// that completed; every other ending is an error:
//
//   - an error event ends the stream with a ProviderError carrying only the
//     gateway's message (anything after it, including [DONE], is not read);
//   - a clean EOF before the terminal event is a truncation ProviderError;
//   - a transport failure while reading is a ProviderError, except a
//     client-side timeout, which is a *RequestTimeoutError;
//   - when ctx is done, ctx.Err() is returned (context.Canceled or
//     context.DeadlineExceeded), never success.
//
// The response body is closed on every path.
func consumeSSE(ctx context.Context, resp *http.Response, kind streamKind, onEvent func([]byte) error) error {
	dec := newSSEDecoder(resp)
	defer func() { _ = dec.Close() }()

	finished := false // chat only: a choice reported a finish_reason
	for dec.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
		evt := dec.Event()
		payload, done := eventData(evt)
		if done {
			return nil
		}
		if evt.Type == "error" {
			if err := streamError(payload); err != nil {
				return err
			}
			return newProviderError(providerName, errors.New(defaultStreamErrorMessage))
		}
		if len(payload) == 0 {
			continue
		}
		if err := streamError(payload); err != nil {
			return err
		}

		var terminal bool
		switch kind {
		case streamChat:
			if hasFinishReason(payload) {
				finished = true
			}
		case streamResponses:
			switch eventType(payload) {
			case "response.completed", "response.incomplete", "response.failed":
				// response.failed is a protocol event: it is delivered to the
				// caller like any other and ends the stream without an error.
				terminal = true
			}
		case streamMessages:
			if evt.Type == "ping" {
				continue
			}
			switch eventType(payload) {
			case "ping":
				continue
			case "message_stop":
				terminal = true
			}
		}

		if err := onEvent(payload); err != nil {
			return err
		}
		if terminal {
			return nil
		}
	}

	// The request carries ctx, so a cancelled or expired context surfaces as
	// a read error or an early EOF; report the context's own error instead.
	if err := ctx.Err(); err != nil {
		return err
	}
	if derr := dec.Err(); derr != nil {
		// An SDK timer (StreamHeaders, StreamIdle) or the caller's own
		// http.Client.Timeout ended the read.
		if rte := classifyTimeout(ctx, derr, TimeoutPhaseTotal); rte != nil {
			return rte
		}
		return newProviderError(providerName, derr)
	}
	if kind == streamChat && finished {
		return nil
	}
	return newProviderError(providerName, errStreamTruncated)
}

// defaultStreamErrorMessage is used when an error event carries no usable
// message.
const defaultStreamErrorMessage = "An error occurred during streaming"

// streamError returns a ProviderError when an SSE payload reports a failure,
// which is how the gateway reports an error after the response status has
// already been sent. A failure is a top-level "error" object (its "message"
// is used) or a top-level "type" of "error" (the OpenAI-style passthrough, whose
// top-level "message" is used). It returns nil for any other payload.
//
// Only the gateway's message (and a well-formed "code") is kept; the raw
// payload never reaches the error.
func streamError(payload []byte) error {
	var event struct {
		Type    string          `json:"type"`
		Message json.RawMessage `json:"message"`
		Code    json.RawMessage `json:"code"`
		Error   *struct {
			Message json.RawMessage `json:"message"`
			Code    json.RawMessage `json:"code"`
		} `json:"error"`
	}
	if json.Unmarshal(payload, &event) != nil {
		return nil
	}
	var rawMessage, rawCode json.RawMessage
	switch {
	case event.Error != nil:
		rawMessage, rawCode = event.Error.Message, event.Error.Code
		if len(rawCode) == 0 {
			rawCode = event.Code
		}
	case event.Type == "error":
		rawMessage, rawCode = event.Message, event.Code
	default:
		return nil
	}
	var message string
	if json.Unmarshal(rawMessage, &message) != nil || message == "" {
		message = defaultStreamErrorMessage
	}
	perr := newProviderError(providerName, errors.New(message))
	perr.GatewayCode = validGatewayCode(jsonStringOrEmpty(rawCode))
	return perr
}

// eventType returns the top-level "type" field of a JSON payload, or "".
func eventType(payload []byte) string {
	var event struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(payload, &event) != nil {
		return ""
	}
	return event.Type
}

// hasFinishReason reports whether any choice in a chat completion chunk has a
// non-null finish_reason.
func hasFinishReason(payload []byte) bool {
	var chunk struct {
		Choices []struct {
			FinishReason *string `json:"finish_reason"`
		} `json:"choices"`
	}
	if json.Unmarshal(payload, &chunk) != nil {
		return false
	}
	for _, choice := range chunk.Choices {
		if choice.FinishReason != nil && *choice.FinishReason != "" {
			return true
		}
	}
	return false
}

// errStreamDecode is the fixed cause of a stream event decode failure.
var errStreamDecode = errors.New("failed to decode stream event")

// jsonUnmarshal decodes an SSE payload into v, wrapping decode failures as a
// provider error. The error keeps only structural decoder details (offset,
// JSON kind, target type), never the payload, since the decoder's own message
// can quote payload bytes.
func jsonUnmarshal(payload []byte, v any) error {
	err := json.Unmarshal(payload, v)
	if err == nil {
		return nil
	}
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntaxErr):
		err = fmt.Errorf("%w: invalid JSON at offset %d", errStreamDecode, syntaxErr.Offset)
	case errors.As(err, &typeErr):
		err = fmt.Errorf("%w: cannot decode JSON %s into %s at offset %d",
			errStreamDecode, typeErr.Value, typeErr.Type, typeErr.Offset)
	default:
		err = errStreamDecode
	}
	return newProviderError(providerName, err)
}
