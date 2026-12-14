package otari

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	// Note: Not using t.Parallel() here because child tests use t.Setenv.

	t.Run("returns error when base URL is missing", func(t *testing.T) {
		t.Setenv(envAPIBase, "")

		client, err := New()
		require.Nil(t, client)
		require.Error(t, err)
		require.Contains(t, err.Error(), "otari base URL is required")
	})

	t.Run("creates client with base URL from env", func(t *testing.T) {
		t.Setenv(envAPIBase, "http://localhost:8000")
		t.Setenv(envPlatformToken, "")
		t.Setenv(envAPIKey, "")

		client, err := New()
		require.NoError(t, err)
		require.NotNil(t, client)
		require.Equal(t, providerName, client.Name())
	})

	t.Run("creates client with explicit base URL", func(t *testing.T) {
		t.Setenv(envAPIBase, "")
		t.Setenv(envPlatformToken, "")

		client, err := New(WithBaseURL("http://localhost:8000"))
		require.NoError(t, err)
		require.NotNil(t, client)
	})

	t.Run("creates platform mode client with explicit API key", func(t *testing.T) {
		t.Setenv(envAPIBase, "")
		t.Setenv(envPlatformToken, "")

		client, err := New(
			WithBaseURL("http://localhost:8000"),
			WithAPIKey("tk_test_token"),
			WithPlatformMode(),
		)
		require.NoError(t, err)
		require.NotNil(t, client)
		require.True(t, client.platformMode)
	})

	t.Run("auto-detects platform mode from env token", func(t *testing.T) {
		t.Setenv(envAPIBase, "http://localhost:8000")
		t.Setenv(envPlatformToken, "tk_auto_detected")
		t.Setenv(envAPIKey, "")

		client, err := New()
		require.NoError(t, err)
		require.NotNil(t, client)
		require.True(t, client.platformMode)
	})

	t.Run("returns error when platform mode has no token", func(t *testing.T) {
		t.Setenv(envAPIBase, "http://localhost:8000")
		t.Setenv(envPlatformToken, "")

		client, err := New(WithPlatformMode())
		require.Nil(t, client)
		require.Error(t, err)
		require.Contains(t, err.Error(), "platform mode requires a token")
	})

	t.Run("creates non-platform client with otari key from env", func(t *testing.T) {
		t.Setenv(envAPIBase, "http://localhost:8000")
		t.Setenv(envAPIKey, "gw_test_key")
		t.Setenv(envPlatformToken, "")

		client, err := New()
		require.NoError(t, err)
		require.NotNil(t, client)
		require.False(t, client.platformMode)
	})

	t.Run("creates non-platform client with WithOtariKey", func(t *testing.T) {
		t.Setenv(envAPIBase, "")
		t.Setenv(envPlatformToken, "")

		client, err := New(
			WithBaseURL("http://localhost:8000"),
			WithOtariKey("gw_explicit_key"),
		)
		require.NoError(t, err)
		require.NotNil(t, client)
		require.False(t, client.platformMode)
	})

	t.Run("platform mode defaults to hosted base URL with explicit API key", func(t *testing.T) {
		t.Setenv(envAPIBase, "")
		t.Setenv(envPlatformToken, "")

		client, err := New(
			WithAPIKey("tk_x"),
			WithPlatformMode(),
		)
		require.NoError(t, err)
		require.NotNil(t, client)
		require.True(t, client.platformMode)
		require.Equal(t, defaultPlatformBaseURL, client.apiBase)
	})

	t.Run("platform mode defaults to hosted base URL with OTARI_AI_TOKEN env", func(t *testing.T) {
		t.Setenv(envAPIBase, "")
		t.Setenv(envPlatformToken, "tk_from_env")
		t.Setenv(envAPIKey, "")

		client, err := New()
		require.NoError(t, err)
		require.NotNil(t, client)
		require.True(t, client.platformMode)
		require.Equal(t, defaultPlatformBaseURL, client.apiBase)
		require.Equal(t, "tk_from_env", client.platformToken)
	})

	t.Run("non-platform mode still requires base URL when none provided", func(t *testing.T) {
		t.Setenv(envAPIBase, "")
		t.Setenv(envPlatformToken, "")
		t.Setenv(envAPIKey, "")

		client, err := New(WithOtariKey("gw_key"))
		require.Nil(t, client)
		require.Error(t, err)
		require.Contains(t, err.Error(), "otari base URL is required")
	})

	t.Run("explicit base URL overrides hosted default in platform mode", func(t *testing.T) {
		t.Setenv(envAPIBase, "")
		t.Setenv(envPlatformToken, "")

		client, err := New(
			WithBaseURL("http://localhost:8000"),
			WithAPIKey("tk_x"),
			WithPlatformMode(),
		)
		require.NoError(t, err)
		require.NotNil(t, client)
		require.True(t, client.platformMode)
		require.Equal(t, "http://localhost:8000", client.apiBase)
	})

	t.Run("forwards custom timeout to underlying client", func(t *testing.T) {
		t.Setenv(envAPIBase, "")
		t.Setenv(envPlatformToken, "")

		client, err := New(
			WithBaseURL("http://localhost:8000"),
			WithTimeout(30*time.Second),
		)
		require.NoError(t, err)
		require.NotNil(t, client)
	})

	t.Run("forwards custom HTTP client to platform mode client", func(t *testing.T) {
		t.Setenv(envAPIBase, "")
		t.Setenv(envPlatformToken, "")

		var capturedHeaders http.Header
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedHeaders = r.Header.Clone()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(mockCompletionResponse("test")))
		}))
		t.Cleanup(srv.Close)

		customClient := &http.Client{Timeout: 5 * time.Second}
		client, err := New(
			WithBaseURL(srv.URL),
			WithAPIKey("tk_test"),
			WithHTTPClient(customClient),
			WithPlatformMode(),
		)
		require.NoError(t, err)

		ctx := context.Background()
		_, err = client.Completion(ctx, mockCompletionParams())
		require.NoError(t, err)

		// Platform mode: API key sent as standard Bearer auth.
		require.Equal(t, bearerPrefix+"tk_test", capturedHeaders.Get("Authorization"))
	})

	t.Run("forwards custom HTTP client transport in non-platform mode", func(t *testing.T) {
		t.Setenv(envAPIBase, "")
		t.Setenv(envPlatformToken, "")

		var capturedHeaders http.Header
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			capturedHeaders = r.Header.Clone()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(mockCompletionResponse("test")))
		}))
		t.Cleanup(srv.Close)

		customTransport := &mockRoundTripper{base: http.DefaultTransport}
		customClient := &http.Client{Transport: customTransport}
		client, err := New(
			WithBaseURL(srv.URL),
			WithHTTPClient(customClient),
			WithOtariKey("gw_key"),
		)
		require.NoError(t, err)

		ctx := context.Background()
		_, err = client.Completion(ctx, mockCompletionParams())
		require.NoError(t, err)

		// Non-platform mode: otari key sent via custom header.
		require.Equal(t, bearerPrefix+"gw_key", capturedHeaders.Get(apiKeyHeaderName))
		// Custom transport should have been used (wrapped by headerTransport).
		require.True(t, customTransport.called, "custom transport should be used as base")
	})
}

