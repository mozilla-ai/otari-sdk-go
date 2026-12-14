package otari

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Deadline tests use 100 to 300 ms bounds and loose assertions (at least
// 0.8 x the bound, under the bound + 1.5 s) so they do not flake in CI.

const (
	dlChatDelta  = `data: {"id":"c1","choices":[{"index":0,"delta":{"content":"hi"},"finish_reason":null}]}` + "\n\n"
	dlChatFinish = `data: {"id":"c2","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}` + "\n\n"
	dlDone       = "data: [DONE]\n\n"
	dlMsgStart   = "event: message_start\ndata: {\"type\":\"message_start\"}\n\n"
	dlMsgStop    = "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
	dlMsgPing    = "event: ping\ndata: {\"type\":\"ping\"}\n\n"
	dlKeepalive  = ": keepalive\n\n"
	dlModels     = `{"object":"list","data":[]}`
)

// slowHeaders (F2) waits delay before answering; closed is closed when the
// handler returns, which is early when the client disconnects (F7).
func slowHeaders(delay time.Duration, closed chan<- struct{}, sse bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer close(closed)
		// net/http only watches for a client disconnect once the request
		// body has been read.
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case <-time.After(delay):
		case <-r.Context().Done():
			return
		}
		if sse {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, dlChatDelta+dlChatFinish+dlDone)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, dlModels)
	}
}

// stalledBody (F3) sends a Content-Length and half the body, then stalls.
func stalledBody(closed chan<- struct{}) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer close(closed)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", fmt.Sprint(len(dlModels)))
		_, _ = io.WriteString(w, dlModels[:len(dlModels)/2])
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}
}

// pacedSSE writes each frame of frames every interval (F5, F6).
func pacedSSE(interval time.Duration, frames ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.(http.Flusher).Flush()
		for _, f := range frames {
			select {
			case <-time.After(interval):
			case <-r.Context().Done():
				return
			}
			_, _ = io.WriteString(w, f)
			w.(http.Flusher).Flush()
		}
	}
}

func repeat(frame string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = frame
	}
	return out
}

func requireRequestTimeout(t *testing.T, err error, phase string, timeout time.Duration) {
	t.Helper()
	require.Error(t, err)
	var rte *RequestTimeoutError
	require.ErrorAs(t, err, &rte)
	require.Equal(t, phase, rte.Phase)
	require.Equal(t, timeout, rte.Timeout)
	require.ErrorIs(t, err, ErrRequestTimeout)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.NotErrorIs(t, err, ErrTimeout)
	require.NotErrorIs(t, err, context.Canceled)
}

func requireElapsed(t *testing.T, start time.Time, bound time.Duration) {
	t.Helper()
	elapsed := time.Since(start)
	require.GreaterOrEqual(t, elapsed, bound*8/10)
	require.Less(t, elapsed, bound+1500*time.Millisecond)
}

// B1: Total bounds a non-streaming request, while waiting for headers (F2)
// and while reading a stalled body (F3).
func TestDeadlineB1Total(t *testing.T) {
	t.Parallel()
	const total = 200 * time.Millisecond

	tests := []struct {
		name    string
		handler func(chan<- struct{}) http.HandlerFunc
	}{
		{"slow headers", func(c chan<- struct{}) http.HandlerFunc { return slowHeaders(5*time.Second, c, false) }},
		{"stalled body", stalledBody},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			closed := make(chan struct{})
			client := sseServer(t, tc.handler(closed), WithTimeouts(Timeouts{Total: total}))

			start := time.Now()
			_, err := client.ListModels(t.Context())
			requireElapsed(t, start, total)
			requireRequestTimeout(t, err, TimeoutPhaseTotal, total)
			require.NoError(t, t.Context().Err())
			waitClosed(t, closed)
		})
	}
}

// B2: a gateway 504 stays a *TimeoutError and never a request timeout.
func TestDeadlineB2Gateway504(t *testing.T) {
	t.Parallel()
	client := sseServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusGatewayTimeout)
		_, _ = io.WriteString(w, `{"detail":"upstream timed out"}`)
	}, WithTimeouts(Timeouts{Total: time.Second}))

	_, err := client.ListModels(t.Context())
	require.ErrorIs(t, err, ErrTimeout)
	require.NotErrorIs(t, err, ErrRequestTimeout)
	require.NotErrorIs(t, err, context.DeadlineExceeded)
	var rte *RequestTimeoutError
	require.False(t, errors.As(err, &rte))
	var gw *TimeoutError
	require.ErrorAs(t, err, &gw)
}

