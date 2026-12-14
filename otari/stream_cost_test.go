package otari

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChunkInlineCost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		payload string
		want    *Cost
	}{
		{
			name:    "include_usage chunk without choices",
			payload: `{"id":"c","choices":[],"usage":{"prompt_tokens":1,"completion_tokens":2,"total_tokens":3,"cost_usd":"0.012400","pricing_source":"deployment"}}`,
			want:    &Cost{CostUSD: "0.012400", PricingSource: "deployment"},
		},
		{
			name:    "include_usage chunk with choices omitted",
			payload: `{"id":"c","usage":{"cost_usd":"0.012400","pricing_source":"deployment","tool_cost_usd":"0.002000"}}`,
			want:    &Cost{CostUSD: "0.012400", PricingSource: "deployment", ToolCostUSD: strPtr("0.002000")},
		},
		{
			name:    "finish_reason chunk with usage",
			payload: `{"id":"c","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"cost_usd":"0.000100","pricing_source":"organization"}}`,
			want:    &Cost{CostUSD: "0.000100", PricingSource: "organization"},
		},
		{
			name:    "known zero",
			payload: `{"id":"c","choices":[],"usage":{"cost_usd":"0.000000","pricing_source":"defaults"}}`,
			want:    &Cost{CostUSD: "0.000000", PricingSource: "defaults"},
		},
		{
			name:    "terminal chunk without cost",
			payload: `{"id":"c","choices":[],"usage":{"prompt_tokens":1,"completion_tokens":2,"total_tokens":3}}`,
		},
		{
			name:    "terminal chunk without usage",
			payload: `{"id":"c","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
		},
		{
			name:    "content chunk with usage is not terminal",
			payload: `{"id":"c","choices":[{"index":0,"delta":{"content":"hi"},"finish_reason":null}],"usage":{"cost_usd":"0.012400","pricing_source":"deployment"}}`,
		},
		{
			name:    "malformed cost amount",
			payload: `{"id":"c","choices":[],"usage":{"cost_usd":"0.01","pricing_source":"deployment"}}`,
		},
		{
			name:    "numeric cost amount",
			payload: `{"id":"c","choices":[],"usage":{"cost_usd":0.0124,"pricing_source":"deployment"}}`,
		},
		{
			name:    "cost without pricing source",
			payload: `{"id":"c","choices":[],"usage":{"cost_usd":"0.012400"}}`,
		},
		{
			name:    "usage is not an object",
			payload: `{"id":"c","choices":[],"usage":"0.012400"}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, chunkInlineCost([]byte(tc.payload)))
		})
	}
}