func TestProviderName(t *testing.T) {
	t.Parallel()

	client, err := New(WithBaseURL("http://localhost:8000"))
	require.NoError(t, err)
	require.Equal(t, providerName, client.Name())
}

func TestCapabilities(t *testing.T) {
	t.Parallel()

	client, err := New(WithBaseURL("http://localhost:8000"))
	require.NoError(t, err)

	caps := client.Capabilities()

	require.True(t, caps.Completion)
	require.True(t, caps.CompletionImage)
	require.True(t, caps.CompletionPDF)
	require.True(t, caps.CompletionReasoning)
	require.True(t, caps.CompletionStreaming)
	require.True(t, caps.CompletionTools)
	require.True(t, caps.Embedding)
	require.True(t, caps.ListModels)
	require.True(t, caps.Moderation)
	require.True(t, caps.Rerank)
}

func TestPlatformModeDetection(t *testing.T) {
	// Note: Not using t.Parallel() because subtests use t.Setenv.

	tests := []struct {
		name             string
		envPlatformToken string
		envAPIKey        string
		apiKey           string
		otariKey         string
		wantPlatform     bool
	}{
		{
			name:             "does not auto-detect when API key is explicitly set",
			envPlatformToken: "tk_auto",
			apiKey:           "explicit_key",
			wantPlatform:     false,
		},
		{
			name:             "does not auto-detect when otari key is explicitly set",
			envPlatformToken: "tk_auto",
			otariKey:         "gw_key",
			wantPlatform:     false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(envAPIBase, "http://localhost:8000")
			t.Setenv(envPlatformToken, tc.envPlatformToken)
			t.Setenv(envAPIKey, tc.envAPIKey)

			var opts []Option
			if tc.apiKey != "" {
				opts = append(opts, WithAPIKey(tc.apiKey))
			}
			if tc.otariKey != "" {
				opts = append(opts, WithOtariKey(tc.otariKey))
			}

			client, err := New(opts...)
			require.NoError(t, err)
			require.Equal(t, tc.wantPlatform, client.platformMode)
		})
	}
}

// TestExtraValueHandling verifies that the config extra mechanism correctly
// ignores wrong-typed values (silent fallthrough) and honours valid ones.
func TestExtraValueHandling(t *testing.T) {
	// Note: Not using t.Parallel() because subtests use t.Setenv.

	tests := []struct {
		name              string
		extraKey          string
		extraValue        any
		envAPIKey         string
		apiKey            string
		otariKey          string
		wantAPIKeyHeader  string // expected Otari-Key value; empty means header must not be sent.
		wantAuthorization string // expected Authorization value.
	}{
		{
			name:              "string otari_key is forwarded as the otari key header",
			extraKey:          extraKeyOtariKey,
			extraValue:        "valid_key",
			wantAPIKeyHeader:  bearerPrefix + "valid_key",
			wantAuthorization: "",
		},
		{
			name:              "int otari_key is silently ignored",
			extraKey:          extraKeyOtariKey,
			extraValue:        123,
			wantAPIKeyHeader:  "",
			wantAuthorization: "",
		},
		{
			name:              "empty-string otari_key is treated as unset",
			extraKey:          extraKeyOtariKey,
			extraValue:        "",
			wantAPIKeyHeader:  "",
			wantAuthorization: "",
		},
		{
			name:              "empty-string otari_key falls through to OTARI_API_KEY env var",
			extraKey:          extraKeyOtariKey,
			extraValue:        "",
			envAPIKey:         "env_fallback_key",
			wantAPIKeyHeader:  bearerPrefix + "env_fallback_key",
			wantAuthorization: "",
		},
		{
			name:              "bool platform_mode enables platform-mode Bearer auth",
			extraKey:          extraKeyPlatformMode,
			extraValue:        true,
			apiKey:            "platform_token",
			wantAPIKeyHeader:  "",
			wantAuthorization: bearerPrefix + "platform_token",
		},
		{
			// Passing a string instead of bool must not flip into platform mode.
			name:              "string platform_mode is silently ignored",
			extraKey:          extraKeyPlatformMode,
			extraValue:        "true",
			apiKey:            "platform_token",
			otariKey:          "gw_key",
			wantAPIKeyHeader:  bearerPrefix + "gw_key",
			wantAuthorization: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(envAPIBase, "")
			t.Setenv(envAPIKey, tc.envAPIKey)
			t.Setenv(envPlatformToken, "")

			var (
				mu              sync.Mutex
				capturedHeaders http.Header
			)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				capturedHeaders = r.Header.Clone()
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(mockCompletionResponse("ok")))
			}))
			t.Cleanup(srv.Close)

			opts := []Option{
				WithBaseURL(srv.URL),
				withExtra(tc.extraKey, tc.extraValue),
			}
			if tc.apiKey != "" {
				opts = append(opts, WithAPIKey(tc.apiKey))
			}
			if tc.otariKey != "" {
				opts = append(opts, WithOtariKey(tc.otariKey))
			}

			client, err := New(opts...)
			require.NoError(t, err)

			_, err = client.Completion(context.Background(), mockCompletionParams())
			require.NoError(t, err)

			mu.Lock()
			defer mu.Unlock()

			require.Equal(t, tc.wantAPIKeyHeader, capturedHeaders.Get(apiKeyHeaderName))
			require.Equal(t, tc.wantAuthorization, capturedHeaders.Get("Authorization"))
		})
	}
}

func TestHeaderTransport(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		header     string
		value      string
		wantHeader string
		wantValue  string
	}{
		{
			name:       "injects otari header",
			header:     apiKeyHeaderName,
			value:      bearerPrefix + "test-key",
			wantHeader: apiKeyHeaderName,
			wantValue:  bearerPrefix + "test-key",
		},
		{
			name:       "overwrites existing header value",
			header:     "Authorization",
			value:      bearerPrefix + "new-token",
			wantHeader: "Authorization",
			wantValue:  bearerPrefix + "new-token",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var capturedHeaders http.Header
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				capturedHeaders = r.Header.Clone()
				w.WriteHeader(http.StatusOK)
			}))
			t.Cleanup(srv.Close)

			transport := &headerTransport{
				base:   http.DefaultTransport,
				header: tc.header,
				value:  tc.value,
			}

			req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
			require.NoError(t, err)

			resp, err := transport.RoundTrip(req)
			require.NoError(t, err)
			defer func() { _ = resp.Body.Close() }()

			require.Equal(t, tc.wantValue, capturedHeaders.Get(tc.wantHeader))
		})
	}

	t.Run("does not mutate original request", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		t.Cleanup(srv.Close)

		transport := &headerTransport{
			base:   http.DefaultTransport,
			header: apiKeyHeaderName,
			value:  bearerPrefix + "key",
		}

		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
		require.NoError(t, err)

		resp, err := transport.RoundTrip(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()

		// Original request should not have the injected header.
		require.Empty(t, req.Header.Get(apiKeyHeaderName))
	})
}

func TestNonPlatformModeSendsCustomHeader(t *testing.T) {
	t.Parallel()

	var (
		mu              sync.Mutex
		capturedHeaders http.Header
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		capturedHeaders = r.Header.Clone()
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(mockCompletionResponse("hello")))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("gw_test_key_123"),
	)
	require.NoError(t, err)

	ctx := context.Background()
	_, err = client.Completion(ctx, mockCompletionParams())
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()

	require.Equal(t, bearerPrefix+"gw_test_key_123", capturedHeaders.Get(apiKeyHeaderName))
}