// B3: the caller cancelling a non-streaming request surfaces
// context.Canceled and closes the connection.
func TestDeadlineB3CallerCancel(t *testing.T) {
	t.Parallel()
	closed := make(chan struct{})
	client := sseServer(t, slowHeaders(5*time.Second, closed, false), WithTimeouts(Timeouts{Total: 2 * time.Second}))

	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(150*time.Millisecond, cancel)
	_, err := client.ListModels(ctx)
	require.ErrorIs(t, err, context.Canceled)
	require.NotErrorIs(t, err, ErrRequestTimeout)
	waitClosed(t, closed)
}

// B4: a caller deadline shorter than the SDK timeout is the caller's
// context.DeadlineExceeded, not a *RequestTimeoutError. The "conformance"
// case mirrors cancel.before_headers: a 300 ms context.WithTimeout returns
// within 1500 ms and the server sees the disconnect.
func TestDeadlineB4CallerDeadline(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		caller   time.Duration
		opts     []Option
		stream   bool
		maxTotal time.Duration
	}{
		{name: "buffered", caller: 150 * time.Millisecond, opts: []Option{WithTimeouts(Timeouts{Total: 2 * time.Second})}},
		{name: "stream headers", caller: 150 * time.Millisecond, opts: []Option{WithTimeouts(Timeouts{StreamHeaders: 2 * time.Second})}, stream: true},
		{name: "conformance cancel.before_headers", caller: 300 * time.Millisecond, maxTotal: 1500 * time.Millisecond},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			closed := make(chan struct{})
			client := sseServer(t, slowHeaders(5*time.Second, closed, tc.stream), tc.opts...)

			ctx, cancel := context.WithTimeout(t.Context(), tc.caller)
			defer cancel()
			start := time.Now()
			var err error
			if tc.stream {
				_, err = collectStream(ctx, t, client, streamChat)
			} else {
				_, err = client.ListModels(ctx)
			}
			requireElapsed(t, start, tc.caller)
			if tc.maxTotal > 0 {
				require.Less(t, time.Since(start), tc.maxTotal)
			}
			require.ErrorIs(t, err, context.DeadlineExceeded)
			require.NotErrorIs(t, err, ErrRequestTimeout)
			var rte *RequestTimeoutError
			require.False(t, errors.As(err, &rte), "caller deadline must not be a *RequestTimeoutError")
			waitClosed(t, closed)
		})
	}
}

// B5: an SDK timeout shorter than the caller deadline is a
// *RequestTimeoutError that also matches context.DeadlineExceeded, and the
// caller's context is still live.
func TestDeadlineB5SDKBeforeCaller(t *testing.T) {
	t.Parallel()
	closed := make(chan struct{})
	client := sseServer(t, slowHeaders(5*time.Second, closed, false), WithTimeouts(Timeouts{Total: 150 * time.Millisecond}))

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err := client.ListModels(ctx)
	requireRequestTimeout(t, err, TimeoutPhaseTotal, 150*time.Millisecond)
	require.NoError(t, ctx.Err())
	waitClosed(t, closed)
}

// B6: StreamHeaders bounds the wait for a stream's response headers.
func TestDeadlineB6StreamHeaders(t *testing.T) {
	t.Parallel()
	const headers = 200 * time.Millisecond

	for _, kind := range []streamKind{streamChat, streamResponses, streamMessages} {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			t.Parallel()
			closed := make(chan struct{})
			client := sseServer(t, slowHeaders(5*time.Second, closed, true), WithTimeouts(Timeouts{StreamHeaders: headers}))

			start := time.Now()
			got, err := collectStream(t.Context(), t, client, kind)
			requireElapsed(t, start, headers)
			require.Empty(t, got)
			requireRequestTimeout(t, err, TimeoutPhaseHeaders, headers)
			waitClosed(t, closed)
		})
	}
}

