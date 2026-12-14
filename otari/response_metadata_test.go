package otari

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInferenceResponseMetadata(t *testing.T) {
	t.Parallel()

	type call func(context.Context, *Client) (any, ResponseMetadata, error)
	tests := []struct {
		path string
		call call
		want any
	}{
		{"/chat/completions", func(ctx context.Context, c *Client) (any, ResponseMetadata, error) {
			return c.CompletionWithMetadata(ctx, mockCompletionParams())
		}, &ChatCompletion{ID: "payload-id", Object: objectChatCompletion}},
		{"/messages", func(ctx context.Context, c *Client) (any, ResponseMetadata, error) {
			return c.MessageWithMetadata(ctx, MessageParams{Model: "model", MaxTokens: 10})
		}, map[string]any{"id": "payload-id"}},
		{"/responses", func(ctx context.Context, c *Client) (any, ResponseMetadata, error) {
			return c.ResponseWithMetadata(ctx, ResponseParams{Model: "model", Input: "hello"})
		}, map[string]any{"id": "payload-id"}},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/api/v1"+tc.path, r.URL.Path)
				w.Header().Set("Otari-Request-ID", "request-id")
				w.Header().Set("Otari-Attempt-ID", "attempt-id")
				_, _ = fmt.Fprint(w, `{"id":"payload-id"}`)
			}))
			t.Cleanup(srv.Close)
			client, err := New(WithBaseURL(srv.URL), WithOtariKey("vk"))
			require.NoError(t, err)

			out, metadata, err := tc.call(t.Context(), client)
			require.NoError(t, err)
			require.Equal(t, tc.want, out)
			require.Equal(t, "request-id", metadata.RequestID)
		})
	}
}

func TestInferenceResponseMetadataOnHTTPError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Otari-Request-ID", "request-id")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = fmt.Fprint(w, `{"detail":"slow down"}`)
	}))
	t.Cleanup(srv.Close)
	client, err := New(WithBaseURL(srv.URL), WithOtariKey("vk"))
	require.NoError(t, err)

	_, metadata, err := client.CompletionWithMetadata(t.Context(), mockCompletionParams())
	require.ErrorIs(t, err, ErrRateLimit)
	require.Equal(t, "request-id", metadata.RequestID)

	chunks, errs, updates := client.CompletionStreamWithMetadata(t.Context(), mockCompletionParams())
	require.Equal(t, "request-id", (<-updates).RequestID)
	_, ok := <-chunks
	require.False(t, ok)
	require.ErrorIs(t, <-errs, ErrRateLimit)
}

func TestCompletionStreamWithMetadataBeforeFirstEvent(t *testing.T) {
	t.Parallel()

	releaseEvent := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Otari-Request-ID", "stream-id")
		w.(http.Flusher).Flush()
		select {
		case <-releaseEvent:
			_, _ = fmt.Fprint(w, "data: {\"id\":\"chunk-id\"}\n\ndata: [DONE]\n\n")
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	client, err := New(WithBaseURL(srv.URL), WithOtariKey("vk"))
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	chunks, errs, updates := client.CompletionStreamWithMetadata(ctx, mockCompletionParams())
	metadata, ok := <-updates
	require.True(t, ok)
	require.Equal(t, "stream-id", metadata.RequestID)
	_, ok = <-updates
	require.False(t, ok)

	close(releaseEvent)
	chunk, ok := <-chunks
	require.True(t, ok)
	require.Equal(t, "chunk-id", chunk.ID)
	require.Equal(t, objectChatCompletionChunk, chunk.Object)
	_, ok = <-chunks
	require.False(t, ok)
	require.NoError(t, <-errs)
}

func TestRawStreamsWithMetadataWithoutRequestID(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Otari-Attempt-ID", "attempt-id")
		_, _ = fmt.Fprintf(w, "data: {\"path\":%q}\n\ndata: [DONE]\n\n", r.URL.Path)
	}))
	t.Cleanup(srv.Close)
	client, err := New(WithBaseURL(srv.URL), WithOtariKey("vk"))
	require.NoError(t, err)
	ctx := t.Context()

	events, errs, updates := client.MessageStreamWithMetadata(ctx, MessageParams{Model: "model", MaxTokens: 10})
	metadata, ok := <-updates
	require.True(t, ok)
	require.Empty(t, metadata.RequestID)
	require.Equal(t, "/api/v1/messages", (<-events)["path"])
	require.NoError(t, <-errs)

	events, errs, updates = client.ResponseStreamWithMetadata(ctx, ResponseParams{Model: "model", Input: "hello"})
	// Even a caller that ignores the metadata channel can consume all events.
	require.Equal(t, "/api/v1/responses", (<-events)["path"])
	require.NoError(t, <-errs)
	metadata, ok = <-updates
	require.True(t, ok)
	require.Empty(t, metadata.RequestID)
}