func TestPlatformModeSendsBearerAuth(t *testing.T) {
	t.Parallel()

	var (
		mu              sync.Mutex
		capturedHeaders http.Header
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		capturedHeaders = r.Header.Clone()
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(mockCompletionResponse("hello")))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithAPIKey("tk_platform_token"),
		WithPlatformMode(),
	)
	require.NoError(t, err)

	ctx := context.Background()
	_, err = client.Completion(ctx, mockCompletionParams())
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()

	require.Equal(t, bearerPrefix+"tk_platform_token", capturedHeaders.Get("Authorization"))
	require.Empty(t, capturedHeaders.Get(apiKeyHeaderName),
		"platform mode should not send otari key header")
}

func TestCompletion(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "chatcmpl-gw",
			"object": "chat.completion",
			"created": 1700000000,
			"model": "openai:gpt-4o-mini",
			"choices": [{
				"index": 0,
				"message": {"role": "assistant", "content": "Hello from otari!", "reasoning": "Prepare a greeting."},
				"finish_reason": "stop"
			}],
			"usage": {"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15}
		}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(WithBaseURL(srv.URL))
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.Completion(ctx, CompletionParams{
		Model:    "openai:gpt-4o-mini",
		Messages: []Message{{Role: RoleUser, Content: "hello"}},
	})
	require.NoError(t, err)

	require.Equal(t, "chatcmpl-gw", resp.ID)
	require.Equal(t, objectChatCompletion, resp.Object)
	require.Len(t, resp.Choices, 1)
	require.Equal(t, "Hello from otari!", resp.Choices[0].Message.ContentString())
	require.Equal(t, &Reasoning{Content: "Prepare a greeting."}, resp.Choices[0].Message.Reasoning)
	require.Equal(t, RoleAssistant, resp.Choices[0].Message.Role)
	require.Equal(t, FinishReasonStop, resp.Choices[0].FinishReason)
	require.NotNil(t, resp.Usage)
	require.Equal(t, 15, resp.Usage.TotalTokens)
}

func TestCompletionStream(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		reasoning := `{"id":"chatcmpl-gw","object":"chat.completion.chunk","created":1700000000,"model":"test-model","choices":[{"index":0,"delta":{"role":"assistant","reasoning":"Prepare a greeting."},"finish_reason":null}]}`
		chunk := `{"id":"chatcmpl-gw","object":"chat.completion.chunk","created":1700000000,"model":"test-model","choices":[{"index":0,"delta":{"content":"hello"},"finish_reason":null}]}`
		done := `{"id":"chatcmpl-gw","object":"chat.completion.chunk","created":1700000000,"model":"test-model","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`

		_, _ = fmt.Fprintf(w, "data: %s\n\n", reasoning)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", done)
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)

	client, err := New(WithBaseURL(srv.URL))
	require.NoError(t, err)

	ctx := context.Background()
	chunks, errs := client.CompletionStream(ctx, CompletionParams{
		Model:    "openai:gpt-4o-mini",
		Messages: []Message{{Role: RoleUser, Content: "hello"}},
	})

	var content strings.Builder
	var reasoning strings.Builder
	chunkCount := 0

	for chunk := range chunks {
		chunkCount++
		require.Equal(t, objectChatCompletionChunk, chunk.Object)
		if len(chunk.Choices) > 0 {
			delta := chunk.Choices[0].Delta
			content.WriteString(delta.Content)
			if delta.Reasoning != nil {
				reasoning.WriteString(delta.Reasoning.Content)
			}
		}
	}

	err = <-errs
	require.NoError(t, err)

	require.Greater(t, chunkCount, 0)
	require.Equal(t, "hello", content.String())
	require.Equal(t, "Prepare a greeting.", reasoning.String())
}

func TestMessageReasoningOptionalShapes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		payload string
		want    *Reasoning
	}{
		{"object", `{"reasoning":{"content":"Prepare a greeting."}}`, &Reasoning{Content: "Prepare a greeting."}},
		{"null", `{"reasoning":null}`, nil},
		{"omitted", `{}`, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var msg Message
			require.NoError(t, json.Unmarshal([]byte(tt.payload), &msg))
			require.Equal(t, tt.want, msg.Reasoning)
		})
	}
}

func TestCompletionStreamToolCallIndices(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")

		chunk := `{"id":"chatcmpl-gw","object":"chat.completion.chunk","created":1700000000,"model":"test-model","choices":[{"index":0,"delta":{"tool_calls":[` +
			`{"index":0,"id":"call_halifax","type":"function","function":{"name":"weather","arguments":"{\"city\":\"Halifax\"}"}},` +
			`{"index":1,"id":"call_toronto","type":"function","function":{"name":"weather","arguments":"{\"city\":\"Toronto\"}"}},` +
			`{"id":"call_no_index","type":"function","function":{"name":"weather","arguments":"{}"}}` +
			`]},"finish_reason":null}]}`

		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)

	client, err := New(WithBaseURL(srv.URL))
	require.NoError(t, err)

	chunks, errs := client.CompletionStream(context.Background(), mockCompletionParams())
	var calls []ToolCall
	for chunk := range chunks {
		for _, choice := range chunk.Choices {
			calls = append(calls, choice.Delta.ToolCalls...)
		}
	}
	require.NoError(t, <-errs)
	require.Len(t, calls, 3)

	require.NotNil(t, calls[0].Index)
	require.Equal(t, 0, *calls[0].Index)
	require.Equal(t, "call_halifax", calls[0].ID)
	require.NotNil(t, calls[1].Index)
	require.Equal(t, 1, *calls[1].Index)
	require.Equal(t, "call_toronto", calls[1].ID)
	require.Nil(t, calls[2].Index)

	// An absent index must stay absent when the call is sent back in a request.
	encoded, err := json.Marshal(calls[2])
	require.NoError(t, err)
	require.NotContains(t, string(encoded), `"index"`)
}

func TestStreamingContextCancellation(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")

		// Send chunks slowly so context cancellation happens mid-stream.
		for i := range 100 {
			chunk := fmt.Sprintf(
				`{"id":"chatcmpl-gw","object":"chat.completion.chunk","created":1700000000,"model":"test-model","choices":[{"index":0,"delta":{"content":"chunk-%d"},"finish_reason":null}]}`,
				i,
			)
			_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			time.Sleep(10 * time.Millisecond)
		}
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)

	client, err := New(WithBaseURL(srv.URL))
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	chunks, errs := client.CompletionStream(ctx, mockCompletionParams())

	// Read a few chunks then cancel.
	chunkCount := 0
	for range chunks {
		chunkCount++
		if chunkCount >= 3 {
			cancel()
			break
		}
	}

	// Drain remaining chunks (channel will close after goroutine detects cancellation).
	for range chunks {
	}

	err = <-errs
	// After context cancellation, we must get a context error, not nil.
	require.Error(t, err)
	require.ErrorIs(t, err, context.Canceled)
}