// B7: StreamIdle ends a stalled stream (F4) with an error after the first
// event, never a clean close.
func TestDeadlineB7StreamIdle(t *testing.T) {
	t.Parallel()
	const idle = 200 * time.Millisecond

	for _, kind := range []streamKind{streamChat, streamResponses, streamMessages} {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			t.Parallel()
			closed := make(chan struct{})
			client := sseServer(t, stallingSSE(closed), WithTimeouts(Timeouts{StreamIdle: idle}))

			start := time.Now()
			got, err := collectStream(t.Context(), t, client, kind)
			requireElapsed(t, start, idle)
			require.Len(t, got, 1)
			requireRequestTimeout(t, err, TimeoutPhaseIdle, idle)
			require.NotErrorIs(t, err, errStreamTruncated)
			require.NoError(t, t.Context().Err())
			waitClosed(t, closed)
		})
	}
}

// B8: keepalive bytes (chat comments, messages ping events) reset the idle
// timer, so a stream whose first token takes longer than StreamIdle succeeds.
func TestDeadlineB8KeepaliveResetsIdle(t *testing.T) {
	t.Parallel()
	const idle = 150 * time.Millisecond
	// 50 ms keepalives for 3 x idle before any event.
	pings := int(3 * idle / (50 * time.Millisecond))

	tests := []struct {
		name   string
		kind   streamKind
		frames []string
		want   []string
	}{
		{
			name:   "chat keepalive comments",
			kind:   streamChat,
			frames: append(repeat(dlKeepalive, pings), dlChatDelta, dlChatFinish, dlDone),
			want:   []string{"c1", "c2"},
		},
		{
			name:   "messages ping events",
			kind:   streamMessages,
			frames: append(append([]string{dlMsgStart}, repeat(dlMsgPing, pings)...), dlMsgStop),
			want:   []string{"message_start", "message_stop"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := sseServer(t, pacedSSE(50*time.Millisecond, tc.frames...), WithTimeouts(Timeouts{StreamIdle: idle}))
			got, err := collectStream(t.Context(), t, client, tc.kind)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

// B9: WithTimeout no longer caps a stream body. Regression test for the old
// 120 s http.Client.Timeout that killed every long stream.
func TestDeadlineB9LongStreamOutlivesWithTimeout(t *testing.T) {
	t.Parallel()
	const total = 200 * time.Millisecond
	n := int(3 * total / (50 * time.Millisecond))
	client := sseServer(t, pacedSSE(50*time.Millisecond, append(repeat(dlChatDelta, n), dlChatFinish, dlDone)...), WithTimeout(total))

	start := time.Now()
	got, err := collectStream(t.Context(), t, client, streamChat)
	require.NoError(t, err)
	require.Len(t, got, n+1)
	require.Greater(t, time.Since(start), total)
}

// B10 (consumer close) has no separate Go API: a consumer stops a stream by
// cancelling its context, which B11 and TestStreamCancellation cover.

// B11: the caller cancelling mid-stream surfaces context.Canceled on errs,
// even with SDK stream timers armed.
func TestDeadlineB11CallerCancelMidStream(t *testing.T) {
	t.Parallel()
	closed := make(chan struct{})
	client := sseServer(t, stallingSSE(closed), WithTimeouts(Timeouts{StreamIdle: 2 * time.Second, StreamHeaders: 2 * time.Second}))

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	time.AfterFunc(150*time.Millisecond, cancel)
	got, err := collectStream(ctx, t, client, streamChat)
	require.Equal(t, []string{"c0"}, got)
	require.ErrorIs(t, err, context.Canceled)
	require.NotErrorIs(t, err, ErrRequestTimeout)
	waitClosed(t, closed)
}

// B12: per-call Timeouts override the client field by field; unset fields
// inherit; NoTimeout turns a knob off; invalid values are rejected.
func TestDeadlineB12Layering(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		opts    []Option
		perCall *Timeouts
		delay   time.Duration
		check   func(t *testing.T, err error)
	}{
		{
			name:    "per-call Total overrides a shorter client Total",
			opts:    []Option{WithTimeouts(Timeouts{Total: 100 * time.Millisecond})},
			perCall: &Timeouts{Total: 3 * time.Second},
			delay:   300 * time.Millisecond,
			check:   func(t *testing.T, err error) { require.NoError(t, err) },
		},
		{
			name:    "per-call NoTimeout disables the client Total",
			opts:    []Option{WithTimeouts(Timeouts{Total: 100 * time.Millisecond})},
			perCall: &Timeouts{Total: NoTimeout},
			delay:   300 * time.Millisecond,
			check:   func(t *testing.T, err error) { require.NoError(t, err) },
		},
		{
			name:    "unset per-call field inherits the client Total",
			opts:    []Option{WithTimeouts(Timeouts{Total: 150 * time.Millisecond})},
			perCall: &Timeouts{StreamIdle: time.Second},
			delay:   3 * time.Second,
			check: func(t *testing.T, err error) {
				requireRequestTimeout(t, err, TimeoutPhaseTotal, 150*time.Millisecond)
			},
		},
		{
			name:    "per-call Total tighter than client",
			opts:    []Option{WithTimeouts(Timeouts{Total: 3 * time.Second})},
			perCall: &Timeouts{Total: 150 * time.Millisecond},
			delay:   3 * time.Second,
			check: func(t *testing.T, err error) {
				requireRequestTimeout(t, err, TimeoutPhaseTotal, 150*time.Millisecond)
			},
		},
		{
			name:  "client NoTimeout disables the default",
			opts:  []Option{WithTimeouts(Timeouts{Total: NoTimeout})},
			delay: 300 * time.Millisecond,
			check: func(t *testing.T, err error) { require.NoError(t, err) },
		},
		{
			name:    "invalid per-call value is rejected before sending",
			perCall: &Timeouts{Total: -5 * time.Second},
			check: func(t *testing.T, err error) {
				require.ErrorIs(t, err, ErrInvalidRequest)
				require.NotErrorIs(t, err, ErrRequestTimeout)
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var hits atomic.Int32
			closed := make(chan struct{})
			handler := slowHeaders(tc.delay, closed, false)
			client := sseServer(t, func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				handler(w, r)
			}, tc.opts...)

			ctx := t.Context()
			if tc.perCall != nil {
				ctx = ContextWithTimeouts(ctx, *tc.perCall)
			}
			_, err := client.ListModels(ctx)
			tc.check(t, err)
			if tc.perCall != nil && tc.perCall.Total < 0 && tc.perCall.Total != NoTimeout {
				require.Zero(t, hits.Load())
			}
		})
	}

	t.Run("invalid client options", func(t *testing.T) {
		t.Parallel()
		for _, opt := range []Option{
			WithTimeout(0),
			WithTimeout(-time.Second),
			WithTimeouts(Timeouts{Total: -2 * time.Second}),
			WithTimeouts(Timeouts{Connect: -2}),
			WithTimeouts(Timeouts{StreamHeaders: -time.Millisecond}),
			WithTimeouts(Timeouts{StreamIdle: -3}),
		} {
			_, err := New(WithBaseURL("http://localhost:1"), opt)
			require.Error(t, err)
		}
		_, err := New(WithBaseURL("http://localhost:1"), WithTimeouts(Timeouts{Total: NoTimeout, StreamIdle: NoTimeout}))
		require.NoError(t, err)
	})

	t.Run("nested ContextWithTimeouts merges", func(t *testing.T) {
		t.Parallel()
		ctx := ContextWithTimeouts(t.Context(), Timeouts{Total: time.Second, StreamIdle: 2 * time.Second})
		ctx = ContextWithTimeouts(ctx, Timeouts{Total: 3 * time.Second})
		require.Equal(t, Timeouts{Total: 3 * time.Second, StreamIdle: 2 * time.Second}, timeoutsFromContext(ctx))
	})

	t.Run("StreamHeaders falls back to Total", func(t *testing.T) {
		t.Parallel()
		closed := make(chan struct{})
		client := sseServer(t, slowHeaders(5*time.Second, closed, true), WithTimeouts(Timeouts{Total: 150 * time.Millisecond}))
		_, err := collectStream(t.Context(), t, client, streamChat)
		requireRequestTimeout(t, err, TimeoutPhaseHeaders, 150*time.Millisecond)
		waitClosed(t, closed)
	})

	t.Run("per-call StreamIdle on a stream", func(t *testing.T) {
		t.Parallel()
		closed := make(chan struct{})
		client := sseServer(t, stallingSSE(closed))
		ctx := ContextWithTimeouts(t.Context(), Timeouts{StreamIdle: 150 * time.Millisecond})
		got, err := collectStream(ctx, t, client, streamChat)
		require.Equal(t, []string{"c0"}, got)
		requireRequestTimeout(t, err, TimeoutPhaseIdle, 150*time.Millisecond)
		waitClosed(t, closed)
	})
}

// B13: generated-core-backed calls honor the knobs: a ControlPlane alias with
// a per-call timeout, and the Raw client bounded by the client Total.
func TestDeadlineB13ControlPlane(t *testing.T) {
	t.Parallel()

	t.Run("Keys.Get per-call timeout", func(t *testing.T) {
		t.Parallel()
		closed := make(chan struct{})
		client := sseServer(t, slowHeaders(5*time.Second, closed, false))
		ctx := ContextWithTimeouts(t.Context(), Timeouts{Total: 150 * time.Millisecond})
		start := time.Now()
		_, _, err := client.ControlPlane("admin").Keys.Get(ctx, "key-1")
		requireElapsed(t, start, 150*time.Millisecond)
		requireRequestTimeout(t, err, TimeoutPhaseTotal, 150*time.Millisecond)
		waitClosed(t, closed)
	})

	t.Run("Raw bounded by client Total", func(t *testing.T) {
		t.Parallel()
		closed := make(chan struct{})
		client := sseServer(t, slowHeaders(5*time.Second, closed, false), WithTimeouts(Timeouts{Total: 150 * time.Millisecond}))
		start := time.Now()
		_, _, err := client.ControlPlane("admin").Raw.KeysAPI.KeysGetKey(t.Context(), "key-1").Execute()
		requireElapsed(t, start, 150*time.Millisecond)
		var rte *RequestTimeoutError
		require.ErrorAs(t, err, &rte)
		require.Equal(t, TimeoutPhaseTotal, rte.Phase)
		require.ErrorIs(t, err, ErrRequestTimeout)
		waitClosed(t, closed)
	})
}

// B14: WithTimeout keeps its meaning for buffered calls (Total) and bounds a
// stream's headers (StreamHeaders), with the configured duration reported.
func TestDeadlineB14WithTimeoutMapping(t *testing.T) {
	t.Parallel()
	const d = 200 * time.Millisecond

	t.Run("buffered", func(t *testing.T) {
		t.Parallel()
		closed := make(chan struct{})
		client := sseServer(t, slowHeaders(5*time.Second, closed, false), WithTimeout(d))
		_, err := client.ListModels(t.Context())
		requireRequestTimeout(t, err, TimeoutPhaseTotal, d)
		waitClosed(t, closed)
	})
	t.Run("stream headers", func(t *testing.T) {
		t.Parallel()
		closed := make(chan struct{})
		client := sseServer(t, slowHeaders(5*time.Second, closed, true), WithTimeout(d))
		_, err := collectStream(t.Context(), t, client, streamChat)
		requireRequestTimeout(t, err, TimeoutPhaseHeaders, d)
		waitClosed(t, closed)
	})
	t.Run("WithTimeouts merges over WithTimeout", func(t *testing.T) {
		t.Parallel()
		cfg, err := newConfig(WithTimeout(d), WithTimeouts(Timeouts{StreamIdle: time.Second}))
		require.NoError(t, err)
		require.Equal(t, Timeouts{Total: d, StreamHeaders: d, StreamIdle: time.Second}, cfg.timeouts)
	})
}

// A caller-supplied http.Client keeps its own limits and is never modified;
// its Timeout firing is a *RequestTimeoutError with an unknown (zero)
// Timeout, and SDK knobs add tighter bounds on top.
func TestDeadlineUserHTTPClient(t *testing.T) {
	t.Parallel()

	t.Run("client Timeout maps to RequestTimeoutError", func(t *testing.T) {
		t.Parallel()
		closed := make(chan struct{})
		client := sseServer(t, slowHeaders(5*time.Second, closed, false), WithHTTPClient(&http.Client{Timeout: 150 * time.Millisecond}))
		start := time.Now()
		_, err := client.ListModels(t.Context())
		requireElapsed(t, start, 150*time.Millisecond)
		requireRequestTimeout(t, err, TimeoutPhaseTotal, 0)
		waitClosed(t, closed)
	})

	t.Run("client Timeout during stream headers", func(t *testing.T) {
		t.Parallel()
		closed := make(chan struct{})
		client := sseServer(t, slowHeaders(5*time.Second, closed, true), WithHTTPClient(&http.Client{Timeout: 150 * time.Millisecond}))
		_, err := collectStream(t.Context(), t, client, streamChat)
		requireRequestTimeout(t, err, TimeoutPhaseHeaders, 0)
		waitClosed(t, closed)
	})

	t.Run("client Timeout on control plane", func(t *testing.T) {
		t.Parallel()
		closed := make(chan struct{})
		client := sseServer(t, slowHeaders(5*time.Second, closed, false), WithHTTPClient(&http.Client{Timeout: 150 * time.Millisecond}))
		_, _, err := client.ControlPlane("admin").Keys.Get(t.Context(), "key-1")
		requireRequestTimeout(t, err, TimeoutPhaseTotal, 0)
		waitClosed(t, closed)
	})

	t.Run("SDK knob tighter than client Timeout", func(t *testing.T) {
		t.Parallel()
		closed := make(chan struct{})
		client := sseServer(t, slowHeaders(5*time.Second, closed, false),
			WithHTTPClient(&http.Client{Timeout: 5 * time.Second}), WithTimeout(150*time.Millisecond))
		_, err := client.ListModels(t.Context())
		requireRequestTimeout(t, err, TimeoutPhaseTotal, 150*time.Millisecond)
		waitClosed(t, closed)
	})

	t.Run("no SDK default with a custom client", func(t *testing.T) {
		t.Parallel()
		cfg, err := newConfig(WithHTTPClient(&http.Client{}))
		require.NoError(t, err)
		dt, ok := cfg.httpClientValue().Transport.(*deadlineTransport)
		require.True(t, ok)
		require.Equal(t, Timeouts{}, dt.defaults)
		require.False(t, dt.sdkDial)
	})

	t.Run("client and transport are not modified", func(t *testing.T) {
		t.Parallel()
		transport := &http.Transport{}
		user := &http.Client{Timeout: 7 * time.Second, Transport: transport}
		client, err := New(WithBaseURL("http://localhost:1"), WithHTTPClient(user), WithTimeouts(Timeouts{Connect: time.Second, StreamIdle: time.Second}))
		require.NoError(t, err)
		require.Equal(t, 7*time.Second, user.Timeout)
		require.Same(t, transport, user.Transport)
		require.Nil(t, user.CheckRedirect)
		require.Zero(t, transport.TLSHandshakeTimeout)
		require.Nil(t, transport.DialContext)
		require.NotSame(t, user, client.httpClient)
		require.Equal(t, 7*time.Second, client.httpClient.Timeout)
	})
}

// The SDK-built client has no http.Client.Timeout (it would cap stream
// bodies) and a Connect knob reaches its own transport.
func TestDeadlineSDKBuiltClient(t *testing.T) {
	t.Parallel()

	cfg, err := newConfig()
	require.NoError(t, err)
	hc := cfg.httpClientValue()
	require.Zero(t, hc.Timeout)
	dt, ok := hc.Transport.(*deadlineTransport)
	require.True(t, ok)
	require.Equal(t, Timeouts{Total: defaultTimeout}, dt.defaults)
	require.Equal(t, defaultTimeout, dt.defaults.effective().StreamHeaders)
	require.True(t, dt.sdkDial)
	require.NotSame(t, http.DefaultTransport, dt.base)

	cfg, err = newConfig(WithTimeouts(Timeouts{Connect: 250 * time.Millisecond}))
	require.NoError(t, err)
	tr, ok := cfg.httpClientValue().Transport.(*deadlineTransport).base.(*http.Transport)
	require.True(t, ok)
	require.Equal(t, 250*time.Millisecond, tr.TLSHandshakeTimeout)
	require.Equal(t, 10*time.Second, http.DefaultTransport.(*http.Transport).TLSHandshakeTimeout)
}

// The SDK dialer applies the Connect bound carried by the request context.
// It dials a non-routable TEST-NET address; when the sandbox has no route at
// all (an immediate error rather than a hang) the test is skipped.
func TestDeadlineConnect(t *testing.T) {
	t.Parallel()
	const connect = 150 * time.Millisecond

	client, err := New(WithBaseURL("http://192.0.2.1:81"), WithTimeouts(Timeouts{Connect: connect, Total: 5 * time.Second}))
	require.NoError(t, err)
	start := time.Now()
	_, err = client.ListModels(t.Context())
	require.Error(t, err)
	var rte *RequestTimeoutError
	if !errors.As(err, &rte) {
		t.Skipf("network gave a non-timeout dial error: %v", err)
	}
	require.Less(t, time.Since(start), connect+1500*time.Millisecond)
	requireRequestTimeout(t, err, TimeoutPhaseConnect, connect)
}

func TestDeadlineIsConnectTimeout(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"dial timeout", &net.OpError{Op: "dial", Err: timeoutErr{}}, true},
		{"read timeout", &net.OpError{Op: "read", Err: timeoutErr{}}, false},
		{"tls handshake", fmt.Errorf("wrap: %w", tlsTimeoutErr{}), true},
		{"other", errors.New("boom"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, isConnectTimeout(tc.err))
		})
	}
}

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "i/o timeout" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

