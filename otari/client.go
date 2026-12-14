package otari

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/mozilla-ai/otari-sdk-go/otari/client"
)

// Provider configuration constants.
const (
	// apiKeyHeaderName is the HTTP header that carries the otari API key in
	// non-platform mode.
	apiKeyHeaderName = "Otari-Key"

	// authorizationHeader is the standard HTTP Authorization header.
	authorizationHeader = "Authorization"

	// bearerPrefix is the Authorization scheme prefix applied to the otari
	// key before it is placed in the header (e.g. "Bearer <key>").
	bearerPrefix = "Bearer "

	// contentTypeHeader is the standard HTTP Content-Type header.
	contentTypeHeader = "Content-Type"

	// contentTypeJSON is the Content-Type value for JSON request bodies.
	contentTypeJSON = "application/json"

	// envAPIBase is the environment variable read for the base URL
	// when WithBaseURL is not passed to New.
	envAPIBase = "OTARI_API_BASE"

	// envAPIKey is the environment variable read for the API key used
	// in non-platform mode when WithOtariKey is not passed to New.
	envAPIKey = "OTARI_API_KEY"

	// envPlatformToken is the environment variable read for the platform
	// token used as Bearer auth in platform mode.
	envPlatformToken = "OTARI_AI_TOKEN"

	// defaultPlatformBaseURL is the hosted gateway base URL used when the
	// client is in platform mode and no base URL is otherwise provided.
	defaultPlatformBaseURL = "https://api.otari.ai"

	// apiRoot is the path prefix under which the gateway mounts every route.
	// A base URL is the gateway origin; the SDK appends this root itself.
	apiRoot = "/api/v1"

	// extraKeyOtariKey is the config extra key used to coordinate
	// WithOtariKey (writer) with the resolver logic in New (reader).
	extraKeyOtariKey = "otari_key"

	// extraKeyPlatformMode is the config extra key used to coordinate
	// WithPlatformMode (writer) with the resolver logic in New (reader).
	extraKeyPlatformMode = "platform_mode"

	// providerName is the value returned by Client.Name and embedded in
	// errors produced by this package.
	providerName = "otari"
)

// Client implements the otari SDK client. It connects to an otari gateway
// server, which proxies requests to underlying LLM providers.
//
// The client is a thin, ergonomic shell over the OpenAPI-generated
// core in the otari/client package. Non-streaming inference is issued through
// that generated core's configured transport; streaming is the hand-written SSE
// shim; generated/HTTP errors are mapped to the typed errors in this package.
//
// The client supports two authentication modes:
//   - Platform mode: uses a platform token as standard Bearer auth
//   - Non-platform mode: sends an otari API key via a custom Otari-Key header
type Client struct {
	// api is the generated client configured to point at the gateway's API
	// root (origin + apiRoot), carrying the per-mode auth header as a default
	// header.
	api *client.APIClient

	// apiBase is the gateway origin (without apiRoot).
	apiBase string

	// baseURL is the gateway root URL, kept for ControlPlane wiring.
	baseURL string

	// httpClient is the redirect-refusing client, kept for ControlPlane wiring.
	httpClient *http.Client

	// adminAuth is the resolved Authorization bearer value for batch calls
	// in platform mode (empty in non-platform mode, where Otari-Key is used).
	platformToken string

	// platformMode indicates whether the client is operating in platform
	// mode (using platform token for Bearer auth) or non-platform mode
	// (using otari key in custom header).
	platformMode bool
}