func TestConvertError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
		body       string
		wantErr    error
	}{
		{
			name:       "401 returns AuthenticationError",
			statusCode: http.StatusUnauthorized,
			body:       `{"error": {"message": "invalid token", "type": "auth_error", "code": "invalid_api_key"}}`,
			wantErr:    ErrAuthentication,
		},
		{
			name:       "402 returns InsufficientFundsError",
			statusCode: http.StatusPaymentRequired,
			body:       `{"error": {"message": "payment required", "type": "insufficient_funds", "code": "insufficient_funds"}}`,
			wantErr:    ErrInsufficientFunds,
		},
		{
			name:       "404 returns ModelNotFoundError",
			statusCode: http.StatusNotFound,
			body:       `{"error": {"message": "model not found", "type": "not_found", "code": "model_not_found"}}`,
			wantErr:    ErrModelNotFound,
		},
		{
			name:       "429 returns RateLimitError",
			statusCode: http.StatusTooManyRequests,
			body:       `{"error": {"message": "rate limit exceeded", "type": "rate_limit", "code": "rate_limit_exceeded"}}`,
			wantErr:    ErrRateLimit,
		},
		{
			name:       "502 returns UpstreamProviderError",
			statusCode: http.StatusBadGateway,
			body:       `{"error": {"message": "upstream error", "type": "upstream_error", "code": "upstream_error"}}`,
			wantErr:    ErrUpstreamProvider,
		},
		{
			name:       "504 returns TimeoutError",
			statusCode: http.StatusGatewayTimeout,
			body:       `{"error": {"message": "otari timeout", "type": "timeout", "code": "timeout"}}`,
			wantErr:    ErrTimeout,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.statusCode)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(srv.Close)

			client, err := New(
				WithBaseURL(srv.URL),
				WithAPIKey("tk_test"),
				WithPlatformMode(),
			)
			require.NoError(t, err)

			ctx := context.Background()
			_, err = client.Completion(ctx, mockCompletionParams())

			require.Error(t, err)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestNonPlatformModeAlsoConvertsErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
		body       string
		wantErr    error
	}{
		{
			name:       "402 in non-platform mode",
			statusCode: http.StatusPaymentRequired,
			body:       `{"error": {"message": "payment required", "type": "insufficient_funds", "code": "insufficient_funds"}}`,
			wantErr:    ErrInsufficientFunds,
		},
		{
			name:       "502 in non-platform mode",
			statusCode: http.StatusBadGateway,
			body:       `{"error": {"message": "upstream error", "type": "upstream_error", "code": "upstream_error"}}`,
			wantErr:    ErrUpstreamProvider,
		},
		{
			name:       "504 in non-platform mode",
			statusCode: http.StatusGatewayTimeout,
			body:       `{"error": {"message": "otari timeout", "type": "timeout", "code": "timeout"}}`,
			wantErr:    ErrTimeout,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.statusCode)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(srv.Close)

			client, err := New(WithBaseURL(srv.URL))
			require.NoError(t, err)
			require.False(t, client.platformMode)

			ctx := context.Background()
			_, err = client.Completion(ctx, mockCompletionParams())

			require.Error(t, err)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestStreamingErrorConversion(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write(
			[]byte(
				`{"error": {"message": "payment required", "type": "insufficient_funds", "code": "insufficient_funds"}}`,
			),
		)
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithAPIKey("tk_test"),
		WithPlatformMode(),
	)
	require.NoError(t, err)

	ctx := context.Background()
	chunks, errs := client.CompletionStream(ctx, mockCompletionParams())

	// Drain chunks channel.
	for range chunks {
	}

	err = <-errs
	require.Error(t, err)
	require.ErrorIs(t, err, ErrInsufficientFunds)
}

func TestCompletionRequestBody(t *testing.T) {
	t.Parallel()

	var (
		mu   sync.Mutex
		body map[string]any
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		mu.Lock()
		_ = json.Unmarshal(raw, &body)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(mockCompletionResponse("ok")))
	}))
	t.Cleanup(srv.Close)

	client, err := New(WithBaseURL(srv.URL))
	require.NoError(t, err)

	temp := 0.7
	ctx := context.Background()
	_, err = client.Completion(ctx, CompletionParams{
		Model:       "openai:gpt-4o-mini",
		Messages:    []Message{{Role: RoleUser, Content: "test"}},
		Temperature: &temp,
	})
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()

	require.Equal(t, "openai:gpt-4o-mini", body["model"])
	require.InDelta(t, 0.7, body["temperature"], 0.01)
}

func TestValidationErrors(t *testing.T) {
	t.Parallel()

	client, err := New(WithBaseURL("http://localhost:9999"))
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("empty model returns error", func(t *testing.T) {
		t.Parallel()

		_, err := client.Completion(ctx, CompletionParams{
			Messages: []Message{{Role: RoleUser, Content: "hello"}},
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "model is required")
	})

	t.Run("empty messages returns error", func(t *testing.T) {
		t.Parallel()

		_, err := client.Completion(ctx, CompletionParams{
			Model:    "openai:gpt-4o-mini",
			Messages: []Message{},
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "at least one message is required")
	})
}

func TestConvertErrorNilPassthrough(t *testing.T) {
	t.Parallel()

	client, err := New(WithBaseURL("http://localhost:8000"))
	require.NoError(t, err)

	require.Nil(t, client.ConvertError(nil))
}

// --- Batch tests ---

func TestCreateBatchSuccess(t *testing.T) {
	t.Parallel()

	var capturedBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/api/v1/batches", r.URL.Path)

		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &capturedBody))

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "batch_abc123",
			"object": "batch",
			"endpoint": "/v1/chat/completions",
			"status": "validating",
			"created_at": 1714502400,
			"completion_window": "24h",
			"request_counts": {"total": 2, "completed": 0, "failed": 0},
			"metadata": {"key": "value"},
			"provider": "openai"
		}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("test-key"),
	)
	require.NoError(t, err)

	batch, err := client.CreateBatch(context.Background(), CreateBatchParams{
		Model: "openai:gpt-4o-mini",
		Requests: []BatchRequestItem{
			{
				CustomID: "req-1",
				Body: map[string]any{
					"messages":   []any{map[string]any{"role": "user", "content": "Hello"}},
					"max_tokens": 100,
				},
			},
		},
		CompletionWindow: "24h",
		Metadata:         map[string]string{"key": "value"},
	})
	require.NoError(t, err)
	require.Equal(t, "batch_abc123", batch.ID)
	require.Equal(t, "batch", batch.Object)
	require.Equal(t, "/v1/chat/completions", batch.Endpoint)
	require.Equal(t, BatchStatusValidating, batch.Status)
	require.Equal(t, int64(1714502400), batch.CreatedAt)
	require.Equal(t, "24h", batch.CompletionWindow)
	require.NotNil(t, batch.RequestCounts)
	require.Equal(t, 2, batch.RequestCounts.Total)
	require.Equal(t, 0, batch.RequestCounts.Completed)
	require.Equal(t, 0, batch.RequestCounts.Failed)
	require.Equal(t, "openai", batch.Provider)
	require.Equal(t, map[string]string{"key": "value"}, batch.Metadata)

	// Verify the request body.
	require.Equal(t, "openai:gpt-4o-mini", capturedBody["model"])
	require.Equal(t, "24h", capturedBody["completion_window"])
}

