package otari

import (
	"bytes"
	"context"
	stderrors "errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const testIdempotencyKey = "6b9f3c1e-2f4a-4d7e-9a51-0c8e7d2b4f10"

// idemRequest is one request the idempotency test server saw.
type idemRequest struct {
	path   string
	header http.Header
	body   []byte
}

// idemServer is an httptest gateway that records every request and answers
// with the configured status, headers and body.
type idemServer struct {
	*httptest.Server
	count atomic.Int32
	mu    sync.Mutex
	reqs  []idemRequest
}

func newIdemServer(t *testing.T, status int, headers map[string]string, body string) *idemServer {
	t.Helper()
	s := &idemServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.count.Add(1)
		raw, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.reqs = append(s.reqs, idemRequest{path: r.URL.Path, header: r.Header.Clone(), body: raw})
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		for k, v := range headers {
			w.Header().Set(k, v)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *idemServer) requests() []idemRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]idemRequest(nil), s.reqs...)
}

const (
	idemChatBody     = `{"id":"chatcmpl-1","object":"chat.completion","model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"hi"},"finish_reason":"stop"}]}`
	idemMessagesBody = `{"id":"msg_1","type":"message","role":"assistant","content":[{"type":"text","text":"hi"}]}`
	idemResponseBody = `{"id":"resp_1","object":"response","output":[]}`
)

// idemEntryPoint is one buffered inference method that honors the key.
type idemEntryPoint struct {
	name   string
	path   string
	okBody string
	call   func(ctx context.Context, c *Client) (ResponseMetadata, error)
}

func idemEntryPoints() []idemEntryPoint {
	chat := CompletionParams{Model: "m", Messages: []Message{{Role: "user", Content: "hi"}}}
	msg := MessageParams{Model: "m", MaxTokens: 16, Messages: []map[string]any{{"role": "user", "content": "hi"}}}
	resp := ResponseParams{Model: "m", Input: "hi"}
	return []idemEntryPoint{
		{"Completion", "/api/v1/chat/completions", idemChatBody, func(ctx context.Context, c *Client) (ResponseMetadata, error) {
			_, err := c.Completion(ctx, chat)
			return ResponseMetadata{}, err
		}},
		{"CompletionWithMetadata", "/api/v1/chat/completions", idemChatBody, func(ctx context.Context, c *Client) (ResponseMetadata, error) {
			_, md, err := c.CompletionWithMetadata(ctx, chat)
			return md, err
		}},
		{"Message", "/api/v1/messages", idemMessagesBody, func(ctx context.Context, c *Client) (ResponseMetadata, error) {
			_, err := c.Message(ctx, msg)
			return ResponseMetadata{}, err
		}},
		{"MessageWithMetadata", "/api/v1/messages", idemMessagesBody, func(ctx context.Context, c *Client) (ResponseMetadata, error) {
			_, md, err := c.MessageWithMetadata(ctx, msg)
			return md, err
		}},
		{"Response", "/api/v1/responses", idemResponseBody, func(ctx context.Context, c *Client) (ResponseMetadata, error) {
			_, err := c.Response(ctx, resp)
			return ResponseMetadata{}, err
		}},
		{"ResponseWithMetadata", "/api/v1/responses", idemResponseBody, func(ctx context.Context, c *Client) (ResponseMetadata, error) {
			_, md, err := c.ResponseWithMetadata(ctx, resp)
			return md, err
		}},
	}
}

// idemAuthModes builds a client for srvURL in each auth mode, with the header
// the mode must still send.
func idemAuthModes() []struct {
	name       string
	authHeader string
	authValue  string
	opts       func(url string) []Option
} {
	return []struct {
		name       string
		authHeader string
		authValue  string
		opts       func(url string) []Option
	}{
		{"self-hosted", "Otari-Key", "Bearer sk-self", func(url string) []Option {
			return []Option{WithBaseURL(url), WithOtariKey("sk-self")}
		}},
		{"platform", "Authorization", "Bearer tok-platform", func(url string) []Option {
			return []Option{WithBaseURL(url), WithPlatformMode(), WithAPIKey("tok-platform")}
		}},
	}
}