// New creates a new otari client.
//
// In platform mode the base URL defaults to the hosted gateway at
// https://api.otari.ai, so it can be omitted. It can still be overridden via
// WithBaseURL() or the OTARI_API_BASE environment variable. In non-platform
// mode a base URL is required.
//
// Authentication mode is determined as follows:
//   - If WithPlatformMode() is passed, platform mode is used. The token is
//     resolved from WithAPIKey(), then the OTARI_AI_TOKEN environment
//     variable.
//   - If the OTARI_AI_TOKEN environment variable is set and no explicit API
//     key or otari key is provided, platform mode is auto-detected.
//   - Otherwise, non-platform mode is used with the key from WithOtariKey()
//     or OTARI_API_KEY, sent via the Otari-Key header.
func New(opts ...Option) (*Client, error) {
	cfg, err := newConfig(opts...)
	if err != nil {
		return nil, fmt.Errorf("invalid options: %w", err)
	}

	// Resolve otari key from extras or OTARI_API_KEY env var.
	var otariKey string
	if v, ok := cfg.extraValue(extraKeyOtariKey); ok {
		if key, ok := v.(string); ok && key != "" {
			otariKey = key
		}
	}
	if otariKey == "" {
		otariKey = resolveEnv(envAPIKey)
	}

	// Determine authentication mode.
	platformMode := false
	var platformToken string

	// Explicit opt-in via WithPlatformMode().
	if v, ok := cfg.extraValue(extraKeyPlatformMode); ok {
		if enabled, ok := v.(bool); ok && enabled {
			platformMode = true
			platformToken = cfg.apiKey
			if platformToken == "" {
				platformToken = resolvePlatformToken()
			}
		}
	}

	// Auto-detect: a platform token is set in the environment and no explicit
	// API key or otari key configured. An otari key signals non-platform intent.
	if !platformMode {
		envToken := resolvePlatformToken()
		if envToken != "" && cfg.apiKey == "" && otariKey == "" {
			platformMode = true
			platformToken = envToken
		}
	}

	if platformMode && platformToken == "" {
		return nil, fmt.Errorf(
			"platform mode requires a token (pass WithAPIKey option or set %s env var)",
			envPlatformToken,
		)
	}

	// Resolve apiBase. In platform mode, fall back to the hosted gateway URL
	// when no base URL is provided; the non-platform path keeps requiring one.
	defaultBaseURL := ""
	if platformMode {
		defaultBaseURL = defaultPlatformBaseURL
	}
	apiBase, err := cfg.resolveBaseURL(envAPIBase, defaultBaseURL)
	if err != nil {
		return nil, err
	}
	if apiBase == "" {
		return nil, fmt.Errorf(
			"otari base URL is required (set via WithBaseURL option or %s env var)",
			envAPIBase,
		)
	}
	apiBase = strings.TrimRight(apiBase, "/")

	// Assemble the per-mode default auth header fed into the generated client
	// configuration. Platform mode uses standard Bearer Authorization;
	// non-platform mode uses the custom Otari-Key header.
	httpClient := cfg.httpClientValue()
	headers := map[string]string{}
	if platformMode {
		headers[authorizationHeader] = bearerPrefix + platformToken
	} else if otariKey != "" {
		headers[apiKeyHeaderName] = bearerPrefix + otariKey
	}

	// The hand-built inference and batch paths are relative to the API root,
	// so this client's base server URL is the gateway origin + apiRoot.
	api := newAPIClient(apiBase+apiRoot, headers, httpClient)

	return &Client{
		api:           api,
		apiBase:       apiBase,
		baseURL:       apiBase,
		httpClient:    httpClient,
		platformMode:  platformMode,
		platformToken: platformToken,
	}, nil
}

// Name returns the provider name.
func (c *Client) Name() string {
	return providerName
}

// Capabilities returns the full set of capabilities for the otari client.
// Since the gateway proxies to any backend provider, all features are
// optimistically marked as supported. Actual support depends on the
// underlying provider behind the gateway; consumers should handle
// unsupported-operation errors at call time.
func (c *Client) Capabilities() Capabilities {
	return Capabilities{
		Completion:          true,
		CompletionImage:     true,
		CompletionPDF:       true,
		CompletionReasoning: true,
		CompletionStreaming: true,
		CompletionTools:     true,
		Embedding:           true,
		ListModels:          true,
		Moderation:          true,
		Rerank:              true,
	}
}

// Completion performs a non-streaming chat completion request via
// POST /api/v1/chat/completions. Gateway errors are mapped to typed errors.
//
// A context from ContextWithIdempotencyKey sends its key as the
// Idempotency-Key header; see that function for the retry contract.
func (c *Client) Completion(
	ctx context.Context,
	params CompletionParams,
) (*ChatCompletion, error) {
	result, _, err := c.CompletionWithMetadata(ctx, params)
	return result, err
}

// CompletionWithMetadata returns the chat completion and gateway response metadata.
//
// A context from ContextWithIdempotencyKey sends its key as the
// Idempotency-Key header; see that function for the retry contract.
func (c *Client) CompletionWithMetadata(
	ctx context.Context,
	params CompletionParams,
) (*ChatCompletion, ResponseMetadata, error) {
	key, err := idempotencyKeyForRequest(ctx)
	if err != nil {
		return nil, ResponseMetadata{}, err
	}
	if err := validateCompletionParams(params); err != nil {
		return nil, ResponseMetadata{}, err
	}

	body := completionBody(params, false)
	var out ChatCompletion
	metadata, err := c.doJSONWithMetadata(ctx, "POST", "/chat/completions", body, &out, "", true, key)
	if err != nil {
		return nil, metadata, err
	}
	if out.Object == "" {
		out.Object = objectChatCompletion
	}
	return &out, metadata, nil
}