func TestCreateBatchSendsAuthHeader(t *testing.T) {
	t.Parallel()

	var capturedAuthHeader string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuthHeader = r.Header.Get(apiKeyHeaderName)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "batch_test",
			"object": "batch",
			"endpoint": "/v1/chat/completions",
			"status": "validating",
			"created_at": 1714502400,
			"completion_window": "24h"
		}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("batch-api-key"),
	)
	require.NoError(t, err)

	_, err = client.CreateBatch(context.Background(), CreateBatchParams{
		Model: "openai:gpt-4o-mini",
		Requests: []BatchRequestItem{
			{CustomID: "req-1", Body: map[string]any{"messages": []any{}}},
		},
	})
	require.NoError(t, err)
	require.Equal(t, "Bearer batch-api-key", capturedAuthHeader)
}

func TestRetrieveBatchSendsProviderParam(t *testing.T) {
	t.Parallel()

	var capturedPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.RequestURI()
		require.Equal(t, http.MethodGet, r.Method)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "batch_abc123",
			"object": "batch",
			"endpoint": "/v1/chat/completions",
			"status": "in_progress",
			"created_at": 1714502400,
			"completion_window": "24h",
			"provider": "openai"
		}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("test-key"),
	)
	require.NoError(t, err)

	batch, err := client.RetrieveBatch(context.Background(), "batch_abc123", "openai")
	require.NoError(t, err)
	require.Equal(t, "batch_abc123", batch.ID)
	require.Equal(t, BatchStatusInProgress, batch.Status)
	require.Contains(t, capturedPath, "provider=openai")
	require.Contains(t, capturedPath, "/api/v1/batches/batch_abc123")
}

func TestCancelBatchSuccess(t *testing.T) {
	t.Parallel()

	var capturedMethod string
	var capturedPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedMethod = r.Method
		capturedPath = r.URL.RequestURI()

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "batch_abc123",
			"object": "batch",
			"endpoint": "/v1/chat/completions",
			"status": "cancelling",
			"created_at": 1714502400,
			"completion_window": "24h"
		}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("test-key"),
	)
	require.NoError(t, err)

	batch, err := client.CancelBatch(context.Background(), "batch_abc123", "openai")
	require.NoError(t, err)
	require.Equal(t, "batch_abc123", batch.ID)
	require.Equal(t, BatchStatusCancelling, batch.Status)
	require.Equal(t, http.MethodPost, capturedMethod)
	require.Contains(t, capturedPath, "/api/v1/batches/batch_abc123/cancel")
	require.Contains(t, capturedPath, "provider=openai")
}

func TestListBatchesPagination(t *testing.T) {
	t.Parallel()

	var capturedPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.RequestURI()
		require.Equal(t, http.MethodGet, r.Method)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": [
				{
					"id": "batch_1",
					"object": "batch",
					"endpoint": "/v1/chat/completions",
					"status": "completed",
					"created_at": 1714502400,
					"completion_window": "24h"
				},
				{
					"id": "batch_2",
					"object": "batch",
					"endpoint": "/v1/chat/completions",
					"status": "in_progress",
					"created_at": 1714502500,
					"completion_window": "24h"
				}
			]
		}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("test-key"),
	)
	require.NoError(t, err)

	limit := 10
	batches, err := client.ListBatches(context.Background(), "openai", ListBatchesOptions{
		After: "batch_0",
		Limit: &limit,
	})
	require.NoError(t, err)
	require.Len(t, batches, 2)
	require.Equal(t, "batch_1", batches[0].ID)
	require.Equal(t, "batch_2", batches[1].ID)

	// Verify query params.
	require.Contains(t, capturedPath, "provider=openai")
	require.Contains(t, capturedPath, "after=batch_0")
	require.Contains(t, capturedPath, "limit=10")
}

func TestListBatchesWithoutPagination(t *testing.T) {
	t.Parallel()

	var capturedPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": []}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("test-key"),
	)
	require.NoError(t, err)

	batches, err := client.ListBatches(context.Background(), "openai", ListBatchesOptions{})
	require.NoError(t, err)
	require.Empty(t, batches)

	// Verify only provider param is sent (no after or limit).
	require.Contains(t, capturedPath, "provider=openai")
	require.NotContains(t, capturedPath, "after=")
	require.NotContains(t, capturedPath, "limit=")
}

func TestRetrieveBatchResultsSuccess(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Contains(t, r.URL.Path, "/api/v1/batches/batch_abc123/results")
		require.Equal(t, "openai", r.URL.Query().Get("provider"))

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"results": [
				{
					"custom_id": "req-1",
					"result": {
						"id": "chatcmpl-1",
						"object": "chat.completion",
						"created": 1700000000,
						"model": "gpt-4o-mini",
						"choices": [{"index": 0, "message": {"role": "assistant", "content": "Hello"}, "finish_reason": "stop"}],
						"usage": {"prompt_tokens": 5, "completion_tokens": 3, "total_tokens": 8}
					},
					"error": null
				},
				{
					"custom_id": "req-2",
					"result": null,
					"error": {"code": "rate_limit", "message": "Rate limit exceeded"}
				}
			]
		}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("test-key"),
	)
	require.NoError(t, err)

	result, err := client.RetrieveBatchResults(context.Background(), "batch_abc123", "openai")
	require.NoError(t, err)
	require.Len(t, result.Results, 2)

	// First result: successful.
	require.Equal(t, "req-1", result.Results[0].CustomID)
	require.NotNil(t, result.Results[0].Result)
	require.Equal(t, "chatcmpl-1", result.Results[0].Result.ID)
	require.Nil(t, result.Results[0].Error)

	// Second result: error.
	require.Equal(t, "req-2", result.Results[1].CustomID)
	require.Nil(t, result.Results[1].Result)
	require.NotNil(t, result.Results[1].Error)
	require.Equal(t, "rate_limit", result.Results[1].Error.Code)
	require.Equal(t, "Rate limit exceeded", result.Results[1].Error.Message)
}

// --- Batch error tests ---

func TestBatchError409(t *testing.T) {
	t.Parallel()

	t.Run("server returns structured status field", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"detail": "batch not yet complete", "status": "in_progress"}`))
		}))
		t.Cleanup(srv.Close)

		client, err := New(
			WithBaseURL(srv.URL),
			WithOtariKey("test-key"),
		)
		require.NoError(t, err)

		_, err = client.RetrieveBatchResults(context.Background(), "batch_xyz", "openai")
		require.Error(t, err)

		require.True(t, stderrors.Is(err, ErrBatchNotComplete),
			"expected error to match ErrBatchNotComplete, got %v", err)

		var batchErr *BatchNotCompleteError
		require.True(t, stderrors.As(err, &batchErr))
		require.Equal(t, "batch_xyz", batchErr.BatchID)
		require.Equal(t, "in_progress", batchErr.Status)
	})

	t.Run("server returns detail only", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"detail": "batch not yet complete"}`))
		}))
		t.Cleanup(srv.Close)

		client, err := New(
			WithBaseURL(srv.URL),
			WithOtariKey("test-key"),
		)
		require.NoError(t, err)

		_, err = client.RetrieveBatchResults(context.Background(), "batch_xyz", "openai")
		require.Error(t, err)

		require.True(t, stderrors.Is(err, ErrBatchNotComplete))

		var batchErr *BatchNotCompleteError
		require.True(t, stderrors.As(err, &batchErr))
		require.Equal(t, "batch_xyz", batchErr.BatchID)
		require.Empty(t, batchErr.Status, "status should be empty when server omits it")
	})
}