func TestIdempotencyKeySentOnBufferedCalls(t *testing.T) {
	t.Parallel()

	for _, mode := range idemAuthModes() {
		for _, ep := range idemEntryPoints() {
			for _, keyed := range []bool{true, false} {
				name := mode.name + "/" + ep.name + "/unkeyed"
				if keyed {
					name = mode.name + "/" + ep.name + "/keyed"
				}
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					srv := newIdemServer(t, http.StatusOK, nil, ep.okBody)
					c, err := New(mode.opts(srv.URL)...)
					require.NoError(t, err)

					ctx := t.Context()
					if keyed {
						ctx = ContextWithIdempotencyKey(ctx, testIdempotencyKey)
					}
					_, err = ep.call(ctx, c)
					require.NoError(t, err)

					reqs := srv.requests()
					require.Len(t, reqs, 1)
					require.Equal(t, ep.path, reqs[0].path)
					require.Equal(t, mode.authValue, reqs[0].header.Get(mode.authHeader))
					require.NotContains(t, string(reqs[0].body), testIdempotencyKey)
					require.NotContains(t, strings.ToLower(string(reqs[0].body)), "idempotency")
					if keyed {
						require.Equal(t, []string{testIdempotencyKey}, reqs[0].header.Values("Idempotency-Key"))
					} else {
						require.Empty(t, reqs[0].header.Values("Idempotency-Key"))
					}
				})
			}
		}
	}
}

func TestIdempotencyKeyNotSentOnOtherRoutes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		call func(ctx context.Context, c *Client) error
	}{
		{"Embedding", `{"object":"list","data":[]}`, func(ctx context.Context, c *Client) error {
			_, err := c.Embedding(ctx, EmbeddingParams{Model: "m", Input: "hi"})
			return err
		}},
		{"ListModels", `{"object":"list","data":[]}`, func(ctx context.Context, c *Client) error {
			_, err := c.ListModels(ctx)
			return err
		}},
		{"CountTokens", `{"input_tokens":3}`, func(ctx context.Context, c *Client) error {
			_, err := c.CountTokens(ctx, MessageParams{Model: "m", Messages: []map[string]any{{"role": "user", "content": "hi"}}})
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := newIdemServer(t, http.StatusOK, nil, tc.body)
			c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
			require.NoError(t, err)

			require.NoError(t, tc.call(ContextWithIdempotencyKey(t.Context(), testIdempotencyKey), c))
			reqs := srv.requests()
			require.Len(t, reqs, 1)
			require.Empty(t, reqs[0].header.Values("Idempotency-Key"))
		})
	}
}

func TestIdempotencyKeyRejectsStreams(t *testing.T) {
	t.Parallel()

	chat := CompletionParams{Model: "m", Messages: []Message{{Role: "user", Content: "hi"}}}
	msg := MessageParams{Model: "m", MaxTokens: 16, Messages: []map[string]any{{"role": "user", "content": "hi"}}}
	resp := ResponseParams{Model: "m", Input: "hi"}

	// Each stream call drains its channels and returns the error it got.
	tests := []struct {
		name string
		call func(ctx context.Context, c *Client) error
	}{
		{"CompletionStream", func(ctx context.Context, c *Client) error {
			ch, errs := c.CompletionStream(ctx, chat)
			return drainStream(ch, errs)
		}},
		{"CompletionStreamWithMetadata", func(ctx context.Context, c *Client) error {
			ch, errs, md := c.CompletionStreamWithMetadata(ctx, chat)
			err := drainStream(ch, errs)
			_, ok := <-md
			if ok {
				return stderrors.New("metadata published for a request that was never sent")
			}
			return err
		}},
		{"MessageStream", func(ctx context.Context, c *Client) error {
			ch, errs := c.MessageStream(ctx, msg)
			return drainStream(ch, errs)
		}},
		{"MessageStreamWithMetadata", func(ctx context.Context, c *Client) error {
			ch, errs, _ := c.MessageStreamWithMetadata(ctx, msg)
			return drainStream(ch, errs)
		}},
		{"ResponseStream", func(ctx context.Context, c *Client) error {
			ch, errs := c.ResponseStream(ctx, resp)
			return drainStream(ch, errs)
		}},
		{"ResponseStreamWithMetadata", func(ctx context.Context, c *Client) error {
			ch, errs, _ := c.ResponseStreamWithMetadata(ctx, resp)
			return drainStream(ch, errs)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := newIdemServer(t, http.StatusOK, map[string]string{"Content-Type": "text/event-stream"}, "data: [DONE]\n\n")
			c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
			require.NoError(t, err)

			err = tc.call(ContextWithIdempotencyKey(t.Context(), testIdempotencyKey), c)
			require.ErrorIs(t, err, ErrInvalidRequest)
			require.ErrorContains(t, err, "not supported for streaming")
			require.NotContains(t, err.Error(), testIdempotencyKey)
			require.Zero(t, srv.count.Load(), "a keyed stream must not reach the gateway")
		})
	}
}

