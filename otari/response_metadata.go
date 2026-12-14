package otari

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// Otari response headers read into ResponseMetadata. Lookup is
// case-insensitive through http.Header.Get.
const (
	headerRequestID      = "Otari-Request-ID"
	headerProvider       = "Otari-Provider"
	headerModel          = "Otari-Model"
	headerAttemptCount   = "Otari-Attempt-Count"
	headerFallback       = "Otari-Fallback"
	headerDeploymentPaid = "Otari-Deployment-Paid"
	headerDurationMs     = "Otari-Response-Duration-Ms"
)

// ResponseMetadata contains Otari metadata from one inference HTTP response.
//
// Every field describes only the call that returned it; the client keeps no
// "last response" state. A field is absent (empty string or nil pointer) when
// the gateway did not send it or sent a value the SDK could not parse. Absent
// is not the same as zero. The served-by fields (Provider through DurationMs)
// are sent on successful Chat, Messages, and Responses calls only, so after an
// HTTP error only RequestID can be set.
type ResponseMetadata struct {
	// RequestID is the Otari-Request-ID response header. It is empty when the
	// header is absent, is not printable non-whitespace ASCII of at most 128
	// characters, or the request did not receive an HTTP response.
	RequestID string

	// Provider is the Otari-Provider header: the configured provider instance
	// name (for example "openai" or "azure-eu"), which is not necessarily the
	// provider type. Empty when absent.
	Provider string

	// Model is the Otari-Model header: the model sent to the provider, without
	// the instance prefix. Empty when absent; the gateway omits it for model
	// names that are not printable ASCII. The SDK never infers it from the body.
	Model string

	// AttemptCount is the Otari-Attempt-Count header: how many candidates the
	// gateway sent the request to. Nil when absent or not a non-negative integer.
	AttemptCount *int

	// Fallback is the Otari-Fallback header. Nil when absent or not exactly
	// "true" or "false".
	Fallback *bool

	// DeploymentPaid is the Otari-Deployment-Paid header. Nil when absent or not
	// exactly "true" or "false".
	DeploymentPaid *bool

	// DurationMs is the Otari-Response-Duration-Ms header in milliseconds. For a
	// stream it is the time until the stream opened. Nil when absent or not a
	// non-negative integer.
	DurationMs *int

	// Cost is the inline cost the gateway reported in the response body's usage
	// object. Nil means not reported inline, which is not the same as unpriced:
	// the gateway omits it for unpriced models, estimates, missing provider
	// usage, and older gateways alike. Use GET /api/v1/usage/requests/{id} with
	// RequestID to look up the settled cost later.
	//
	// Cost is set by the buffered CompletionWithMetadata, MessageWithMetadata,
	// and ResponseWithMetadata only. The metadata value a *StreamWithMetadata
	// method publishes is sent when the stream opens, before any cost exists,
	// so its Cost is always nil. Read a stream's cost from its terminal event
	// instead: ChatCompletionChunk.Cost for chat, EventCost for Messages and
	// Responses.
	Cost *Cost

	// IdempotentReplayed reports whether the gateway answered from its
	// idempotency store instead of running the request (the
	// Otari-Idempotent-Replayed header equals "true", case-insensitively). A
	// replay repeats the original response, including its RequestID and inline
	// Cost, without calling the provider or billing again. False when the
	// header is absent: the request ran, or the gateway ignored the key (for
	// example because its idempotency store is disabled). Only a buffered
	// call made with ContextWithIdempotencyKey can be replayed.
	IdempotentReplayed bool
}

// Cost is an inline cost reported by the gateway. Amounts are kept as the
// exact decimal strings the gateway sent (six decimal places, for example
// "0.012400"); the SDK does no float conversion. "0.000000" is a reported zero
// cost, not an absent one.
type Cost struct {
	// CostUSD is usage.cost_usd, the total cost in US dollars.
	CostUSD string
	// PricingSource is usage.pricing_source, for example "organization",
	// "deployment", "defaults", or "reported". Treat it as an open set.
	PricingSource string
	// ToolCostUSD is usage.tool_cost_usd. Nil when the gateway did not report it.
	ToolCostUSD *string
}