func TestEventCost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		event string
		want  *Cost
	}{
		{
			name:  "messages message_delta",
			event: `{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":5,"cost_usd":"0.003000","pricing_source":"reported"}}`,
			want:  &Cost{CostUSD: "0.003000", PricingSource: "reported"},
		},
		{
			name:  "messages message_delta with tool cost",
			event: `{"type":"message_delta","usage":{"cost_usd":"0.003000","pricing_source":"reported","tool_cost_usd":"0.001000"}}`,
			want:  &Cost{CostUSD: "0.003000", PricingSource: "reported", ToolCostUSD: strPtr("0.001000")},
		},
		{
			name:  "messages known zero",
			event: `{"type":"message_delta","usage":{"cost_usd":"0.000000","pricing_source":"defaults"}}`,
			want:  &Cost{CostUSD: "0.000000", PricingSource: "defaults"},
		},
		{
			name:  "messages message_delta without cost",
			event: `{"type":"message_delta","usage":{"output_tokens":5}}`,
		},
		{
			name:  "messages message_delta malformed cost",
			event: `{"type":"message_delta","usage":{"cost_usd":"1e-3","pricing_source":"reported"}}`,
		},
		{
			name:  "responses response.completed",
			event: `{"type":"response.completed","response":{"id":"r","usage":{"input_tokens":1,"output_tokens":2,"cost_usd":"0.020000","pricing_source":"organization"}}}`,
			want:  &Cost{CostUSD: "0.020000", PricingSource: "organization"},
		},
		{
			name:  "responses known zero",
			event: `{"type":"response.completed","response":{"usage":{"cost_usd":"0.000000","pricing_source":"deployment"}}}`,
			want:  &Cost{CostUSD: "0.000000", PricingSource: "deployment"},
		},
		{
			name:  "responses response.completed without cost",
			event: `{"type":"response.completed","response":{"usage":{"input_tokens":1}}}`,
		},
		{
			name:  "responses response.completed without response",
			event: `{"type":"response.completed"}`,
		},
		{
			name:  "responses top-level usage is ignored",
			event: `{"type":"response.completed","usage":{"cost_usd":"0.020000","pricing_source":"organization"}}`,
		},
		{
			name:  "message_start is not terminal",
			event: `{"type":"message_start","message":{"usage":{"cost_usd":"0.003000","pricing_source":"reported"}},"usage":{"cost_usd":"0.003000","pricing_source":"reported"}}`,
		},
		{
			name:  "message_stop is not the usage event",
			event: `{"type":"message_stop","usage":{"cost_usd":"0.003000","pricing_source":"reported"}}`,
		},
		{
			name:  "response.incomplete is not terminal usage",
			event: `{"type":"response.incomplete","response":{"usage":{"cost_usd":"0.020000","pricing_source":"organization"}}}`,
		},
		{
			name:  "response.output_text.delta",
			event: `{"type":"response.output_text.delta","delta":"hi"}`,
		},
		{
			name:  "event without type",
			event: `{"usage":{"cost_usd":"0.003000","pricing_source":"reported"}}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var event map[string]any
			require.NoError(t, json.Unmarshal([]byte(tc.event), &event))
			require.Equal(t, tc.want, EventCost(event))
		})
	}
	require.Nil(t, EventCost(nil))
}

// sseCostServer serves events as an SSE stream and records the request body.
func sseCostServer(t *testing.T, events []string, gotBody *string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if gotBody != nil {
			*gotBody = string(body)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Otari-Request-ID", "stream-request")
		for _, e := range events {
			_, _ = fmt.Fprintf(w, "data: %s\n\n", e)
		}
	}))
	t.Cleanup(srv.Close)
	client, err := New(WithBaseURL(srv.URL), WithOtariKey("vk"))
	require.NoError(t, err)
	return client
}

func TestCompletionStreamTerminalCost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		events []string
		want   *Cost
	}{
		{
			name: "include_usage chunk",
			events: []string{
				`{"id":"c","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"hi"}}]}`,
				`{"id":"c","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
				`{"id":"c","object":"chat.completion.chunk","choices":[],"usage":{"prompt_tokens":1,"completion_tokens":2,"total_tokens":3,"cost_usd":"0.012400","pricing_source":"deployment"}}`,
				`[DONE]`,
			},
			want: &Cost{CostUSD: "0.012400", PricingSource: "deployment"},
		},
		{
			name: "known zero",
			events: []string{
				`{"id":"c","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
				`{"id":"c","choices":[],"usage":{"prompt_tokens":1,"completion_tokens":2,"total_tokens":3,"cost_usd":"0.000000","pricing_source":"defaults"}}`,
				`[DONE]`,
			},
			want: &Cost{CostUSD: "0.000000", PricingSource: "defaults"},
		},
		{
			name: "unpriced",
			events: []string{
				`{"id":"c","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
				`{"id":"c","choices":[],"usage":{"prompt_tokens":1,"completion_tokens":2,"total_tokens":3}}`,
				`[DONE]`,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var body string
			client := sseCostServer(t, tc.events, &body)
			params := mockCompletionParams()
			params.StreamOptions = &StreamOptions{IncludeUsage: true}
			chunks, errs, metadata := client.CompletionStreamWithMetadata(t.Context(), params)

			opened, ok := <-metadata
			require.True(t, ok)
			require.Nil(t, opened.Cost, "the metadata value is sent at open, before any cost")

			var got []ChatCompletionChunk
			for chunk := range chunks {
				got = append(got, chunk)
			}
			require.NoError(t, <-errs)
			require.Contains(t, body, `"include_usage":true`)
			require.NotEmpty(t, got)
			for _, chunk := range got[:len(got)-1] {
				require.Nil(t, chunk.Cost)
			}
			last := got[len(got)-1]
			require.NotNil(t, last.Usage)
			require.Equal(t, 3, last.Usage.TotalTokens)
			require.Equal(t, tc.want, last.Cost)

			encoded, err := json.Marshal(last)
			require.NoError(t, err)
			require.NotContains(t, string(encoded), "cost")
			require.NotContains(t, string(encoded), "Cost")
		})
	}
}

func TestMessageStreamTerminalCost(t *testing.T) {
	t.Parallel()

	client := sseCostServer(t, []string{
		`{"type":"message_start","message":{"id":"m","usage":{"input_tokens":3,"output_tokens":0}}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"hi"}}`,
		`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":5,"cost_usd":"0.003000","pricing_source":"reported","tool_cost_usd":"0.001000"}}`,
		`{"type":"message_stop"}`,
	}, nil)
	events, errs := client.MessageStream(t.Context(), MessageParams{Model: "model", MaxTokens: 10})

	var costs []*Cost
	var types []string
	for event := range events {
		types = append(types, event["type"].(string))
		costs = append(costs, EventCost(event))
	}
	require.NoError(t, <-errs)
	require.Equal(t, []string{"message_start", "content_block_delta", "message_delta", "message_stop"}, types)
	require.Equal(t, []*Cost{
		nil,
		nil,
		{CostUSD: "0.003000", PricingSource: "reported", ToolCostUSD: strPtr("0.001000")},
		nil,
	}, costs)
}

