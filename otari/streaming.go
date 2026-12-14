package otari

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

// startSSE sends optional response metadata before decoding any events.
func startSSE[T any](
	ctx context.Context,
	c *Client,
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
			resp, err = c.doRaw(ctx, "POST", path, body, true)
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

		if err := consumeSSE(resp, func(payload []byte) error {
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
			errs <- err
		}
	}()

	return events, errs, metadata
}

// consumeSSE decodes events until the stream ends or sends [DONE]. An error
// event sent after the stream opens ends it with a ProviderError.
func consumeSSE(resp *http.Response, onEvent func([]byte) error) error {
	dec := newSSEDecoder(resp)
	defer func() { _ = dec.Close() }()

	for dec.Next() {
		payload, done := eventData(dec.Event())
		if done {
			return nil
		}
		if len(payload) == 0 {
			continue
		}
		if err := streamError(payload); err != nil {
			return err
		}
		if err := onEvent(payload); err != nil {
			return err
		}
	}
	if derr := dec.Err(); derr != nil {
		return newProviderError(providerName, derr)
	}
	return nil
}

// streamError returns a ProviderError when an SSE payload carries a top-level
// "error" object, which is how the gateway reports a failure after the response
// status has already been sent. It returns nil for any other payload.
func streamError(payload []byte) error {
	var event struct {
		Error *struct {
			Message json.RawMessage `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(payload, &event) != nil || event.Error == nil {
		return nil
	}
	var message string
	if json.Unmarshal(event.Error.Message, &message) != nil || message == "" {
		message = "An error occurred during streaming"
	}
	return newProviderError(providerName, errors.New(message))
}

// jsonUnmarshal decodes an SSE payload into v, wrapping decode failures as a
// provider error.
func jsonUnmarshal(payload []byte, v any) error {
	if err := json.Unmarshal(payload, v); err != nil {
		return newProviderError(providerName, err)
	}
	return nil
}