func drainStream[T any](ch <-chan T, errs <-chan error) error {
	for range ch { //nolint:revive // drain
	}
	return <-errs
}

func TestIdempotencyKeyValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		key   string
		valid bool
	}{
		{"empty", "", false},
		{"too long", strings.Repeat("k", 256), false},
		{"max length", strings.Repeat("k", 255), true},
		{"single char", "k", true},
		{"inner space", "order 42", true},
		{"all printable", "!~ azAZ09-_.:/", true},
		{"leading space", " zq7-secret", false},
		{"trailing space", "zq7-secret ", false},
		{"non-ASCII", "clé-1", false},
		{"control char", "zq7\x01secret", false},
		{"tab", "zq7\tsecret", false},
		{"newline", "zq7\nX-Injected: 1", false},
		{"DEL", "zq7\x7fsecret", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			for _, ep := range idemEntryPoints() {
				srv := newIdemServer(t, http.StatusOK, nil, ep.okBody)
				c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
				require.NoError(t, err)

				_, err = ep.call(ContextWithIdempotencyKey(t.Context(), tc.key), c)
				if tc.valid {
					require.NoError(t, err, ep.name)
					reqs := srv.requests()
					require.Len(t, reqs, 1, ep.name)
					require.Equal(t, tc.key, reqs[0].header.Get("Idempotency-Key"), ep.name)
					continue
				}
				require.ErrorIs(t, err, ErrInvalidRequest, ep.name)
				var inv *InvalidRequestError
				require.ErrorAs(t, err, &inv, ep.name)
				if tc.key != "" {
					require.NotContains(t, err.Error(), tc.key, ep.name)
				}
				require.Zero(t, srv.count.Load(), "%s: an invalid key must fail before any I/O", ep.name)
			}
		})
	}
}

func TestIdempotentReplayedMetadata(t *testing.T) {
	t.Parallel()

	ptr := func(s string) *string { return &s }
	tests := []struct {
		name     string
		header   *string
		replayed bool
	}{
		{"true", ptr("true"), true},
		{"case-insensitive", ptr("TRUE"), true},
		{"false", ptr("false"), false},
		{"absent", nil, false},
		{"garbage", ptr("yes"), false},
	}
	for _, tc := range tests {
		for _, ep := range idemEntryPoints() {
			if !strings.HasSuffix(ep.name, "WithMetadata") {
				continue
			}
			t.Run(tc.name+"/"+ep.name, func(t *testing.T) {
				t.Parallel()
				headers := map[string]string{"Otari-Request-ID": "req-original-1"}
				if tc.header != nil {
					headers["Otari-Idempotent-Replayed"] = *tc.header
				}
				srv := newIdemServer(t, http.StatusOK, headers, ep.okBody)
				c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
				require.NoError(t, err)

				md, err := ep.call(ContextWithIdempotencyKey(t.Context(), testIdempotencyKey), c)
				require.NoError(t, err)
				require.Equal(t, tc.replayed, md.IdempotentReplayed)
				require.Equal(t, "req-original-1", md.RequestID)
			})
		}
	}

	t.Run("plain method returns the body unchanged", func(t *testing.T) {
		t.Parallel()
		srv := newIdemServer(t, http.StatusOK, map[string]string{"Otari-Idempotent-Replayed": "true"}, idemMessagesBody)
		c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
		require.NoError(t, err)
		out, err := c.Message(ContextWithIdempotencyKey(t.Context(), testIdempotencyKey),
			MessageParams{Model: "m", MaxTokens: 16, Messages: []map[string]any{{"role": "user", "content": "hi"}}})
		require.NoError(t, err)
		require.Equal(t, "msg_1", out["id"])
		require.NotContains(t, out, "idempotent_replayed")
	})
}

const (
	inFlightDetail   = "A request with this Idempotency-Key is still in progress. Retry with the same key to get its result."
	inFlightOpenAI   = `{"detail":"` + inFlightDetail + `"}`
	inFlightMessages = `{"type":"error","error":{"type":"invalid_request_error","message":"` + inFlightDetail + `"}}`
)