func TestStreamMetadataClosesWithoutResponse(t *testing.T) {
	t.Parallel()

	client, err := New(WithBaseURL("http://localhost:9999"), WithOtariKey("vk"))
	require.NoError(t, err)
	events, errs, updates := client.MessageStreamWithMetadata(t.Context(), MessageParams{})
	_, ok := <-updates
	require.False(t, ok)
	_, ok = <-events
	require.False(t, ok)
	require.ErrorIs(t, <-errs, ErrInvalidRequest)
}

func TestResponseStreamWithMetadataCancellation(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Otari-Request-ID", "stream-id")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	t.Cleanup(srv.Close)
	client, err := New(WithBaseURL(srv.URL), WithOtariKey("vk"))
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	events, errs, updates := client.ResponseStreamWithMetadata(ctx, ResponseParams{Model: "model", Input: "hello"})
	require.Equal(t, "stream-id", (<-updates).RequestID)

	cancel()
	_, ok := <-events
	require.False(t, ok)
	require.ErrorIs(t, <-errs, context.Canceled)
}

func intPtr(v int) *int       { return &v }
func boolPtr(v bool) *bool    { return &v }
func strPtr(v string) *string { return &v }

func servedByHeaders() map[string]string {
	return map[string]string{
		"Otari-Request-ID":           "request-id",
		"Otari-Provider":             "azure-eu",
		"Otari-Model":                "gpt-4o-mini",
		"Otari-Attempt-Count":        "2",
		"Otari-Fallback":             "true",
		"Otari-Deployment-Paid":      "false",
		"Otari-Response-Duration-Ms": "1234",
	}
}

func metadataServer(t *testing.T, headers map[string]string, body string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for k, v := range headers {
			w.Header().Set(k, v)
		}
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	client, err := New(WithBaseURL(srv.URL), WithOtariKey("vk"))
	require.NoError(t, err)
	return client
}

type metadataCall func(context.Context, *Client) (any, ResponseMetadata, error)

func bufferedMetadataCalls() map[string]metadataCall {
	return map[string]metadataCall{
		"chat": func(ctx context.Context, c *Client) (any, ResponseMetadata, error) {
			return c.CompletionWithMetadata(ctx, mockCompletionParams())
		},
		"messages": func(ctx context.Context, c *Client) (any, ResponseMetadata, error) {
			return c.MessageWithMetadata(ctx, MessageParams{Model: "model", MaxTokens: 10})
		},
		"responses": func(ctx context.Context, c *Client) (any, ResponseMetadata, error) {
			return c.ResponseWithMetadata(ctx, ResponseParams{Model: "model", Input: "hello"})
		},
	}
}