// CompletionStream performs a streaming chat completion request. It returns a
// channel of typed ChatCompletionChunk values and a buffered error channel.
// The SSE shim parses the gateway's text/event-stream and stops at [DONE].
//
// Streams are never replayed: a context from ContextWithIdempotencyKey makes
// the call fail with ErrInvalidRequest before anything is sent.
func (c *Client) CompletionStream(
	ctx context.Context,
	params CompletionParams,
) (<-chan ChatCompletionChunk, <-chan error) {
	chunks, errs, _ := c.completionStream(ctx, params, false)
	return chunks, errs
}

// CompletionStreamWithMetadata also returns a buffered channel that receives
// response metadata before the first chunk. It closes after one value, or
// without a value if no HTTP response was received.
func (c *Client) CompletionStreamWithMetadata(
	ctx context.Context,
	params CompletionParams,
) (<-chan ChatCompletionChunk, <-chan error, <-chan ResponseMetadata) {
	return c.completionStream(ctx, params, true)
}

func (c *Client) completionStream(
	ctx context.Context,
	params CompletionParams,
	withMetadata bool,
) (<-chan ChatCompletionChunk, <-chan error, <-chan ResponseMetadata) {
	return startSSE(ctx, c, streamChat, "/chat/completions", func() (any, error) {
		if err := validateCompletionParams(params); err != nil {
			return nil, err
		}
		return completionBody(params, true), nil
	}, func(payload []byte) (ChatCompletionChunk, error) {
		var chunk ChatCompletionChunk
		if err := jsonUnmarshal(payload, &chunk); err != nil {
			return chunk, err
		}
		if chunk.Object == "" {
			chunk.Object = objectChatCompletionChunk
		}
		chunk.Cost = chunkInlineCost(payload)
		return chunk, nil
	}, withMetadata)
}

// ConvertError is retained for API compatibility. It returns the error as-is
// (errors returned by this SDK are already typed via the unified mapper).
func (c *Client) ConvertError(err error) error {
	return err
}

// Embedding generates embeddings for the given input via POST /api/v1/embeddings.
func (c *Client) Embedding(
	ctx context.Context,
	params EmbeddingParams,
) (*EmbeddingResponse, error) {
	var out EmbeddingResponse
	if err := c.doJSON(ctx, "POST", "/embeddings", params, &out, ""); err != nil {
		return nil, err
	}
	if out.Object == "" {
		out.Object = objectList
	}
	return &out, nil
}

// ListModels returns the list of available models from GET /api/v1/models.
func (c *Client) ListModels(ctx context.Context) (*ModelsResponse, error) {
	var out ModelsResponse
	if err := c.doJSON(ctx, "GET", "/models", nil, &out, ""); err != nil {
		return nil, err
	}
	if out.Object == "" {
		out.Object = objectList
	}
	return &out, nil
}

// Message creates an Anthropic-shaped message via POST /api/v1/messages.
//
// This endpoint has no OpenAI-SDK seam and was previously missing from the SDK.
// Its response is opaque (response_model=None on the gateway), so the decoded
// JSON is returned as a map. max_tokens is required by the gateway.
//
// A context from ContextWithIdempotencyKey sends its key as the
// Idempotency-Key header; see that function for the retry contract.
func (c *Client) Message(
	ctx context.Context,
	params MessageParams,
) (map[string]any, error) {
	result, _, err := c.MessageWithMetadata(ctx, params)
	return result, err
}

// MessageWithMetadata returns the message and gateway response metadata.
//
// A context from ContextWithIdempotencyKey sends its key as the
// Idempotency-Key header; see that function for the retry contract.
func (c *Client) MessageWithMetadata(
	ctx context.Context,
	params MessageParams,
) (map[string]any, ResponseMetadata, error) {
	key, err := idempotencyKeyForRequest(ctx)
	if err != nil {
		return nil, ResponseMetadata{}, err
	}
	if err := validateMessageParams(params); err != nil {
		return nil, ResponseMetadata{}, err
	}
	var out map[string]any
	metadata, err := c.doJSONWithMetadata(ctx, "POST", "/messages", messageBody(params, false), &out, "", true, key)
	if err != nil {
		return nil, metadata, err
	}
	return out, metadata, nil
}

func validateMessageParams(params MessageParams) error {
	if params.Model == "" {
		return newInvalidRequestError(providerName, fmt.Errorf("model is required"))
	}
	if params.MaxTokens <= 0 {
		return newInvalidRequestError(providerName, fmt.Errorf("max_tokens is required"))
	}
	return nil
}

