package otari

import (
	"context"
	stderrors "errors"
)

// Idempotency-Key replay.
//
// The gateway can store the response of a buffered Chat, Messages or
// Responses request under a caller-chosen key and replay it, without calling
// the provider or billing again, when the identical request is resent with
// the same key. The SDK only carries the key: it never generates one and
// never retries. See ContextWithIdempotencyKey.

const (
	// idempotencyKeyHeader is the request header that carries the key.
	idempotencyKeyHeader = "Idempotency-Key"

	// headerIdempotentReplayed is the response header the gateway sets on a
	// replayed response.
	headerIdempotentReplayed = "Otari-Idempotent-Replayed"

	// maxIdempotencyKeyLen is the gateway's maximum key length.
	maxIdempotencyKeyLen = 255
)

// idempotencyKeyCtx is the context key for the per-call idempotency key.
type idempotencyKeyCtx struct{}

// ContextWithIdempotencyKey returns a context that sends key as the
// Idempotency-Key header on a buffered (non-streaming) Completion, Message or
// Response call, or their WithMetadata variants, made with it.
//
// The key is opt-in and owned by the caller: the SDK never generates one and
// never retries. To retry a call whose outcome is unknown (for example a
// transport error or a *RequestTimeoutError), resend the identical request
// (same params and same client headers) with the same key. Use a new key for
// any other request; a reused key with a different request is rejected by the
// gateway with HTTP 422.
//
// A replayed response has ResponseMetadata.IdempotentReplayed set. The gateway
// honors the key only when its idempotency store is enabled; otherwise it
// ignores the header silently and the request runs again, so check
// IdempotentReplayed rather than assume a replay.
//
// The key must be 1 to 255 printable ASCII characters with no leading or
// trailing space; otherwise the call fails with ErrInvalidRequest before
// anything is sent. A streaming call made with this context also fails with
// ErrInvalidRequest before anything is sent, because the gateway does not
// replay streams. Other calls (embeddings, batches, control plane and so on)
// never send the key. The key is never written to the request body or to
// error messages.
//
// Calling it on a context that already carries a key replaces that key.
func ContextWithIdempotencyKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, idempotencyKeyCtx{}, key)
}

// idempotencyKeyFromContext returns the idempotency key carried by ctx, and
// whether one was set (an empty key set explicitly counts as set).
func idempotencyKeyFromContext(ctx context.Context) (string, bool) {
	key, ok := ctx.Value(idempotencyKeyCtx{}).(string)
	return key, ok
}

// idempotencyKeyForRequest returns the validated key to send on a buffered
// Chat, Messages or Responses call, "" when ctx carries none, or an
// ErrInvalidRequest error for a malformed key.
func idempotencyKeyForRequest(ctx context.Context) (string, error) {
	key, ok := idempotencyKeyFromContext(ctx)
	if !ok {
		return "", nil
	}
	if !validIdempotencyKey(key) {
		// Never echo the key: it may be sensitive to the caller.
		return "", newInvalidRequestError(providerName, stderrors.New(
			"idempotency key must be 1 to 255 printable ASCII characters with no leading or trailing space"))
	}
	return key, nil
}

// validIdempotencyKey mirrors the gateway's rule: 1 to 255 characters, each
// printable ASCII (0x20 to 0x7E), with no leading or trailing space.
func validIdempotencyKey(key string) bool {
	if key == "" || len(key) > maxIdempotencyKeyLen {
		return false
	}
	if key[0] == ' ' || key[len(key)-1] == ' ' {
		return false
	}
	for i := 0; i < len(key); i++ {
		if key[i] < 0x20 || key[i] > 0x7e {
			return false
		}
	}
	return true
}

// errIdempotencyKeyStreaming is the local rejection of a streaming call whose
// context carries an idempotency key.
func errIdempotencyKeyStreaming() error {
	return newInvalidRequestError(providerName, stderrors.New(
		"idempotency key is not supported for streaming requests"))
}
