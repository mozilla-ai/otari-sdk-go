package otari

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// sseServer serves body as an event stream and returns a client for it.
func sseServer(t *testing.T, handler http.HandlerFunc, opts ...Option) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	client, err := New(append([]Option{WithBaseURL(srv.URL), WithOtariKey("k")}, opts...)...)
	require.NoError(t, err)
	return client
}

func staticSSE(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, body)
	}
}

// collectStream drains a stream of the given kind and returns a short label for
// every delivered event plus the stream's terminal error.
func collectStream(ctx context.Context, t *testing.T, c *Client, kind streamKind) ([]string, error) {
	t.Helper()
	var got []string
	var errs <-chan error
	switch kind {
	case streamChat:
		var chunks <-chan ChatCompletionChunk
		chunks, errs = c.CompletionStream(ctx, CompletionParams{Model: "m", Messages: []Message{{Role: RoleUser, Content: "hi"}}})
		for chunk := range chunks {
			got = append(got, chunk.ID)
		}
	case streamResponses:
		var events <-chan map[string]any
		events, errs = c.ResponseStream(ctx, ResponseParams{Model: "m", Input: "hi"})
		for evt := range events {
			got = append(got, fmt.Sprint(evt["type"]))
		}
	case streamMessages:
		var events <-chan map[string]any
		events, errs = c.MessageStream(ctx, MessageParams{Model: "m", Messages: []map[string]any{{"role": "user", "content": "hi"}}, MaxTokens: 16})
		for evt := range events {
			got = append(got, fmt.Sprint(evt["type"]))
		}
	}
	var all []error
	for err := range errs {
		all = append(all, err)
	}
	require.LessOrEqual(t, len(all), 1, "a stream reports at most one error")
	if len(all) == 0 {
		return got, nil
	}
	return got, all[0]
}