func responseMetadata(headers http.Header) ResponseMetadata {
	return ResponseMetadata{
		RequestID:      validHeaderID(headers.Get(headerRequestID)),
		Provider:       headers.Get(headerProvider),
		Model:          headers.Get(headerModel),
		AttemptCount:   headerInt(headers, headerAttemptCount),
		Fallback:       headerBool(headers, headerFallback),
		DeploymentPaid: headerBool(headers, headerDeploymentPaid),
		DurationMs:     headerInt(headers, headerDurationMs),

		IdempotentReplayed: strings.EqualFold(strings.TrimSpace(headers.Get(headerIdempotentReplayed)), "true"),
	}
}

var unsignedIntPattern = regexp.MustCompile(`^[0-9]+$`)

// headerInt parses a non-negative integer header. A missing or malformed value
// is nil and never fails the call.
func headerInt(headers http.Header, name string) *int {
	raw := headers.Get(name)
	if !unsignedIntPattern.MatchString(raw) {
		return nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return nil
	}
	return &n
}

// headerBool accepts exactly "true" or "false"; anything else is nil.
func headerBool(headers http.Header, name string) *bool {
	var v bool
	switch headers.Get(name) {
	case "true":
		v = true
	case "false":
		v = false
	default:
		return nil
	}
	return &v
}

var costUSDPattern = regexp.MustCompile(`^\d+\.\d{6}$`)

// bodyInlineCost reads the top-level usage object of a buffered response body.
// The typed decode targets drop the cost fields, so they are read here from
// the raw JSON instead.
func bodyInlineCost(body []byte) *Cost {
	var envelope struct {
		Usage json.RawMessage `json:"usage"`
	}
	if json.Unmarshal(body, &envelope) != nil {
		return nil
	}
	return inlineCost(envelope.Usage)
}

// inlineCost returns the cost in a usage object, or nil when it is not
// reported: usage is missing or not an object, cost_usd or pricing_source is
// not a string, or cost_usd is not a six-decimal amount.
func inlineCost(usage json.RawMessage) *Cost {
	var fields struct {
		CostUSD       json.RawMessage `json:"cost_usd"`
		PricingSource json.RawMessage `json:"pricing_source"`
		ToolCostUSD   json.RawMessage `json:"tool_cost_usd"`
	}
	if len(usage) == 0 || json.Unmarshal(usage, &fields) != nil {
		return nil
	}
	costUSD, ok := jsonString(fields.CostUSD)
	if !ok || !costUSDPattern.MatchString(costUSD) {
		return nil
	}
	pricingSource, ok := jsonString(fields.PricingSource)
	if !ok {
		return nil
	}
	cost := &Cost{CostUSD: costUSD, PricingSource: pricingSource}
	if toolCost, ok := jsonString(fields.ToolCostUSD); ok {
		cost.ToolCostUSD = &toolCost
	}
	return cost
}

// jsonString decodes raw only when it is a JSON string (not null or another
// type).
func jsonString(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 || raw[0] != '"' {
		return "", false
	}
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return "", false
	}
	return s, true
}

// chunkInlineCost reads the inline cost of a chat completion chunk payload.
// Only the terminal usage chunk carries cost: one with usage and either no
// choices or a finish_reason. Any other chunk is nil.
func chunkInlineCost(payload []byte) *Cost {
	var chunk struct {
		Choices []json.RawMessage `json:"choices"`
		Usage   json.RawMessage   `json:"usage"`
	}
	if json.Unmarshal(payload, &chunk) != nil {
		return nil
	}
	if len(chunk.Choices) > 0 && !hasFinishReason(payload) {
		return nil
	}
	return inlineCost(chunk.Usage)
}

// EventCost returns the inline cost carried by a terminal stream event from
// MessageStream or ResponseStream, or nil when the event reports none.
//
// The gateway reports a stream's cost on its terminal usage event only: the
// "usage" of a Messages "message_delta" event, and the "response.usage" of a
// Responses "response.completed" event. Every other event, including one
// that has a usage object, returns nil. As with ResponseMetadata.Cost, nil
// means not reported inline, which is not the same as unpriced, and
// "0.000000" is a reported zero cost. A stream that ends before its terminal
// event (for example because the caller cancelled it) has no inline cost;
// look the request up by its request ID instead.
func EventCost(event map[string]any) *Cost {
	var usage any
	switch event["type"] {
	case "message_delta":
		usage = event["usage"]
	case "response.completed":
		response, ok := event["response"].(map[string]any)
		if !ok {
			return nil
		}
		usage = response["usage"]
	default:
		return nil
	}
	if _, ok := usage.(map[string]any); !ok {
		return nil
	}
	raw, err := json.Marshal(usage)
	if err != nil {
		return nil
	}
	return inlineCost(raw)
}