func TestResponseStreamTerminalCost(t *testing.T) {
	t.Parallel()

	client := sseCostServer(t, []string{
		`{"type":"response.created","response":{"id":"r","status":"in_progress"}}`,
		`{"type":"response.output_text.delta","delta":"hi"}`,
		`{"type":"response.completed","response":{"id":"r","status":"completed","usage":{"input_tokens":1,"output_tokens":2,"total_tokens":3,"cost_usd":"0.000000","pricing_source":"organization"}}}`,
	}, nil)
	events, errs := client.ResponseStream(t.Context(), ResponseParams{Model: "model", Input: "hi"})

	var costs []*Cost
	for event := range events {
		costs = append(costs, EventCost(event))
	}
	require.NoError(t, <-errs)
	require.Equal(t, []*Cost{nil, nil, {CostUSD: "0.000000", PricingSource: "organization"}}, costs)
}

func TestStreamTerminalCostCancelledBeforeTerminalEvent(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"type\":\"message_start\",\"message\":{\"id\":\"m\"}}\n\n")
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	client, err := New(WithBaseURL(srv.URL), WithOtariKey("vk"))
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	events, errs := client.MessageStream(ctx, MessageParams{Model: "model", MaxTokens: 10})
	first, ok := <-events
	require.True(t, ok)
	require.Nil(t, EventCost(first))
	cancel()
	for event := range events {
		require.Nil(t, EventCost(event))
	}
	require.Error(t, <-errs)
}

func TestChatCompletionChunkCostIsNotEncoded(t *testing.T) {
	t.Parallel()

	chunk := ChatCompletionChunk{ID: "c", Cost: &Cost{CostUSD: "0.012400", PricingSource: "deployment"}}
	encoded, err := json.Marshal(chunk)
	require.NoError(t, err)
	require.False(t, strings.Contains(string(encoded), "0.012400"))

	var decoded ChatCompletionChunk
	require.NoError(t, json.Unmarshal([]byte(`{"id":"c","choices":[],"usage":{"total_tokens":3,"cost_usd":"0.012400","pricing_source":"deployment"}}`), &decoded))
	require.Nil(t, decoded.Cost, "plain JSON decoding leaves Cost unset; the stream reader fills it")
}