// MessageStream streams an Anthropic-shaped message via POST /api/v1/messages.
// The /messages event stream has no single typed chunk model, so each event is
// delivered as the raw decoded JSON map.
//
// Streams are never replayed: a context from ContextWithIdempotencyKey makes
// the call fail with ErrInvalidRequest before anything is sent.
func (c *Client) MessageStream(
	ctx context.Context,
	params MessageParams,
) (<-chan map[string]any, <-chan error) {
	events, errs, _ := c.messageStream(ctx, params, false)
	return events, errs
}

// MessageStreamWithMetadata also returns response metadata with the same
// channel semantics as CompletionStreamWithMetadata.
func (c *Client) MessageStreamWithMetadata(
	ctx context.Context,
	params MessageParams,
) (<-chan map[string]any, <-chan error, <-chan ResponseMetadata) {
	return c.messageStream(ctx, params, true)
}

func (c *Client) messageStream(
	ctx context.Context,
	params MessageParams,
	withMetadata bool,
) (<-chan map[string]any, <-chan error, <-chan ResponseMetadata) {
	body := messageBody(params, true)
	return startSSE(ctx, c, streamMessages, "/messages", func() (any, error) {
		if err := validateMessageParams(params); err != nil {
			return nil, err
		}
		return body, nil
	}, decodeRawEvent, withMetadata)
}

// CountTokens counts the input tokens an Anthropic-shaped /messages request
// would consume, via POST /api/v1/messages/count_tokens.
//
// Unlike Message, this does not generate a response, so max_tokens is not part
// of the request and is stripped from the body. The response is a clean typed
// CountTokensResponse.
func (c *Client) CountTokens(
	ctx context.Context,
	params MessageParams,
) (*CountTokensResponse, error) {
	if params.Model == "" {
		return nil, newInvalidRequestError(providerName, fmt.Errorf("model is required"))
	}
	body := messageBody(params, false)
	delete(body, "max_tokens")
	var out CountTokensResponse
	if err := c.doJSON(ctx, "POST", "/messages/count_tokens", body, &out, ""); err != nil {
		return nil, err
	}
	return &out, nil
}

// Response creates a response via the OpenAI-style Responses API
// (POST /api/v1/responses). Its response is opaque on the gateway, so the decoded
// JSON is returned as a map.
//
// A context from ContextWithIdempotencyKey sends its key as the
// Idempotency-Key header; see that function for the retry contract.
func (c *Client) Response(
	ctx context.Context,
	params ResponseParams,
) (map[string]any, error) {
	result, _, err := c.ResponseWithMetadata(ctx, params)
	return result, err
}

// ResponseWithMetadata returns the responses payload and gateway response metadata.
//
// A context from ContextWithIdempotencyKey sends its key as the
// Idempotency-Key header; see that function for the retry contract.
func (c *Client) ResponseWithMetadata(
	ctx context.Context,
	params ResponseParams,
) (map[string]any, ResponseMetadata, error) {
	key, err := idempotencyKeyForRequest(ctx)
	if err != nil {
		return nil, ResponseMetadata{}, err
	}
	if params.Model == "" {
		return nil, ResponseMetadata{}, newInvalidRequestError(providerName, fmt.Errorf("model is required"))
	}
	var out map[string]any
	metadata, err := c.doJSONWithMetadata(ctx, "POST", "/responses", responseBody(params, false), &out, "", true, key)
	if err != nil {
		return nil, metadata, err
	}
	return out, metadata, nil
}

// ResponseStream streams a response via POST /api/v1/responses, delivering each
// event as the raw decoded JSON map.
//
// Streams are never replayed: a context from ContextWithIdempotencyKey makes
// the call fail with ErrInvalidRequest before anything is sent.
func (c *Client) ResponseStream(
	ctx context.Context,
	params ResponseParams,
) (<-chan map[string]any, <-chan error) {
	events, errs, _ := c.responseStream(ctx, params, false)
	return events, errs
}

// ResponseStreamWithMetadata also returns response metadata with the same
// channel semantics as CompletionStreamWithMetadata.
func (c *Client) ResponseStreamWithMetadata(
	ctx context.Context,
	params ResponseParams,
) (<-chan map[string]any, <-chan error, <-chan ResponseMetadata) {
	return c.responseStream(ctx, params, true)
}

func (c *Client) responseStream(
	ctx context.Context,
	params ResponseParams,
	withMetadata bool,
) (<-chan map[string]any, <-chan error, <-chan ResponseMetadata) {
	body := responseBody(params, true)
	return startSSE(ctx, c, streamResponses, "/responses", func() (any, error) {
		if params.Model == "" {
			return nil, newInvalidRequestError(providerName, fmt.Errorf("model is required"))
		}
		return body, nil
	}, decodeRawEvent, withMetadata)
}

func decodeRawEvent(payload []byte) (map[string]any, error) {
	var event map[string]any
	err := jsonUnmarshal(payload, &event)
	return event, err
}