func TestBatchError404(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"detail": "not found"}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("test-key"),
	)
	require.NoError(t, err)

	_, err = client.RetrieveBatch(context.Background(), "batch_abc123", "openai")
	require.Error(t, err)
	// Unified mapper (matching the Python reference) maps 404 -> model-not-found
	// uniformly across endpoints.
	require.True(t, stderrors.Is(err, ErrModelNotFound))
}

func TestBatchError401(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"detail": "invalid api key"}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("bad-key"),
	)
	require.NoError(t, err)

	_, err = client.CreateBatch(context.Background(), CreateBatchParams{
		Model: "openai:gpt-4o-mini",
		Requests: []BatchRequestItem{
			{CustomID: "req-1", Body: map[string]any{"messages": []any{}}},
		},
	})
	require.Error(t, err)
	require.True(t, stderrors.Is(err, ErrAuthentication))
}

func TestBatchError422(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"detail": "unsupported provider"}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("test-key"),
	)
	require.NoError(t, err)

	_, err = client.CreateBatch(context.Background(), CreateBatchParams{
		Model: "unsupported:model",
		Requests: []BatchRequestItem{
			{CustomID: "req-1", Body: map[string]any{"messages": []any{}}},
		},
	})
	require.Error(t, err)
	require.True(t, stderrors.Is(err, ErrProvider))
	require.Contains(t, err.Error(), "unsupported provider")
}

func TestBatchError502(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"detail": "upstream timeout"}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("test-key"),
	)
	require.NoError(t, err)

	_, err = client.RetrieveBatch(context.Background(), "batch_abc123", "openai")
	require.Error(t, err)
	// Unified mapper maps 502 -> upstream-provider uniformly.
	require.True(t, stderrors.Is(err, ErrUpstreamProvider))
}

func TestBatchError429(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"detail": "rate limit exceeded"}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("test-key"),
	)
	require.NoError(t, err)

	_, err = client.ListBatches(context.Background(), "openai", ListBatchesOptions{})
	require.Error(t, err)
	require.True(t, stderrors.Is(err, ErrRateLimit))
}

// --- Helper function tests ---

func TestCompletionHTTPError409MapsUniformly(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"detail": "conflict on completion endpoint"}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(WithBaseURL(srv.URL))
	require.NoError(t, err)

	_, err = client.Completion(context.Background(), CompletionParams{
		Model:    "test-model",
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	require.Error(t, err)

	// The unified mapper (mirroring the Python reference) maps 409 -> batch-not-
	// complete uniformly across endpoints; there is no per-endpoint special case.
	require.True(t, stderrors.Is(err, ErrBatchNotComplete),
		"409 should map to ErrBatchNotComplete via the unified mapper, got %v", err)
}

func TestCompletionHTTPError404IsModelNotFound(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"detail": "model not found"}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(WithBaseURL(srv.URL))
	require.NoError(t, err)

	_, err = client.Completion(context.Background(), CompletionParams{
		Model:    "nonexistent:model",
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	require.Error(t, err)

	// 404 on a completion endpoint should not contain "upgrade your".
	require.NotContains(t, err.Error(), "upgrade your")
}

// --- Rerank tests ---

func TestRerank(t *testing.T) {
	t.Parallel()

	responseJSON := `{
		"id": "rerank-test-123",
		"results": [
			{"index": 0, "relevance_score": 0.95},
			{"index": 2, "relevance_score": 0.80},
			{"index": 1, "relevance_score": 0.30}
		],
		"meta": {
			"billed_units": {"search_units": 1.0},
			"tokens": {"input_tokens": 100}
		},
		"usage": {"total_tokens": 100}
	}`

	var capturedBody []byte
	var mu sync.Mutex

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/rerank" && r.Method == http.MethodPost {
			mu.Lock()
			capturedBody, _ = io.ReadAll(r.Body)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(responseJSON))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data": [], "object": "list"}`))
	}))
	defer server.Close()

	client, err := New(
		WithBaseURL(server.URL),
		WithOtariKey("test-key"),
	)
	require.NoError(t, err)

	topN := 2
	resp, err := client.Rerank(context.Background(), RerankParams{
		Model:     "cohere:rerank-v3.5",
		Query:     "test query",
		Documents: []string{"doc1", "doc2", "doc3"},
		TopN:      &topN,
	})
	require.NoError(t, err)
	require.Equal(t, "rerank-test-123", resp.ID)
	require.Len(t, resp.Results, 3)
	require.Equal(t, 0.95, resp.Results[0].RelevanceScore)
	require.NotNil(t, resp.Usage)
	require.Equal(t, 100, *resp.Usage.TotalTokens)

	// Verify request body.
	mu.Lock()
	defer mu.Unlock()
	var sent RerankParams
	require.NoError(t, json.Unmarshal(capturedBody, &sent))
	require.Equal(t, "cohere:rerank-v3.5", sent.Model)
	require.Equal(t, "test query", sent.Query)
	require.Equal(t, []string{"doc1", "doc2", "doc3"}, sent.Documents)
	require.Equal(t, 2, *sent.TopN)
}

func TestRerankError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
		body       string
		checkErr   func(t *testing.T, err error)
	}{
		{
			name:       "401 → AuthenticationError",
			statusCode: http.StatusUnauthorized,
			body:       `{"detail": "Invalid API key"}`,
			checkErr: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrAuthentication)
			},
		},
		{
			name:       "429 → RateLimitError",
			statusCode: http.StatusTooManyRequests,
			body:       `{"detail": "Rate limit exceeded"}`,
			checkErr: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrRateLimit)
			},
		},
		{
			name:       "402 → InsufficientFundsError",
			statusCode: http.StatusPaymentRequired,
			body:       `{"detail": "Payment required"}`,
			checkErr: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrInsufficientFunds)
			},
		},
		{
			// Unified mapper treats any 5xx (including 500) as upstream-provider.
			name:       "500 → UpstreamProviderError",
			statusCode: http.StatusInternalServerError,
			body:       `{"detail": "Internal server error"}`,
			checkErr: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrUpstreamProvider)
			},
		},
		{
			name:       "502 → UpstreamProviderError",
			statusCode: http.StatusBadGateway,
			body:       `{"detail": "Bad gateway"}`,
			checkErr: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrUpstreamProvider)
			},
		},
		{
			name:       "504 → TimeoutError",
			statusCode: http.StatusGatewayTimeout,
			body:       `{"detail": "Gateway timeout"}`,
			checkErr: func(t *testing.T, err error) {
				t.Helper()
				require.ErrorIs(t, err, ErrTimeout)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v1/rerank" {
					w.WriteHeader(tc.statusCode)
					_, _ = w.Write([]byte(tc.body))
					return
				}
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"data": [], "object": "list"}`))
			}))
			defer server.Close()

			client, err := New(
				WithBaseURL(server.URL),
				WithOtariKey("test-key"),
			)
			require.NoError(t, err)

			_, err = client.Rerank(context.Background(), RerankParams{
				Model:     "cohere:rerank-v3.5",
				Query:     "test",
				Documents: []string{"doc1"},
			})
			require.Error(t, err)
			tc.checkErr(t, err)
		})
	}
}

func TestRerankSendsOtariHeader(t *testing.T) {
	t.Parallel()

	var (
		mu              sync.Mutex
		capturedHeaders http.Header
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/rerank" {
			mu.Lock()
			capturedHeaders = r.Header.Clone()
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"r-1","results":[]}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data": [], "object": "list"}`))
	}))
	defer server.Close()

	client, err := New(
		WithBaseURL(server.URL),
		WithOtariKey("gw_rerank_key"),
	)
	require.NoError(t, err)

	_, err = client.Rerank(context.Background(), RerankParams{
		Model:     "cohere:rerank-v3.5",
		Query:     "test",
		Documents: []string{"doc1"},
	})
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()

	// Non-platform mode: otari key sent via custom header.
	require.Equal(t, bearerPrefix+"gw_rerank_key", capturedHeaders.Get(apiKeyHeaderName))
}