func TestStreamTerminalRules(t *testing.T) {
	t.Parallel()

	const (
		chatDelta    = `data: {"id":"c1","choices":[{"index":0,"delta":{"content":"hi"},"finish_reason":null}]}` + "\n\n"
		chatFinish   = `data: {"id":"c2","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}` + "\n\n"
		chatUsage    = `data: {"id":"c3","choices":[],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}` + "\n\n"
		done         = "data: [DONE]\n\n"
		respCreated  = "event: response.created\ndata: {\"type\":\"response.created\"}\n\n"
		respDelta    = "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"hi\"}\n\n"
		respDone     = "event: response.completed\ndata: {\"type\":\"response.completed\"}\n\n"
		respFailed   = "event: response.failed\ndata: {\"type\":\"response.failed\",\"response\":{\"status\":\"failed\"}}\n\n"
		respIncompl  = "event: response.incomplete\ndata: {\"type\":\"response.incomplete\"}\n\n"
		msgStart     = "event: message_start\ndata: {\"type\":\"message_start\"}\n\n"
		msgDelta     = "event: content_block_delta\ndata: {\"type\":\"content_block_delta\"}\n\n"
		msgStop      = "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
		msgPing      = "event: ping\ndata: {\"type\":\"ping\"}\n\n"
		keepalive    = ": keepalive\n\n"
		gatewayError = `{"error":{"message":"upstream failed","type":"server_error"}}`
	)

	tests := []struct {
		name    string
		kind    streamKind
		body    string
		want    []string
		wantErr string // empty: success
	}{
		{name: "chat done", kind: streamChat, body: chatDelta + chatFinish + done, want: []string{"c1", "c2"}},
		{name: "chat EOF after finish_reason", kind: streamChat, body: chatDelta + chatFinish + chatUsage, want: []string{"c1", "c2", "c3"}},
		{name: "chat early EOF", kind: streamChat, body: chatDelta, want: []string{"c1"}, wantErr: "truncated"},
		{name: "chat empty body", kind: streamChat, body: "", wantErr: "truncated"},
		{name: "chat error then done", kind: streamChat, body: chatDelta + "data: " + gatewayError + "\n\n" + done + chatFinish, want: []string{"c1"}, wantErr: "upstream failed"},
		{name: "chat ignores events after done", kind: streamChat, body: chatDelta + done + chatFinish, want: []string{"c1"}},
		{name: "chat keepalive comment ignored", kind: streamChat, body: keepalive + chatDelta + keepalive + done, want: []string{"c1"}},

		{name: "responses done", kind: streamResponses, body: respCreated + respDelta + respDone + done, want: []string{"response.created", "response.output_text.delta", "response.completed"}},
		{name: "responses EOF after completed", kind: streamResponses, body: respCreated + respDone, want: []string{"response.created", "response.completed"}},
		{name: "responses stops at completed", kind: streamResponses, body: respDone + respDelta + "event: error\ndata: " + gatewayError + "\n\n", want: []string{"response.completed"}},
		{name: "responses EOF after incomplete", kind: streamResponses, body: respCreated + respIncompl, want: []string{"response.created", "response.incomplete"}},
		{name: "responses failed is yielded", kind: streamResponses, body: respCreated + respFailed + done, want: []string{"response.created", "response.failed"}},
		{name: "responses early EOF", kind: streamResponses, body: respCreated + respDelta, want: []string{"response.created", "response.output_text.delta"}, wantErr: "truncated"},
		{name: "responses error event", kind: streamResponses, body: respCreated + "event: error\ndata: " + gatewayError + "\n\n", want: []string{"response.created"}, wantErr: "upstream failed"},
		{name: "responses passthrough error", kind: streamResponses, body: respCreated + "event: error\ndata: {\"type\":\"error\",\"code\":\"server_error\",\"message\":\"passthrough failed\"}\n\n" + done, want: []string{"response.created"}, wantErr: "passthrough failed"},
		{name: "responses unnamed passthrough error", kind: streamResponses, body: "data: {\"type\":\"error\",\"message\":\"passthrough failed\"}\n\n", wantErr: "passthrough failed"},
		{name: "responses error event without body", kind: streamResponses, body: "event: error\ndata: {}\n\n" + respDone, wantErr: "An error occurred during streaming"},

		{name: "messages EOF after message_stop", kind: streamMessages, body: msgStart + msgDelta + msgStop, want: []string{"message_start", "content_block_delta", "message_stop"}},
		{name: "messages stops at message_stop", kind: streamMessages, body: msgStart + msgStop + msgDelta, want: []string{"message_start", "message_stop"}},
		{name: "messages done", kind: streamMessages, body: msgStart + done, want: []string{"message_start"}},
		{name: "messages ping and comment ignored", kind: streamMessages, body: keepalive + msgPing + msgStart + keepalive + msgPing + msgStop, want: []string{"message_start", "message_stop"}},
		{name: "messages early EOF", kind: streamMessages, body: msgStart + msgDelta, want: []string{"message_start", "content_block_delta"}, wantErr: "truncated"},
		{name: "messages error event", kind: streamMessages, body: msgStart + "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"api_error\",\"message\":\"overloaded\"}}\n\n" + msgStop, want: []string{"message_start"}, wantErr: "overloaded"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := sseServer(t, staticSSE(tc.body))
			got, err := collectStream(t.Context(), t, client, tc.kind)
			if len(tc.want) == 0 {
				require.Empty(t, got, "events")
			} else {
				require.Equal(t, tc.want, got, "events")
			}
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, ErrProvider)
			require.ErrorContains(t, err, tc.wantErr)
			var perr *ProviderError
			require.ErrorAs(t, err, &perr)
		})
	}
}

func TestStreamTruncationError(t *testing.T) {
	t.Parallel()

	client := sseServer(t, staticSSE("data: {\"id\":\"c1\",\"choices\":[]}\n\n"))
	_, err := collectStream(t.Context(), t, client, streamChat)
	require.ErrorIs(t, err, ErrProvider)
	require.ErrorIs(t, err, errStreamTruncated)
	require.ErrorContains(t, err, "stream ended before completion; the response was truncated")
}

func TestStreamErrorGatewayCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		payload string
		want    string
	}{
		{name: "nested code", payload: `{"error":{"message":"m","code":"upstream_error"}}`, want: "upstream_error"},
		{name: "passthrough code", payload: `{"type":"error","code":"rate_limit_exceeded","message":"m"}`, want: "rate_limit_exceeded"},
		{name: "malformed code", payload: `{"error":{"message":"m","code":"Not A Code"}}`, want: ""},
		{name: "numeric code", payload: `{"error":{"message":"m","code":500}}`, want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var perr *ProviderError
			require.ErrorAs(t, streamError([]byte(tc.payload)), &perr)
			require.Equal(t, tc.want, perr.GatewayCode)
			require.Equal(t, "m", perr.Err.Error())
		})
	}
}

func TestStreamErrorsOmitPayload(t *testing.T) {
	t.Parallel()

	const secret = "SECRET-PROMPT-TEXT"
	tests := []struct {
		name string
		kind streamKind
		body string
	}{
		{name: "error frame extra fields", kind: streamChat, body: `data: {"error":{"message":"failed","type":"server_error","provider_failure":{"raw":"` + secret + `"}}}` + "\n\n"},
		{name: "invalid JSON chunk", kind: streamChat, body: "data: {\"id\":\"" + secret + "\",bad}\n\n"},
		{name: "invalid JSON leading byte", kind: streamResponses, body: "data: " + secret + "\n\n"},
		{name: "wrong JSON type", kind: streamChat, body: "data: {\"id\":\"c1\",\"choices\":\"" + secret + "\"}\n\n"},
		{name: "raw event not an object", kind: streamMessages, body: "data: [\"" + secret + "\"]\n\n"},
		{name: "truncated after content", kind: streamMessages, body: "data: {\"type\":\"content_block_delta\",\"delta\":{\"text\":\"" + secret + "\"}}\n\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := sseServer(t, staticSSE(tc.body))
			_, err := collectStream(t.Context(), t, client, tc.kind)
			require.ErrorIs(t, err, ErrProvider)
			require.NotContains(t, err.Error(), secret)
			require.NotContains(t, err.Error(), "SECRET")
		})
	}
}

func TestStreamDecodeErrorIsStructural(t *testing.T) {
	t.Parallel()

	var chunk ChatCompletionChunk
	err := jsonUnmarshal([]byte(`{"id":"x",oops}`), &chunk)
	require.ErrorIs(t, err, ErrProvider)
	require.ErrorIs(t, err, errStreamDecode)
	require.ErrorContains(t, err, "failed to decode stream event: invalid JSON at offset 11")
	require.NotContains(t, err.Error(), "oops")
	require.NotContains(t, err.Error(), "'o'")
}

// blockingSSE writes events every few milliseconds until the client goes away,
// then reports that on closed.
func blockingSSE(closed chan<- struct{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer close(closed)
		w.Header().Set("Content-Type", "text/event-stream")
		flusher := w.(http.Flusher)
		for i := 0; ; i++ {
			payload := `{"id":"c` + strconv.Itoa(i) + `","type":"content_block_delta","choices":[]}`
			if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
				return
			}
			flusher.Flush()
			select {
			case <-r.Context().Done():
				return
			case <-time.After(5 * time.Millisecond):
			}
		}
	}
}