func TestResponseMetadataHeaders(t *testing.T) {
	t.Parallel()

	all := servedByHeaders()
	malformed := servedByHeaders()
	malformed["Otari-Attempt-Count"] = "x"
	malformed["Otari-Fallback"] = "yes"
	malformed["Otari-Deployment-Paid"] = "TRUE"
	malformed["Otari-Response-Duration-Ms"] = "-5"
	noModel := servedByHeaders()
	delete(noModel, "Otari-Model")

	full := ResponseMetadata{
		RequestID:      "request-id",
		Provider:       "azure-eu",
		Model:          "gpt-4o-mini",
		AttemptCount:   intPtr(2),
		Fallback:       boolPtr(true),
		DeploymentPaid: boolPtr(false),
		DurationMs:     intPtr(1234),
	}
	tests := []struct {
		name    string
		headers map[string]string
		want    ResponseMetadata
	}{
		{"all served-by headers", all, full},
		{"no otari headers", nil, ResponseMetadata{}},
		{"malformed values", malformed, ResponseMetadata{
			RequestID: "request-id",
			Provider:  "azure-eu",
			Model:     "gpt-4o-mini",
		}},
		{"model missing", noModel, func() ResponseMetadata {
			m := full
			m.Model = ""
			return m
		}()},
	}
	for _, tc := range tests {
		for endpoint, call := range bufferedMetadataCalls() {
			t.Run(tc.name+"/"+endpoint, func(t *testing.T) {
				t.Parallel()
				// The body model must never be used to fill Otari-Model.
				client := metadataServer(t, tc.headers, `{"id":"payload-id","model":"body-model"}`)
				out, metadata, err := call(t.Context(), client)
				require.NoError(t, err)
				require.NotNil(t, out)
				require.Equal(t, tc.want, metadata)
			})
		}
	}
}

func TestResponseMetadataInlineCost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want *Cost
	}{
		{
			"reported with tool cost",
			`{"id":"x","usage":{"cost_usd":"0.012400","pricing_source":"deployment","tool_cost_usd":"0.000000"}}`,
			&Cost{CostUSD: "0.012400", PricingSource: "deployment", ToolCostUSD: strPtr("0.000000")},
		},
		{
			"reported zero",
			`{"id":"x","usage":{"cost_usd":"0.000000","pricing_source":"defaults"}}`,
			&Cost{CostUSD: "0.000000", PricingSource: "defaults"},
		},
		{"cost without pricing source", `{"id":"x","usage":{"cost_usd":"0.012400"}}`, nil},
		{"pricing source without cost", `{"id":"x","usage":{"pricing_source":"deployment"}}`, nil},
		{"null pricing source", `{"id":"x","usage":{"cost_usd":"0.012400","pricing_source":null}}`, nil},
		{"numeric cost", `{"id":"x","usage":{"cost_usd":0.0124,"pricing_source":"deployment"}}`, nil},
		{"malformed cost", `{"id":"x","usage":{"cost_usd":"0.0124","pricing_source":"deployment"}}`, nil},
		{"no usage", `{"id":"x"}`, nil},
		{"usage not an object", `{"id":"x","usage":"oops"}`, nil},
	}
	for _, tc := range tests {
		for endpoint, call := range bufferedMetadataCalls() {
			t.Run(tc.name+"/"+endpoint, func(t *testing.T) {
				t.Parallel()
				client := metadataServer(t, nil, tc.body)
				out, metadata, err := call(t.Context(), client)
				if tc.name == "usage not an object" && endpoint == "chat" {
					// The typed ChatCompletion decode rejects a string usage;
					// that failure predates metadata and is unchanged.
					require.Error(t, err)
					return
				}
				require.NoError(t, err)
				require.NotNil(t, out)
				require.Equal(t, tc.want, metadata.Cost)
			})
		}
	}
}

func TestPlainMethodsIgnoreInlineCost(t *testing.T) {
	t.Parallel()

	client := metadataServer(t, servedByHeaders(),
		`{"id":"payload-id","usage":{"prompt_tokens":1,"completion_tokens":2,"total_tokens":3,"cost_usd":"0.012400","pricing_source":"deployment"}}`)
	out, err := client.Completion(t.Context(), mockCompletionParams())
	require.NoError(t, err)
	require.Equal(t, &ChatCompletion{
		ID:     "payload-id",
		Object: objectChatCompletion,
		Usage:  &Usage{PromptTokens: 1, CompletionTokens: 2, TotalTokens: 3},
	}, out)

	message, err := client.Message(t.Context(), MessageParams{Model: "model", MaxTokens: 10})
	require.NoError(t, err)
	require.Equal(t, "0.012400", message["usage"].(map[string]any)["cost_usd"])
}

func TestResponseMetadataOnHTTPErrorHasNoCost(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Otari-Request-ID", "request-id")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = fmt.Fprint(w, `{"detail":"upstream","usage":{"cost_usd":"0.100000","pricing_source":"deployment"}}`)
	}))
	t.Cleanup(srv.Close)
	client, err := New(WithBaseURL(srv.URL), WithOtariKey("vk"))
	require.NoError(t, err)

	_, metadata, err := client.MessageWithMetadata(t.Context(), MessageParams{Model: "model", MaxTokens: 10})
	require.Error(t, err)
	require.Equal(t, ResponseMetadata{RequestID: "request-id"}, metadata)
}