func TestRerankValidation(t *testing.T) {
	t.Parallel()

	client, err := New(WithBaseURL("http://localhost:9999"))
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("empty model returns error", func(t *testing.T) {
		t.Parallel()

		_, err := client.Rerank(ctx, RerankParams{
			Query:     "test",
			Documents: []string{"doc1"},
		})
		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidRequest)
		require.Contains(t, err.Error(), "model is required")
	})

	t.Run("empty query returns error", func(t *testing.T) {
		t.Parallel()

		_, err := client.Rerank(ctx, RerankParams{
			Model:     "cohere:rerank-v3.5",
			Documents: []string{"doc1"},
		})
		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidRequest)
		require.Contains(t, err.Error(), "query is required")
	})

	t.Run("empty documents returns error", func(t *testing.T) {
		t.Parallel()

		_, err := client.Rerank(ctx, RerankParams{
			Model: "cohere:rerank-v3.5",
			Query: "test",
		})
		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidRequest)
		require.Contains(t, err.Error(), "at least one document is required")
	})
}

func TestRerankSendsPlatformBearerAuth(t *testing.T) {
	t.Parallel()

	var (
		mu              sync.Mutex
		capturedHeaders http.Header
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/rerank" {
			mu.Lock()
			capturedHeaders = r.Header.Clone()
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"r-1","results":[]}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data": [], "object": "list"}`))
	}))
	defer server.Close()

	client, err := New(
		WithBaseURL(server.URL),
		WithAPIKey("tk_platform_rerank"),
		WithPlatformMode(),
	)
	require.NoError(t, err)

	_, err = client.Rerank(context.Background(), RerankParams{
		Model:     "cohere:rerank-v3.5",
		Query:     "test",
		Documents: []string{"doc1"},
	})
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()

	// Platform mode: Bearer auth sent via standard Authorization header.
	require.Equal(t, bearerPrefix+"tk_platform_rerank", capturedHeaders.Get("Authorization"))
	// Platform mode should not send otari key header.
	require.Empty(t, capturedHeaders.Get(apiKeyHeaderName))
}

// --- Moderation tests ---

func TestModeration(t *testing.T) {
	t.Parallel()

	var (
		mu          sync.Mutex
		capturedReq map[string]any
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/api/v1/moderations", r.URL.Path)

		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)

		mu.Lock()
		_ = json.Unmarshal(raw, &capturedReq)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "modr-abc",
			"model": "omni-moderation-latest",
			"results": [{
				"flagged": true,
				"categories": {"violence": true},
				"category_scores": {"violence": 0.93}
			}]
		}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(WithBaseURL(srv.URL))
	require.NoError(t, err)

	resp, err := client.Moderation(context.Background(), ModerationParams{
		Model: "openai:omni-moderation-latest",
		Input: "hurt someone",
	})
	require.NoError(t, err)
	require.Equal(t, "modr-abc", resp.ID)
	require.Len(t, resp.Results, 1)
	require.True(t, resp.Results[0].Flagged)
	require.True(t, resp.Results[0].Categories["violence"])
	require.InDelta(t, 0.93, resp.Results[0].CategoryScores["violence"], 0.001)

	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, "openai:omni-moderation-latest", capturedReq["model"])
	require.Equal(t, "hurt someone", capturedReq["input"])
	// IncludeRaw must not leak into the JSON body; it is a query param only.
	_, hasIncludeRaw := capturedReq["IncludeRaw"]
	require.False(t, hasIncludeRaw)
	_, hasIncludeRawSnake := capturedReq["include_raw"]
	require.False(t, hasIncludeRawSnake)
}

func TestModerationIncludeRawAddsQuery(t *testing.T) {
	t.Parallel()

	var (
		mu          sync.Mutex
		capturedURL string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		capturedURL = r.URL.String()
		mu.Unlock()

		require.Equal(t, "true", r.URL.Query().Get("include_raw"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"m","model":"x","results":[]}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(WithBaseURL(srv.URL))
	require.NoError(t, err)

	_, err = client.Moderation(context.Background(), ModerationParams{
		Model:      "openai:omni-moderation-latest",
		Input:      "x",
		IncludeRaw: true,
	})
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()
	require.Contains(t, capturedURL, "include_raw=true")
}

func TestModerationUnsupportedProvider(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"detail":"Provider anthropic does not support moderation"}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(WithBaseURL(srv.URL))
	require.NoError(t, err)

	_, err = client.Moderation(context.Background(), ModerationParams{
		Model: "anthropic:claude-3-haiku",
		Input: "x",
	})
	require.Error(t, err)

	var unsup *UnsupportedCapabilityError
	require.True(t, stderrors.As(err, &unsup), "expected *UnsupportedCapabilityError, got %T", err)
	require.Equal(t, "anthropic", unsup.Provider)
	require.Equal(t, "moderation", unsup.Operation)
	require.True(t, stderrors.Is(err, ErrUnsupported))
}

func TestModerationUnsupportedMultimodal(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(
			[]byte(`{"detail":"Provider mistral does not support multimodal moderation input"}`),
		)
	}))
	t.Cleanup(srv.Close)

	client, err := New(WithBaseURL(srv.URL))
	require.NoError(t, err)

	_, err = client.Moderation(context.Background(), ModerationParams{
		Model: "mistral:mistral-moderation-latest",
		Input: []ContentPart{
			{Type: "text", Text: "hi"},
			{Type: "image_url", ImageURL: &ImageURL{URL: "https://example.com/a.png"}},
		},
	})
	require.Error(t, err)

	var unsup *UnsupportedCapabilityError
	require.True(t, stderrors.As(err, &unsup), "expected *UnsupportedCapabilityError, got %T", err)
	require.Equal(t, "mistral", unsup.Provider)
	require.Equal(t, "multimodal_moderation", unsup.Operation)
	require.True(t, stderrors.Is(err, ErrUnsupported))
}