type tlsTimeoutErr struct{}

func (tlsTimeoutErr) Error() string   { return "net/http: TLS handshake timeout" }
func (tlsTimeoutErr) Timeout() bool   { return true }
func (tlsTimeoutErr) Temporary() bool { return true }

// RequestTimeoutError identity: matches its own sentinel and
// context.DeadlineExceeded, never the gateway 504 sentinel; and a gateway 504
// never matches ErrRequestTimeout.
func TestRequestTimeoutErrorIdentity(t *testing.T) {
	t.Parallel()
	err := error(&RequestTimeoutError{Phase: TimeoutPhaseIdle, Timeout: time.Second})
	require.ErrorIs(t, err, ErrRequestTimeout)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.NotErrorIs(t, err, ErrTimeout)
	require.NotErrorIs(t, err, ErrProvider)
	require.True(t, strings.Contains(err.Error(), "idle"))

	gw := mapHTTPError(http.StatusGatewayTimeout, http.Header{}, []byte(`{"detail":"x"}`), "")
	require.ErrorIs(t, gw, ErrTimeout)
	require.NotErrorIs(t, gw, ErrRequestTimeout)
}

// Timer paths leave no goroutines behind once their servers are closed. Not
// parallel, so the goroutine count is not disturbed by other tests.
func TestDeadlineNoGoroutineLeak(t *testing.T) {
	baseline := runtime.NumGoroutine()

	func() {
		for range 3 {
			closed := make(chan struct{})
			srv := httptest.NewServer(stallingSSE(closed))
			client, err := New(WithBaseURL(srv.URL), WithOtariKey("k"), WithTimeouts(Timeouts{StreamIdle: 100 * time.Millisecond}))
			require.NoError(t, err)
			_, err = collectStream(context.Background(), t, client, streamChat)
			require.ErrorIs(t, err, ErrRequestTimeout)
			waitClosed(t, closed)

			closed = make(chan struct{})
			slow := httptest.NewServer(slowHeaders(5*time.Second, closed, false))
			client, err = New(WithBaseURL(slow.URL), WithOtariKey("k"), WithTimeout(100*time.Millisecond))
			require.NoError(t, err)
			_, err = client.ListModels(context.Background())
			require.ErrorIs(t, err, ErrRequestTimeout)
			waitClosed(t, closed)

			client.httpClient.CloseIdleConnections()
			srv.Close()
			slow.Close()
		}
	}()

	deadline := time.Now().Add(3 * time.Second)
	for runtime.NumGoroutine() > baseline && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	require.LessOrEqual(t, runtime.NumGoroutine(), baseline)
}
