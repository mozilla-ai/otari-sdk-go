<p align="center">
  <img src="assets/otari-logo.svg" width="320" alt="otari logo"/>
</p>

<div align="center">

# Otari Go Client SDK

![Go 1.25+](https://img.shields.io/badge/go-1.25%2B-blue.svg)
<a href="https://discord.gg/4gf3zXrQUc">
    <img src="https://img.shields.io/static/v1?label=Chat%20on&message=Discord&color=blue&logo=Discord&style=flat-square" alt="Discord">
</a>

**Go client for [otari](https://github.com/mozilla-ai/otari), the open-source core that powers [otari.ai](https://otari.ai).**
Communicate with any LLM provider through otari using a single, typed interface.

[Python SDK](https://github.com/mozilla-ai/otari-sdk-python) | [TypeScript SDK](https://github.com/mozilla-ai/otari-sdk-ts) | [Documentation](https://mozilla-ai.github.io/otari/) | [Platform (Beta)](https://otari.ai/)

</div>

> New to otari? The [otari repo](https://github.com/mozilla-ai/otari) explains what it is and why you’d use it.

## Quickstart

```bash
go get github.com/mozilla-ai/otari-sdk-go/otari
```

Generate an API token at [otari.ai/organization-settings/api-tokens](https://otari.ai/organization-settings/api-tokens), then add a provider key (e.g. OpenAI) at [otari.ai/organization-settings/provider-keys](https://otari.ai/organization-settings/provider-keys) so the gateway can route requests to that provider. Then use the client:

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/mozilla-ai/otari-sdk-go/otari"
)

func main() {
    client, err := otari.New(
        otari.WithAPIKey("tk_your_api_token"),
        otari.WithPlatformMode(),
    )
    if err != nil {
        log.Fatal(err)
    }

    resp, err := client.Completion(context.Background(), otari.CompletionParams{
        Model:    "openai:gpt-4o-mini",
        Messages: []otari.Message{{Role: otari.RoleUser, Content: "Hello!"}},
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(resp.Choices[0].Message.ContentString())
}
```

That's it: the client defaults to the hosted gateway at `https://api.otari.ai`, so you don't need to set a base URL. Change the model string to switch between LLM providers through the gateway.

## Installation

### Requirements

- Go 1.25 or newer
- An [otari.ai](https://otari.ai/) account, or a running self-hosted [otari](https://mozilla-ai.github.io/otari/gateway/overview/) instance

### Install

```bash
go get github.com/mozilla-ai/otari-sdk-go/otari
```

### Setting up credentials

For the hosted platform, set the platform-token environment variable:

```bash
export OTARI_AI_TOKEN="tk_your_api_token"
```

For a self-hosted gateway, set the base URL and gateway API key:

```bash
export OTARI_API_BASE="http://localhost:8000"
export OTARI_API_KEY="your-key-here"
```

Alternatively, pass credentials directly when creating the client (see [Authentication](#authentication)).

## Authentication

The client supports two authentication modes, matching the Python and TypeScript SDKs.

**Platform mode (recommended)** uses a platform token as standard `Authorization: Bearer` auth. On the hosted platform, generate an API token at [otari.ai/organization-settings/api-tokens](https://otari.ai/organization-settings/api-tokens) and add a provider key (e.g. OpenAI) at [otari.ai/organization-settings/provider-keys](https://otari.ai/organization-settings/provider-keys) so the gateway can route requests to that provider. The base URL defaults to the hosted gateway at `https://api.otari.ai`, so it can be omitted:

```go
client, err := otari.New(
    otari.WithAPIKey("tk_your_api_token"),
    otari.WithPlatformMode(),
)
```

The token can also be supplied via the `OTARI_AI_TOKEN` environment variable, in which case `otari.New(otari.WithPlatformMode())` picks it up automatically.

**Self-hosted mode** sends the API key via the custom `Otari-Key: Bearer …` header and requires a base URL. Run the gateway yourself following the setup in the [otari repo](https://github.com/mozilla-ai/otari), make sure it has provider keys configured, then point the SDK at it:

```go
client, err := otari.New(
    otari.WithBaseURL("http://localhost:8000"), // or wherever you host the gateway
    otari.WithOtariKey("your-gateway-api-key"),
)
```

The base URL is the gateway origin. The SDK appends the `/api/v1` API root itself, so do not include it in the base URL. The base URL and key can also come from the `OTARI_API_BASE` and `OTARI_API_KEY` environment variables. When no explicit credentials are provided, `otari.New()` resolves the mode from the environment: a platform token (`OTARI_AI_TOKEN`) selects platform mode against the hosted gateway, otherwise `OTARI_API_BASE` + `OTARI_API_KEY` select self-hosted mode.

## Usage

### Chat completions

```go
resp, err := client.Completion(ctx, otari.CompletionParams{
    Model:    "openai:gpt-4o-mini",
    Messages: []otari.Message{{Role: otari.RoleUser, Content: "Hello!"}},
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(resp.Choices[0].Message.ContentString())
```

### Streaming

Streaming methods return a channel of typed chunks and a buffered error channel. Drain the chunk channel, then check the error channel once it closes.

```go
chunks, errs := client.CompletionStream(ctx, otari.CompletionParams{
    Model:    "openai:gpt-4o-mini",
    Messages: []otari.Message{{Role: otari.RoleUser, Content: "Tell me a story."}},
})

for chunk := range chunks {
    if len(chunk.Choices) > 0 {
        fmt.Print(chunk.Choices[0].Delta.Content)
    }
}

if err := <-errs; err != nil {
    log.Fatal(err)
}
```

### Responses API

The OpenAI-style Responses API is exposed via `Response` (and `ResponseStream`). The gateway returns an opaque payload, so the decoded JSON is delivered as a `map[string]any`. `Input` accepts any JSON-serializable value (a string, a message list, and so on); `Extra` forwards additional `/responses` fields verbatim.

```go
resp, err := client.Response(ctx, otari.ResponseParams{
    Model: "openai:gpt-4o-mini",
    Input: "Write a haiku about Go.",
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(resp["output_text"])
```

Streaming delivers each event as a raw decoded JSON map:

```go
events, errs := client.ResponseStream(ctx, otari.ResponseParams{
    Model: "openai:gpt-4o-mini",
    Input: "Write a haiku about Go.",
})

for event := range events {
    fmt.Println(event["type"])
}

if err := <-errs; err != nil {
    log.Fatal(err)
}
```

### Messages API

The Anthropic-shaped Messages API is exposed via `Message` (and `MessageStream`). `MaxTokens` is required by the gateway. The response is opaque, so the decoded JSON is delivered as a `map[string]any`; `Extra` forwards additional `/messages` fields (`system`, `tools`, `thinking`, and so on) verbatim.

```go
resp, err := client.Message(ctx, otari.MessageParams{
    Model:     "anthropic:claude-3-5-sonnet",
    MaxTokens: 1024,
    Messages: []map[string]any{
        {"role": "user", "content": "Hello!"},
    },
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(resp["content"])
```

Streaming delivers each event as a raw decoded JSON map:

```go
events, errs := client.MessageStream(ctx, otari.MessageParams{
    Model:     "anthropic:claude-3-5-sonnet",
    MaxTokens: 1024,
    Messages: []map[string]any{
        {"role": "user", "content": "Tell me a story."},
    },
})

for event := range events {
    fmt.Println(event["type"])
}

if err := <-errs; err != nil {
    log.Fatal(err)
}
```

### Response metadata

Use `CompletionWithMetadata`, `MessageWithMetadata`, or `ResponseWithMetadata`
to read per-call gateway metadata alongside the usual payload. The metadata
describes only the call that returned it; the client keeps no "last response"
state, so parallel calls each get their own values. The plain methods
(`Completion`, `Message`, `Response`) are unchanged.

| Field | Source | Absent value |
|---|---|---|
| `RequestID` | `Otari-Request-ID` header (printable non-whitespace ASCII, at most 128 characters; otherwise treated as absent) | `""` |
| `Provider` | `Otari-Provider` header: the provider instance name (for example `azure-eu`), not necessarily the provider type | `""` |
| `Model` | `Otari-Model` header: the model sent to the provider. The gateway omits it for non-ASCII model names, and the SDK never infers it from the body | `""` |
| `AttemptCount` | `Otari-Attempt-Count` header | `nil` |
| `Fallback` | `Otari-Fallback` header (`true`/`false` only) | `nil` |
| `DeploymentPaid` | `Otari-Deployment-Paid` header (`true`/`false` only) | `nil` |
| `DurationMs` | `Otari-Response-Duration-Ms` header, in milliseconds | `nil` |
| `Cost` | `usage.cost_usd`, `usage.pricing_source`, and `usage.tool_cost_usd` in the response body | `nil` |
| `IdempotentReplayed` | `Otari-Idempotent-Replayed` header equals `true` (case-insensitive); see [Retrying safely](#retrying-safely-idempotency-key) | `false` |

A field is absent when the gateway did not send it or sent a value the SDK
could not parse; parsing never fails the call. **Absent is not zero**: check
for `""` or `nil` before using a value. The served-by fields are sent only on
successful Chat, Messages, and Responses calls, so after an HTTP error only
`RequestID` can be set. Check the returned error as usual, including when a
gateway error response carries a request ID.

`Cost` keeps the gateway's exact decimal strings (for example `"0.012400"`);
the SDK does no float conversion. `"0.000000"` is a reported zero cost.
`Cost == nil` means **not reported inline, which is not the same as unpriced**:
the gateway leaves it out for unpriced models, estimates, responses without
provider usage, and older gateways alike. To recover the settled cost after an
error, or when `Cost` is nil, look the call up by its request ID with
`GET /api/v1/usage/requests/{request_id}` (requires the `usage:read` scope).

```go
resp, metadata, err := client.CompletionWithMetadata(ctx, otari.CompletionParams{
    Model:    "openai:gpt-4o-mini",
    Messages: []otari.Message{{Role: otari.RoleUser, Content: "Hello!"}},
})
if err != nil {
    log.Fatalf("request %q failed: %v", metadata.RequestID, err)
}
fmt.Println(metadata.RequestID, metadata.Provider, resp.Choices[0].Message.ContentString())
if metadata.Cost != nil {
    fmt.Println("cost (USD):", metadata.Cost.CostUSD, "from", metadata.Cost.PricingSource)
}
```

The corresponding `*StreamWithMetadata` methods add a buffered metadata channel
to the event and error channels. The SDK publishes one metadata value when the
HTTP response opens, before the first event, with every header field above. The
channel closes without a value if the call never receives a response. You can
read it before ranging over the events or skip reading it altogether. Because
the value is sent when the stream opens, its `Cost` is always `nil`; a
stream's cost arrives only on its terminal usage event (see
[Cost on streams](#cost-on-streams)).

```go
chunks, errs, metadata := client.CompletionStreamWithMetadata(ctx, otari.CompletionParams{
    Model:    "openai:gpt-4o-mini",
    Messages: []otari.Message{{Role: otari.RoleUser, Content: "Hello!"}},
})
if response, ok := <-metadata; ok {
    fmt.Println(response.RequestID, response.Provider)
}
for chunk := range chunks {
    if len(chunk.Choices) > 0 {
        fmt.Print(chunk.Choices[0].Delta.Content)
    }
}
if err := <-errs; err != nil {
    log.Fatal(err)
}
```

#### Cost on streams

The gateway reports a stream's inline cost on its terminal usage event, and
the SDK exposes it there as the same `*otari.Cost` type:

| Stream | Where the cost is | How to read it |
|---|---|---|
| `CompletionStream` | the last chunk that has `usage` and either no choices (the `include_usage` chunk) or a `finish_reason` | `chunk.Cost` |
| `MessageStream` | the `usage` of the `message_delta` event | `otari.EventCost(event)` |
| `ResponseStream` | the `response.usage` of the `response.completed` event | `otari.EventCost(event)` |

`chunk.Cost` and `otari.EventCost` are `nil` on every other chunk or event.
For chat, the gateway drops the `include_usage` chunk unless the request asks
for it, so set `StreamOptions: &otari.StreamOptions{IncludeUsage: true}`. As
for buffered calls, `nil` means not reported inline (not the same as
unpriced) and `"0.000000"` is a reported zero cost. A stream that ends before
its terminal event, for example because you cancelled it, has no inline cost:
use the request ID from the metadata channel with
`GET /api/v1/usage/requests/{request_id}` instead. `Cost` is not part of a
chunk's JSON encoding.

```go
chunks, errs := client.CompletionStream(ctx, otari.CompletionParams{
    Model:         "openai:gpt-4o-mini",
    Messages:      []otari.Message{{Role: otari.RoleUser, Content: "Hello!"}},
    StreamOptions: &otari.StreamOptions{IncludeUsage: true},
})
var cost *otari.Cost
for chunk := range chunks {
    if chunk.Cost != nil {
        cost = chunk.Cost
    }
}
if err := <-errs; err != nil {
    log.Fatal(err)
}
if cost != nil {
    fmt.Println("cost (USD):", cost.CostUSD, "from", cost.PricingSource)
}

events, errs := client.MessageStream(ctx, otari.MessageParams{ /* ... */ })
for event := range events {
    if cost := otari.EventCost(event); cost != nil {
        fmt.Println("cost (USD):", cost.CostUSD)
    }
}
```

### Embeddings

```go
result, err := client.Embedding(ctx, otari.EmbeddingParams{
    Model: "openai:text-embedding-3-small",
    Input: "Hello world",
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(result.Data[0].Embedding)
```

### Listing models

```go
models, err := client.ListModels(ctx)
if err != nil {
    log.Fatal(err)
}
for _, m := range models.Data {
    fmt.Println(m.ID)
}
```

### Moderation

```go
result, err := client.Moderation(ctx, otari.ModerationParams{
    Model: "openai:omni-moderation-latest",
    Input: "some content to check",
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Flagged: %v\n", result.Results[0].Flagged)
```

### Reranking

```go
result, err := client.Rerank(ctx, otari.RerankParams{
    Model:     "cohere:rerank-v3.5",
    Query:     "What is machine learning?",
    Documents: []string{"ML is a subset of AI", "The weather is nice"},
})
if err != nil {
    log.Fatal(err)
}
for _, r := range result.Results {
    fmt.Printf("doc[%d] score=%.3f\n", r.Index, r.RelevanceScore)
}
```

### Batch operations

Create a batch, poll it with `RetrieveBatch`, cancel it with `CancelBatch`, enumerate jobs with `ListBatches`, and fetch results with `RetrieveBatchResults`. Each lookup takes the batch ID and the upstream provider.

```go
// Create a batch.
batch, err := client.CreateBatch(ctx, otari.CreateBatchParams{
    Model: "openai:gpt-4o-mini",
    Requests: []otari.BatchRequestItem{
        {CustomID: "req-1", Body: map[string]any{"messages": []any{
            map[string]any{"role": "user", "content": "Hello"},
        }}},
    },
    CompletionWindow: "24h",
})
if err != nil {
    log.Fatal(err)
}

// Check status later.
status, err := client.RetrieveBatch(ctx, batch.ID, batch.Provider)
if err != nil {
    log.Fatal(err)
}
fmt.Println(status.Status)

// Retrieve results once complete.
results, err := client.RetrieveBatchResults(ctx, batch.ID, batch.Provider)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("%d results\n", len(results.Results))
```

### Timeouts and cancellation

Every method takes a `context.Context`. It is your own control over a call
and is never overridden: cancel it to stop a call (or a stream), or give it a
deadline to bound the whole call, stream body included. On top of it, the SDK
offers four independent timeout knobs in `otari.Timeouts`:

| Knob | Bounds | Default (SDK-built client) |
|------|--------|-----------------------------|
| `Connect` | Establishing a new connection (TCP dial and TLS handshake) | Go's own (30 s dial, 10 s TLS) |
| `Total` | A non-streaming call, from start until the response body is read | 120 s |
| `StreamHeaders` | A stream, from start until the response headers arrive | `Total` |
| `StreamIdle` | A stream body: the wait for the next bytes | none |

A per-call `Connect` bounds only the TCP dial; the TLS handshake uses the
client-level value. `Total` never bounds a stream body, so a stream may run as
long as the model keeps sending. To cap a whole stream, put a deadline on its context.

```go
client, err := otari.New(
    otari.WithOtariKey("your-gateway-api-key"),
    otari.WithBaseURL("http://localhost:8000"),
    otari.WithTimeouts(otari.Timeouts{
        Connect:       5 * time.Second,
        Total:         60 * time.Second,
        StreamHeaders: 30 * time.Second,
        StreamIdle:    60 * time.Second,
    }),
)

// Per call: set fields override the client's, unset fields inherit,
// otari.NoTimeout turns a knob off for this call.
ctx := otari.ContextWithTimeouts(ctx, otari.Timeouts{Total: 5 * time.Second})
models, err := client.ListModels(ctx)
```

Layering, from lowest to highest: the SDK defaults, the client options
(`WithTimeout`, then `WithTimeouts`, merged field by field), and per-call
values from `ContextWithTimeouts` (also field by field). Your context composes
with all of them, and whichever fires first wins; when both have fired, your
context's error is reported. `WithTimeout(d)` keeps its meaning: it sets
`Total` and `StreamHeaders` to `d`. A zero field means "unset"; a negative
value other than `otari.NoTimeout` is rejected (by `New`, or by the call for a
per-call value, with `ErrInvalidRequest`). The knobs apply to every method,
including `ControlPlane` aliases and its `Raw` generated client.

**Keepalives.** The gateway sends a keepalive on idle streams every 15 s by
default (a `: keepalive` comment on chat and responses, an `event: ping` on
messages). Any received bytes reset `StreamIdle`, so a long wait for the first
token is not reported as idle while keepalives flow. Set `StreamIdle` to at
least twice the keepalive interval: 30 s or more, 60 s recommended.

**Which error you get.**

| What ended the call | Error | Check |
|---------------------|-------|-------|
| An SDK knob fired | `*RequestTimeoutError` (`Phase`: `connect`, `headers`, `total` or `idle`; `Timeout`: the bound) | `errors.Is(err, otari.ErrRequestTimeout)`; also matches `context.DeadlineExceeded` |
| Your `http.Client.Timeout` fired (see below) | `*RequestTimeoutError` with `Timeout` zero | `errors.Is(err, otari.ErrRequestTimeout)` |
| You cancelled the context | the context's error | `errors.Is(err, context.Canceled)` |
| Your context deadline passed | the context's error, not a `*RequestTimeoutError` | `errors.Is(err, context.DeadlineExceeded)` |
| The gateway answered 504 | `*TimeoutError` | `errors.Is(err, otari.ErrTimeout)`; never `ErrRequestTimeout` |

A timeout or cancellation in the middle of a stream is always reported on the
error channel; the event channel never just closes as if the stream had
completed.

```go
var rte *otari.RequestTimeoutError
switch {
case errors.As(err, &rte):
    log.Printf("SDK timeout in %s phase (bound %v)", rte.Phase, rte.Timeout)
case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
    log.Print("stopped by the caller's context")
case errors.Is(err, otari.ErrTimeout):
    log.Print("the gateway timed out (504)")
}
```

**Cancelled work may still be charged.** Cancelling or timing out closes the
connection, and the gateway stops generating, but the work it already did
before noticing may still be billed.

**Your own `http.Client`.** A client passed to `WithHTTPClient` is used as is:
the SDK never modifies it or its `Transport` (it sends through a copy that
wraps the transport). Its limits keep applying:

- Its `Timeout` covers the whole call, and in `net/http` that includes reading
  a stream body, so a client with a `Timeout` also caps streams. Use a client
  with `Timeout: 0` plus `StreamIdle` if you stream for long. When its
  `Timeout` fires, the error is a `*RequestTimeoutError` whose `Timeout` is
  zero (the SDK does not know the value) and whose `Phase` is inferred.
- The SDK's 120 s default does not apply. Knobs you set (`WithTimeout`,
  `WithTimeouts`, `ContextWithTimeouts`) are added on top, so the tighter
  bound wins.
- `Connect` is ignored: configure dialing on your own transport.

With the SDK-built client, stream bodies are no longer capped by `WithTimeout`
(they used to be killed after 120 s by `http.Client.Timeout`).

### Retrying safely (Idempotency-Key)

The SDK never retries a request by itself, and it never makes up an
idempotency key. If a buffered call's outcome is unknown (a transport error,
or a `*RequestTimeoutError`), the gateway may still have run and billed it.
To retry without running it twice, opt in to an `Idempotency-Key` before the
first attempt and resend the **identical** request with the **same key**:

```go
key := uuid.NewString() // github.com/google/uuid; any 1 to 255 printable ASCII characters, one per logical request
ctx := otari.ContextWithIdempotencyKey(ctx, key)

resp, metadata, err := client.CompletionWithMetadata(ctx, params)
// On a transport error or *RequestTimeoutError, call again with the same ctx
// (same key) and the same params. Your code owns the retry and its backoff.
if err == nil && metadata.IdempotentReplayed {
    // The gateway returned the stored response of an earlier attempt: no new
    // provider call and no new charge. RequestID and Cost are the original's.
}
```

**Where the key applies.** Only the buffered `Completion`, `Message` and
`Response` methods and their `WithMetadata` variants send it, as the
`Idempotency-Key` header (never in the JSON body). Streaming methods called
with a keyed context fail with `ErrInvalidRequest` before anything is sent,
because the gateway does not replay streams. Every other call (embeddings,
moderation, rerank, batches, `CountTokens`, models, the control plane, MCP)
ignores the key and never sends it. A key that is empty, longer than 255
characters, not printable ASCII, or that starts or ends with a space fails with
`ErrInvalidRequest` before anything is sent.

**Same request means same bytes.** The gateway hashes the endpoint, the JSON
body, and the headers that shape a request (for example `Otari-Tags` or
`Otari-Conversation-Id` set on your `http.Client`). Resend the same params with
the same client configuration. A key reused with a different request is
rejected with HTTP 422, which surfaces as `ErrInvalidRequest`
(`StatusCode` 422); use a new key for a new request.

**While the first attempt is still running** the gateway answers HTTP 409
with `Retry-After`. With a key, the SDK reports that as
`*IdempotencyInFlightError` (`errors.Is(err, otari.ErrIdempotencyInFlight)`)
with `RetryAfter` in seconds. Wait that long and resend with the same key,
backing off if it repeats. Do not switch to a new key while the original may
still be running: a new key runs and bills the request again. A 409 without a
key, or without the `Retry-After` header and with no gateway error code, keeps
the usual status mapping.

```go
var inFlight *otari.IdempotencyInFlightError
if errors.As(err, &inFlight) {
    time.Sleep(time.Duration(inFlight.RetryAfter) * time.Second)
    // resend with the same ctx and params
}
```

**What the gateway guarantees, and what it does not.** Replay works only when
the gateway's idempotency store is enabled: its retention is above zero
(default 24 hours) and its secret key is configured (`OTARI_SECRET_KEY`;
a SQLite gateway generates one by default). Otherwise the gateway ignores the
header **silently** and every retry runs again, so do not assume a replay:
check `IdempotentReplayed`. Even when enabled, a keyed retry runs and is billed
again when:

- the stored response would have been larger than 8 MiB;
- the retention period has passed;
- the gateway's `OTARI_SECRET_KEY` was rotated since the first attempt;
- the gateway died after the provider answered but before storing the result;
- the gateway's database was unreachable for about a lease (60 s by default).

Only successful responses are stored: if the first attempt failed, the next
attempt with the same key runs fresh. MCP's `client_execution_id` is not an
idempotency key.

### Error handling

All errors are typed. Use `errors.Is` for sentinel checks and `errors.As` for typed details:

```go
import "errors"

resp, err := client.Completion(ctx, params)
if err != nil {
    switch {
    case errors.Is(err, otari.ErrBudgetExceeded):
        var budget *otari.BudgetExceededError
        errors.As(err, &budget)
        log.Fatalf("Budget exceeded (scope %s), retry in %ds", budget.BudgetScope, budget.RetryAfter)
    case errors.Is(err, otari.ErrPermissionDenied):
        log.Fatal("Refused by policy (model not allowed, user blocked, ...)")
    case errors.Is(err, otari.ErrAuthentication):
        log.Fatal("Invalid credentials")
    case errors.Is(err, otari.ErrRateLimit):
        log.Fatal("Rate limited, try again later")
    case errors.Is(err, otari.ErrInsufficientFunds):
        log.Fatal("Out of funds")
    default:
        log.Fatal(err)
    }
}
```

Errors are classified by the gateway's stable error code first (the
`Otari-Error-Code` header, or `code` in the body), then by HTTP status. Every
error mapped from an HTTP response carries `StatusCode`, `GatewayCode` (empty
when the response had no code; unknown future codes are kept) and `RequestID`
(the `Otari-Request-ID` header, empty when absent). `AsOtariError` reads them
from any typed error:

```go
if e, ok := otari.AsOtariError(err); ok {
    log.Printf("status=%d code=%s request_id=%s", e.StatusCode, e.GatewayCode, e.RequestID)
}
```

| Gateway code | Error Type | Sentinel |
|--------------|-----------|----------|
| `budget_exceeded` | `*BudgetExceededError` (`BudgetScope`, `RetryAfter`, `EndUser`, `EndUserBudget`) | `ErrBudgetExceeded` and `ErrPermissionDenied` |
| `model_not_allowed`, `model_not_serving`, `user_blocked`, `user_mismatch`, `private_inference_not_allowed`, `country_not_supported`, `web_access_disabled`, `end_user_budget_not_allowed`, `end_user_limit_reached`, `guardrail_violation` | `*PermissionDeniedError` | `ErrPermissionDenied` |
| `provider_not_configured`, `provider_credential_rejected`, `guardrail_not_configured` | `*ProviderSetupError` | `ErrProviderSetup` |
| `rate_limited`, `upstream_rate_limited` | `*RateLimitError` | `ErrRateLimit` |
| `insufficient_funds`, `pricing_required` | `*InsufficientFundsError` | `ErrInsufficientFunds` |
| `model_not_found`, `invalid_model` | `*ModelNotFoundError` | `ErrModelNotFound` |
| `context_length_exceeded` | `*ContextLengthError` | `ErrContextLength` |

Responses with no code, or a code not listed above, fall back to the status:

| HTTP Status | Error Type | Sentinel | Description |
|------------|-----------|----------|-------------|
| 400 (capability) | `*UnsupportedCapabilityError` | `ErrUnsupported` | Provider does not support the requested capability |
| 400, 422 | `*ProviderError` | `ErrProvider` and `ErrInvalidRequest` | Request rejected as invalid (`StatusCode` holds the status) |
| 401, 403 | `*AuthenticationError` | `ErrAuthentication` | Invalid or missing credentials |
| 402 | `*InsufficientFundsError` | `ErrInsufficientFunds` | Budget or credits exhausted |
| 404 | `*ModelNotFoundError` | `ErrModelNotFound` | Model not found, or no provider key configured for the requested provider; the error carries the gateway's detail |
| 409 | `*BatchNotCompleteError` | `ErrBatchNotComplete` | Batch not yet finished (includes `BatchID`, `Status`) |
| 409 with `Retry-After`, on a keyed buffered Chat, Messages or Responses call | `*IdempotencyInFlightError` (`RetryAfter`) | `ErrIdempotencyInFlight` | An earlier request with the same `Idempotency-Key` is still running; see [Retrying safely](#retrying-safely-idempotency-key) |
| 424 | `*ProviderSetupError` | `ErrProviderSetup` | Provider or guardrail not set up; not retryable |
| 429 | `*RateLimitError` | `ErrRateLimit` | Rate limit exceeded |
| 502 | `*UpstreamProviderError` | `ErrUpstreamProvider` | Upstream provider unreachable |
| 504 | `*TimeoutError` | `ErrTimeout` | Gateway timed out waiting for provider (a client-side timeout is `*RequestTimeoutError` instead; see [Timeouts and cancellation](#timeouts-and-cancellation)) |
| 3xx | (wrapped transport error) | `ErrRedirect` | Gateway answered with a redirect. The SDK never follows one, because the request carries credentials; set the base URL to the address the gateway answers on |

## Project Structure

```
otari-sdk-go/
├── otari/                  # Main package (hand-written ergonomic shell)
│   ├── client.go           # Client struct, constructor, chat/messages/responses methods
│   ├── config.go           # Functional options (WithBaseURL, WithAPIKey, WithPlatformMode, ...)
│   ├── streaming.go        # Hand-written SSE decoder (channel-based streaming)
│   ├── errors.go           # Typed error hierarchy with sentinel errors
│   ├── types.go            # Request/response types
│   ├── batch.go            # Batch API methods
│   ├── moderation.go       # Content moderation
│   ├── rerank.go           # Document reranking
│   ├── control_plane.go    # Control-plane API (keys/users/budgets/pricing/usage)
│   ├── conversion.go       # Type conversions
│   ├── request.go          # HTTP request helpers
│   ├── transport.go        # HTTP transport helpers
│   ├── otari.go            # Package documentation
│   ├── client/             # Generated OpenAPI core (do not hand-edit; regenerated from the spec)
│   └── *_test.go           # Unit, integration, and endpoint-coverage tests
├── examples/
│   └── quickstart/         # Quick smoke test
├── sdk-endpoints.txt       # Endpoint-coverage manifest (generated; edit it in otari)
├── go.mod
├── go.sum
└── README.md
```

## Development

```bash
# Run tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Build
go build ./...

# Vet
go vet ./...
```

### Conformance tests

`go test ./...` also runs the shared SDK conformance suite (tier 1, mocked
replay) in `otari/conformance_test.go`. It drives the public API against
`conformance/pack/`, a byte-identical vendored copy of the shared pack, served
by a loopback replay server started with `python3` (3.8 or newer). Without
`python3` the suite is skipped locally and fails when `CI=true`. Cases that
are expected to fail are listed in `otari/xfail.json`; one that starts passing
fails the run. Never edit files under `conformance/pack/`: an integrity test
checks every byte against `MANIFEST.json` and `SOURCE`.

## Documentation

- **[Full Documentation](https://mozilla-ai.github.io/otari/)** - Complete guides and API reference
- **[Supported Providers](https://mozilla-ai.github.io/otari/providers/)** - List of all supported LLM providers
- **[Gateway Documentation](https://mozilla-ai.github.io/otari/gateway/overview/)** - Gateway setup and deployment
- **[Python SDK](https://github.com/mozilla-ai/otari-sdk-python)** - The Python SDK
- **[TypeScript SDK](https://github.com/mozilla-ai/otari-sdk-ts)** - The TypeScript SDK for Node.js applications
- **[otari Platform (Beta)](https://otari.ai/)** - Hosted control plane for key management, usage tracking, and cost visibility

## Contributing

We welcome contributions from developers of all skill levels! Please see the [Contributing Guide](https://github.com/mozilla-ai/otari/blob/main/CONTRIBUTING.md) or open an issue to discuss changes.

## License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.