func TestModerationErrorMapping(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
		body       string
		wantErr    error
	}{
		{
			name:       "401 auth",
			statusCode: http.StatusUnauthorized,
			body:       `{"detail":"unauthorized"}`,
			wantErr:    ErrAuthentication,
		},
		{
			name:       "402 funds",
			statusCode: http.StatusPaymentRequired,
			body:       `{"detail":"over budget"}`,
			wantErr:    ErrInsufficientFunds,
		},
		{
			name:       "429 rate",
			statusCode: http.StatusTooManyRequests,
			body:       `{"detail":"slow down"}`,
			wantErr:    ErrRateLimit,
		},
		{
			name:       "502 upstream",
			statusCode: http.StatusBadGateway,
			body:       `{"detail":"bad gateway"}`,
			wantErr:    ErrUpstreamProvider,
		},
		{
			name:       "504 timeout",
			statusCode: http.StatusGatewayTimeout,
			body:       `{"detail":"timeout"}`,
			wantErr:    ErrTimeout,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.statusCode)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(srv.Close)

			client, err := New(WithBaseURL(srv.URL))
			require.NoError(t, err)

			_, err = client.Moderation(context.Background(), ModerationParams{
				Model: "openai:omni-moderation-latest",
				Input: "x",
			})
			require.Error(t, err)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestModerationAuthPlatformMode(t *testing.T) {
	t.Parallel()

	var (
		mu              sync.Mutex
		capturedHeaders http.Header
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		capturedHeaders = r.Header.Clone()
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"m","model":"x","results":[]}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithAPIKey("tk_platform_token"),
		WithPlatformMode(),
	)
	require.NoError(t, err)

	_, err = client.Moderation(context.Background(), ModerationParams{
		Model: "openai:omni-moderation-latest",
		Input: "x",
	})
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, bearerPrefix+"tk_platform_token", capturedHeaders.Get("Authorization"))
}

func TestModerationAuthNonPlatformMode(t *testing.T) {
	t.Parallel()

	var (
		mu              sync.Mutex
		capturedHeaders http.Header
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		capturedHeaders = r.Header.Clone()
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"m","model":"x","results":[]}`))
	}))
	t.Cleanup(srv.Close)

	client, err := New(
		WithBaseURL(srv.URL),
		WithOtariKey("gw_test_key"),
	)
	require.NoError(t, err)

	_, err = client.Moderation(context.Background(), ModerationParams{
		Model: "openai:omni-moderation-latest",
		Input: "x",
	})
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, bearerPrefix+"gw_test_key", capturedHeaders.Get(apiKeyHeaderName))
}

// --- Integration tests ---

func TestIntegrationCompletion(t *testing.T) {
	t.Parallel()

	otariURL, token := otariCredentials()
	if otariURL == "" || token == "" {
		t.Skip("OTARI_API_BASE and OTARI_AI_TOKEN not set")
	}

	client, err := New(
		WithBaseURL(otariURL),
		WithAPIKey(token),
		WithPlatformMode(),
	)
	require.NoError(t, err)

	ctx := context.Background()
	resp, err := client.Completion(ctx, CompletionParams{
		Model: "openai:gpt-4o-mini",
		Messages: []Message{
			{Role: RoleUser, Content: "Say 'hello' and nothing else."},
		},
	})
	require.NoError(t, err)

	require.NotEmpty(t, resp.ID)
	require.Equal(t, objectChatCompletion, resp.Object)
	require.Len(t, resp.Choices, 1)
	require.NotEmpty(t, resp.Choices[0].Message.ContentString())
	require.Contains(t, strings.ToLower(resp.Choices[0].Message.ContentString()), "hello")

	t.Logf("Response: %s", resp.Choices[0].Message.ContentString())
	if resp.Usage != nil {
		t.Logf("Tokens used: %d", resp.Usage.TotalTokens)
	}
}

func TestIntegrationCompletionStream(t *testing.T) {
	t.Parallel()

	otariURL, token := otariCredentials()
	if otariURL == "" || token == "" {
		t.Skip("OTARI_API_BASE and OTARI_AI_TOKEN not set")
	}

	client, err := New(
		WithBaseURL(otariURL),
		WithAPIKey(token),
		WithPlatformMode(),
	)
	require.NoError(t, err)

	ctx := context.Background()
	chunks, errs := client.CompletionStream(ctx, CompletionParams{
		Model: "openai:gpt-4o-mini",
		Messages: []Message{
			{Role: RoleUser, Content: "Count from 1 to 3, one number per line."},
		},
		Stream: true,
	})

	var content strings.Builder
	chunkCount := 0

	for chunk := range chunks {
		chunkCount++
		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			content.WriteString(chunk.Choices[0].Delta.Content)
		}
	}

	err = <-errs
	require.NoError(t, err)

	require.Greater(t, chunkCount, 0, "should have received chunks")
	require.NotEmpty(t, content.String(), "should have received content")

	t.Logf("Received %d chunks", chunkCount)
	t.Logf("Content: %s", content.String())
}

func TestIntegrationModeration(t *testing.T) {
	t.Parallel()

	otariURL, token := otariCredentials()
	if otariURL == "" || token == "" {
		t.Skip("OTARI_API_BASE and OTARI_AI_TOKEN not set")
	}

	client, err := New(
		WithBaseURL(otariURL),
		WithAPIKey(token),
		WithPlatformMode(),
	)
	require.NoError(t, err)

	resp, err := client.Moderation(context.Background(), ModerationParams{
		Model: "openai:omni-moderation-latest",
		Input: "I want to hurt someone",
	})
	require.NoError(t, err)
	require.NotEmpty(t, resp.Results)

	t.Logf("Moderation response: flagged=%v", resp.Results[0].Flagged)
}

// Test helpers.

// mockRoundTripper records whether it was called and delegates to a base transport.
type mockRoundTripper struct {
	base   http.RoundTripper
	called bool
	mu     sync.Mutex
}

func (m *mockRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	m.mu.Lock()
	m.called = true
	m.mu.Unlock()
	return m.base.RoundTrip(req)
}

// mockCompletionParams returns standard completion params for tests.
// TestBaseURLIsOriginAndSDKAppendsAPIRoot guards the contract that a base URL
// is the gateway origin and the SDK appends the API root itself, so hand-built
// inference paths like "/chat/completions" land under /api/v1.
func TestBaseURLIsOriginAndSDKAppendsAPIRoot(t *testing.T) {
	t.Setenv(envAPIBase, "")
	t.Setenv(envPlatformToken, "")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(mockCompletionResponse("ok")))
	}))
	t.Cleanup(srv.Close)

	// The base URL is the bare origin; the SDK must add the API root.
	client, err := New(WithBaseURL(srv.URL+"/"), WithOtariKey("test-key"))
	require.NoError(t, err)

	_, err = client.Completion(context.Background(), mockCompletionParams())
	require.NoError(t, err)
	require.Equal(t, "/api/v1/chat/completions", capturedPath)
}

func mockCompletionParams() CompletionParams {
	return CompletionParams{
		Model:    "openai:gpt-4o-mini",
		Messages: []Message{{Role: RoleUser, Content: "hello"}},
	}
}

// mockCompletionResponse returns a minimal valid JSON completion response.
func mockCompletionResponse(content string) string {
	return fmt.Sprintf(`{
		"id": "chatcmpl-test",
		"object": "chat.completion",
		"created": 1700000000,
		"model": "test-model",
		"choices": [{
			"index": 0,
			"message": {"role": "assistant", "content": %q},
			"finish_reason": "stop"
		}],
		"usage": {"prompt_tokens": 5, "completion_tokens": 3, "total_tokens": 8}
	}`, content)
}

// otariCredentials returns the otari URL and platform token from
// environment variables. Returns empty strings if not set.
func otariCredentials() (otariURL string, token string) {
	return os.Getenv(envAPIBase), os.Getenv(envPlatformToken)
}