func TestResponseMetadataParallelCallsAreIsolated(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Call")
		w.Header().Set("Otari-Request-ID", "request-"+id)
		w.Header().Set("Otari-Provider", "provider-"+id)
		w.Header().Set("Otari-Attempt-Count", id)
		_, _ = fmt.Fprintf(w, `{"id":"payload-%s","usage":{"cost_usd":"0.00000%s","pricing_source":"deployment"}}`, id, id)
	}))
	t.Cleanup(srv.Close)

	const calls = 8
	type result struct {
		n        int
		metadata ResponseMetadata
		err      error
	}
	results := make(chan result, calls)
	client, err := New(WithBaseURL(srv.URL), WithOtariKey("vk"), WithHTTPClient(&http.Client{
		Transport: callIDTransport{},
	}))
	require.NoError(t, err)
	for n := 1; n <= calls; n++ {
		go func() {
			ctx := context.WithValue(t.Context(), callIDKey{}, n)
			_, metadata, err := client.CompletionWithMetadata(ctx, mockCompletionParams())
			results <- result{n, metadata, err}
		}()
	}
	for range calls {
		r := <-results
		require.NoError(t, r.err)
		id := fmt.Sprint(r.n)
		require.Equal(t, "request-"+id, r.metadata.RequestID)
		require.Equal(t, "provider-"+id, r.metadata.Provider)
		require.Equal(t, intPtr(r.n), r.metadata.AttemptCount)
		require.Equal(t, &Cost{CostUSD: "0.00000" + id, PricingSource: "deployment"}, r.metadata.Cost)
	}
}

type callIDKey struct{}

// callIDTransport tags each request with the call number from its context so
// the mock server can answer every parallel call differently.
type callIDTransport struct{}

func (callIDTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("X-Call", fmt.Sprint(r.Context().Value(callIDKey{})))
	return http.DefaultTransport.RoundTrip(r)
}

func TestCompletionStreamMetadataHeaders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		headers map[string]string
		want    ResponseMetadata
	}{
		{"all served-by headers", servedByHeaders(), ResponseMetadata{
			RequestID:      "request-id",
			Provider:       "azure-eu",
			Model:          "gpt-4o-mini",
			AttemptCount:   intPtr(2),
			Fallback:       boolPtr(true),
			DeploymentPaid: boolPtr(false),
			DurationMs:     intPtr(1234),
		}},
		{"no otari headers", nil, ResponseMetadata{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			releaseEvents := make(chan struct{})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				for k, v := range tc.headers {
					w.Header().Set(k, v)
				}
				w.(http.Flusher).Flush()
				select {
				case <-releaseEvents:
				case <-r.Context().Done():
					return
				}
				_, _ = fmt.Fprint(w, "data: {\"id\":\"c\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"hi\"}}]}\n\n")
				_, _ = fmt.Fprint(w, "data: {\"id\":\"c\",\"choices\":[],\"usage\":{\"prompt_tokens\":1,\"completion_tokens\":1,\"total_tokens\":2,\"cost_usd\":\"0.012400\",\"pricing_source\":\"deployment\"}}\n\n")
				_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
			}))
			t.Cleanup(srv.Close)
			client, err := New(WithBaseURL(srv.URL), WithOtariKey("vk"))
			require.NoError(t, err)

			chunks, errs, updates := client.CompletionStreamWithMetadata(t.Context(), mockCompletionParams())
			// Header fields are readable before the first chunk is sent.
			metadata, ok := <-updates
			require.True(t, ok)
			require.Equal(t, tc.want, metadata)
			_, ok = <-updates
			require.False(t, ok)

			close(releaseEvents)
			var n int
			for range chunks {
				n++
			}
			require.Equal(t, 2, n)
			require.NoError(t, <-errs)
			// Stream metadata is sent at open, so it never carries cost.
			require.Nil(t, metadata.Cost)
		})
	}
}
