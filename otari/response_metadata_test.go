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