func TestIdempotencyInFlight409(t *testing.T) {
	t.Parallel()

	for _, mode := range idemAuthModes() {
		for _, ep := range idemEntryPoints() {
			t.Run(mode.name+"/"+ep.name, func(t *testing.T) {
				t.Parallel()
				body := inFlightOpenAI
				if strings.Contains(ep.path, "messages") {
					body = inFlightMessages
				}
				srv := newIdemServer(t, http.StatusConflict,
					map[string]string{"Retry-After": "5", "Otari-Request-ID": "req-409"}, body)
				c, err := New(mode.opts(srv.URL)...)
				require.NoError(t, err)

				_, err = ep.call(ContextWithIdempotencyKey(t.Context(), testIdempotencyKey), c)
				require.ErrorIs(t, err, ErrIdempotencyInFlight)
				require.NotErrorIs(t, err, ErrBatchNotComplete)
				var inFlight *IdempotencyInFlightError
				require.ErrorAs(t, err, &inFlight)
				require.Equal(t, 5, inFlight.RetryAfter)
				require.Equal(t, http.StatusConflict, inFlight.StatusCode)
				require.Equal(t, "req-409", inFlight.RequestID)
				require.NotContains(t, err.Error(), testIdempotencyKey)
				oe, ok := AsOtariError(err)
				require.True(t, ok)
				require.Equal(t, http.StatusConflict, oe.StatusCode)
				require.Equal(t, int32(1), srv.count.Load(), "the SDK must not retry a 409")
			})
		}
	}
}

func TestIdempotency409WithoutEvidenceKeepsStatusMapping(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		keyed   bool
		headers map[string]string
		body    string
		want    error
	}{
		{"unkeyed with Retry-After", false, map[string]string{"Retry-After": "5"}, inFlightOpenAI, ErrBatchNotComplete},
		{"keyed without Retry-After", true, nil, inFlightOpenAI, ErrBatchNotComplete},
		{"keyed with HTTP-date Retry-After", true, map[string]string{"Retry-After": "Wed, 21 Oct 2026 07:28:00 GMT"}, inFlightOpenAI, ErrBatchNotComplete},
		{"keyed with negative Retry-After", true, map[string]string{"Retry-After": "-1"}, inFlightOpenAI, ErrBatchNotComplete},
		{"keyed with unknown gateway code", true, map[string]string{"Retry-After": "5", "Otari-Error-Code": "some_future_conflict"}, inFlightOpenAI, ErrBatchNotComplete},
		{"keyed with known gateway code", true, map[string]string{"Retry-After": "5"}, `{"detail":"slow down","code":"rate_limited"}`, ErrRateLimit},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := newIdemServer(t, http.StatusConflict, tc.headers, tc.body)
			c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
			require.NoError(t, err)
			ctx := t.Context()
			if tc.keyed {
				ctx = ContextWithIdempotencyKey(ctx, testIdempotencyKey)
			}
			_, err = c.Completion(ctx, CompletionParams{Model: "m", Messages: []Message{{Role: "user", Content: "hi"}}})
			require.ErrorIs(t, err, tc.want)
			require.NotErrorIs(t, err, ErrIdempotencyInFlight)
			require.Equal(t, int32(1), srv.count.Load())
		})
	}
}

func TestIdempotencyKeyed422StaysInvalidRequest(t *testing.T) {
	t.Parallel()

	const reused = `{"detail":"This Idempotency-Key was already used for a different request. Use a new key for a new request."}`
	for _, ep := range idemEntryPoints() {
		t.Run(ep.name, func(t *testing.T) {
			t.Parallel()
			srv := newIdemServer(t, http.StatusUnprocessableEntity, map[string]string{"Retry-After": "5"}, reused)
			c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
			require.NoError(t, err)

			_, err = ep.call(ContextWithIdempotencyKey(t.Context(), testIdempotencyKey), c)
			require.ErrorIs(t, err, ErrInvalidRequest)
			require.NotErrorIs(t, err, ErrIdempotencyInFlight)
			var pe *ProviderError
			require.ErrorAs(t, err, &pe)
			require.Equal(t, http.StatusUnprocessableEntity, pe.StatusCode)
			require.Equal(t, int32(1), srv.count.Load())
		})
	}
}