// stallingSSE writes one event, then sends nothing until the client goes away.
func stallingSSE(closed chan<- struct{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer close(closed)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"id":"c0","type":"message_start","choices":[]}`+"\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}
}

func waitClosed(t *testing.T, closed <-chan struct{}) {
	t.Helper()
	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		t.Fatal("server did not observe the client closing the stream")
	}
}

func TestStreamCancellation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		kind    streamKind
		handler func(chan<- struct{}) http.HandlerFunc
	}{
		// The producer is blocked sending the next event when the caller
		// cancels, since the caller stops reading after the first event.
		{name: "chat blocked on send", kind: streamChat, handler: blockingSSE},
		{name: "messages blocked on send", kind: streamMessages, handler: blockingSSE},
		// The producer is blocked reading the body when the caller cancels.
		{name: "chat blocked on read", kind: streamChat, handler: stallingSSE},
		{name: "responses blocked on read", kind: streamResponses, handler: stallingSSE},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			closed := make(chan struct{})
			client := sseServer(t, tc.handler(closed))
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			var errs <-chan error
			var first bool
			switch tc.kind {
			case streamChat:
				var chunks <-chan ChatCompletionChunk
				chunks, errs = client.CompletionStream(ctx, CompletionParams{Model: "m", Messages: []Message{{Role: RoleUser, Content: "hi"}}})
				_, first = <-chunks
				time.Sleep(20 * time.Millisecond)
				cancel()
				for range chunks {
				}
			default:
				var events <-chan map[string]any
				if tc.kind == streamMessages {
					events, errs = client.MessageStream(ctx, MessageParams{Model: "m", Messages: []map[string]any{{"role": "user", "content": "hi"}}, MaxTokens: 16})
				} else {
					events, errs = client.ResponseStream(ctx, ResponseParams{Model: "m", Input: "hi"})
				}
				_, first = <-events
				time.Sleep(20 * time.Millisecond)
				cancel()
				for range events {
				}
			}
			require.True(t, first)

			select {
			case err := <-errs:
				require.ErrorIs(t, err, context.Canceled)
			case <-time.After(5 * time.Second):
				t.Fatal("stream did not end after cancellation")
			}
			waitClosed(t, closed)
		})
	}
}

func TestStreamDeadline(t *testing.T) {
	t.Parallel()

	closed := make(chan struct{})
	client := sseServer(t, stallingSSE(closed))
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()

	got, err := collectStream(ctx, t, client, streamChat)
	require.Equal(t, []string{"c0"}, got)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.NotErrorIs(t, err, context.Canceled)
	waitClosed(t, closed)
}

// TestStreamHTTPClientTimeout: the Timeout of a caller-supplied http.Client
// still caps a stream body (the SDK never strips it), and surfaces as a
// *RequestTimeoutError with an unknown (zero) Timeout. WithTimeout no longer
// bounds stream bodies; see TestDeadlineB9LongStreamOutlivesWithTimeout.
func TestStreamHTTPClientTimeout(t *testing.T) {
	t.Parallel()

	closed := make(chan struct{})
	client := sseServer(t, stallingSSE(closed), WithHTTPClient(&http.Client{Timeout: 300 * time.Millisecond}))

	got, err := collectStream(t.Context(), t, client, streamMessages)
	require.Equal(t, []string{"message_start"}, got)
	require.ErrorIs(t, err, ErrRequestTimeout)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.NotErrorIs(t, err, errStreamTruncated)
	require.NotErrorIs(t, err, context.Canceled)
	require.NotErrorIs(t, err, ErrTimeout)
	var rte *RequestTimeoutError
	require.ErrorAs(t, err, &rte)
	require.Equal(t, TimeoutPhaseTotal, rte.Phase)
	require.Zero(t, rte.Timeout)
	waitClosed(t, closed)
}

func TestStreamTransportErrorMidBody(t *testing.T) {
	t.Parallel()

	client := sseServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Content-Length", "1000")
		_, _ = io.WriteString(w, `data: {"id":"c0","choices":[]}`+"\n\n")
	})
	got, err := collectStream(t.Context(), t, client, streamChat)
	require.Equal(t, []string{"c0"}, got)
	require.ErrorIs(t, err, ErrProvider)
	require.NotErrorIs(t, err, errStreamTruncated)
	require.True(t, errors.Is(err, io.ErrUnexpectedEOF) || strings.Contains(err.Error(), "EOF"))
}
