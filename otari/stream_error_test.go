package otari

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStreamingErrorEventIsReturned(t *testing.T) {
	t.Parallel()

	const failure = `{"error":{"message":"An error occurred during streaming","type":"server_error"}}`

	messages := []Message{{Role: RoleUser, Content: "hi"}}
	tests := []struct {
		name   string
		body   string
		stream func(context.Context, *Client) error
	}{
		{
			name: "chat completion",
			body: "data: " + failure + "\n\ndata: [DONE]\n\n",
			stream: func(ctx context.Context, c *Client) error {
				chunks, errs := c.CompletionStream(ctx, CompletionParams{Model: "m", Messages: messages})
				for chunk := range chunks {
					t.Errorf("unexpected chunk: %+v", chunk)
				}
				return <-errs
			},
		},
		{
			name: "message",
			body: "event: error\ndata: " +
				`{"type":"error","error":{"type":"api_error","message":"An error occurred during streaming"}}` + "\n\n",
			stream: func(ctx context.Context, c *Client) error {
				events, errs := c.MessageStream(ctx, MessageParams{Model: "m", Messages: []map[string]any{{"role": "user", "content": "hi"}}, MaxTokens: 16})
				for evt := range events {
					t.Errorf("unexpected event: %v", evt)
				}
				return <-errs
			},
		},
		{
			name: "response",
			body: "event: error\ndata: " + failure + "\n\n",
			stream: func(ctx context.Context, c *Client) error {
				events, errs := c.ResponseStream(ctx, ResponseParams{Model: "m", Input: "hi"})
				for evt := range events {
					t.Errorf("unexpected event: %v", evt)
				}
				return <-errs
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = io.WriteString(w, tc.body)
			}))
			t.Cleanup(srv.Close)

			client, err := New(WithBaseURL(srv.URL), WithOtariKey("k"))
			require.NoError(t, err)

			err = tc.stream(context.Background(), client)
			require.ErrorIs(t, err, ErrProvider)
			require.ErrorContains(t, err, "An error occurred during streaming")
		})
	}
}
