package otari

import (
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
		stream func(*testing.T, *Client) error
	}{
		{
			name: "chat completion",
			body: "data: " + `{"id":"partial","choices":[{"index":0,"delta":{"content":"hi"}}]}` +
				"\n\ndata: " + failure + "\n\ndata: [DONE]\n\n",
			stream: func(t *testing.T, c *Client) error {
				chunks, errs := c.CompletionStream(t.Context(), CompletionParams{Model: "m", Messages: messages})
				chunk, ok := <-chunks
				require.True(t, ok)
				require.Equal(t, "partial", chunk.ID)
				require.Len(t, chunk.Choices, 1)
				require.Equal(t, "hi", chunk.Choices[0].Delta.Content)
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
			stream: func(t *testing.T, c *Client) error {
				events, errs := c.MessageStream(t.Context(), MessageParams{Model: "m", Messages: []map[string]any{{"role": "user", "content": "hi"}}, MaxTokens: 16})
				for evt := range events {
					t.Errorf("unexpected event: %v", evt)
				}
				return <-errs
			},
		},
		{
			name: "response",
			body: "event: error\ndata: " + failure + "\n\n",
			stream: func(t *testing.T, c *Client) error {
				events, errs := c.ResponseStream(t.Context(), ResponseParams{Model: "m", Input: "hi"})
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

			err = tc.stream(t, client)
			require.ErrorIs(t, err, ErrProvider)
			require.ErrorContains(t, err, "An error occurred during streaming")
		})
	}
}

func TestStreamErrorWithoutUsableMessage(t *testing.T) {
	t.Parallel()

	for _, payload := range []string{
		`{"error":{}}`,
		`{"error":{"message":""}}`,
		`{"error":{"message":null}}`,
		`{"error":{"message":{"unrecognized":"value"}}}`,
	} {
		err := streamError([]byte(payload))
		require.ErrorIs(t, err, ErrProvider, "payload: %s", payload)
		require.ErrorContains(t, err, "An error occurred during streaming", "payload: %s", payload)
	}
}