func TestIdempotencyKeyNeverRetries(t *testing.T) {
	t.Parallel()

	chat := CompletionParams{Model: "m", Messages: []Message{{Role: "user", Content: "hi"}}}

	statusCases := []struct {
		name    string
		status  int
		headers map[string]string
		want    error
	}{
		{"409 in flight", http.StatusConflict, map[string]string{"Retry-After": "5"}, ErrIdempotencyInFlight},
		{"429", http.StatusTooManyRequests, map[string]string{"Retry-After": "1"}, ErrRateLimit},
		{"503", http.StatusServiceUnavailable, nil, ErrUpstreamProvider},
		{"504", http.StatusGatewayTimeout, nil, ErrTimeout},
	}
	for _, tc := range statusCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := newIdemServer(t, tc.status, tc.headers, `{"detail":"x"}`)
			c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
			require.NoError(t, err)
			_, err = c.Completion(ContextWithIdempotencyKey(t.Context(), testIdempotencyKey), chat)
			require.ErrorIs(t, err, tc.want)
			require.Equal(t, int32(1), srv.count.Load())
		})
	}

	t.Run("transport reset", func(t *testing.T) {
		t.Parallel()
		var count atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			count.Add(1)
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
		}))
		t.Cleanup(srv.Close)
		c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
		require.NoError(t, err)
		_, err = c.Completion(ContextWithIdempotencyKey(t.Context(), testIdempotencyKey), chat)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrProvider)
		require.NotErrorIs(t, err, ErrTimeout)
		require.Equal(t, int32(1), count.Load())
	})

	// net/http's Transport resends a request carrying an Idempotency-Key on
	// its own when a reused keep-alive connection dies before the response.
	// The SDK must stop that: the drop below is the lost-response case.
	t.Run("reset on a reused connection", func(t *testing.T) {
		t.Parallel()
		var count atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := count.Add(1)
			_, _ = io.ReadAll(r.Body)
			if n == 1 {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(idemChatBody))
				return
			}
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
		}))
		t.Cleanup(srv.Close)
		c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
		require.NoError(t, err)

		// Warm the keep-alive connection, then send the keyed request on it.
		_, err = c.Completion(t.Context(), chat)
		require.NoError(t, err)
		_, err = c.Completion(ContextWithIdempotencyKey(t.Context(), testIdempotencyKey), chat)
		require.ErrorIs(t, err, ErrProvider)
		require.Equal(t, int32(2), count.Load(), "the keyed request must be sent exactly once")
	})

	t.Run("client timeout", func(t *testing.T) {
		t.Parallel()
		var count atomic.Int32
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			count.Add(1)
			select {
			case <-release:
			case <-r.Context().Done():
			}
		}))
		t.Cleanup(func() { close(release); srv.Close() })
		c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
		require.NoError(t, err)
		ctx := ContextWithTimeouts(ContextWithIdempotencyKey(t.Context(), testIdempotencyKey),
			Timeouts{Total: 100 * time.Millisecond})
		_, err = c.Completion(ctx, chat)
		require.ErrorIs(t, err, ErrRequestTimeout)
		require.NotErrorIs(t, err, ErrTimeout)
		require.Equal(t, int32(1), count.Load())
	})
}

func TestIdempotencyKeyedRequestsSerializeDeterministically(t *testing.T) {
	t.Parallel()

	for _, ep := range idemEntryPoints() {
		t.Run(ep.name, func(t *testing.T) {
			t.Parallel()
			srv := newIdemServer(t, http.StatusOK, nil, ep.okBody)
			c, err := New(WithBaseURL(srv.URL), WithOtariKey("sk"))
			require.NoError(t, err)
			ctx := ContextWithIdempotencyKey(t.Context(), testIdempotencyKey)
			_, err = ep.call(ctx, c)
			require.NoError(t, err)
			_, err = ep.call(ctx, c)
			require.NoError(t, err)

			reqs := srv.requests()
			require.Len(t, reqs, 2)
			require.True(t, bytes.Equal(reqs[0].body, reqs[1].body), "retry body must be byte-identical")
			require.Equal(t, reqs[0].header, reqs[1].header)
		})
	}
}

func TestContextWithIdempotencyKeyReplacesKey(t *testing.T) {
	t.Parallel()

	ctx := ContextWithIdempotencyKey(t.Context(), "first")
	ctx = ContextWithIdempotencyKey(ctx, "second")
	key, err := idempotencyKeyForRequest(ctx)
	require.NoError(t, err)
	require.Equal(t, "second", key)

	key, err = idempotencyKeyForRequest(t.Context())
	require.NoError(t, err)
	require.Empty(t, key)
}
