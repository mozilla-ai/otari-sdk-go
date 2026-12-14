package otari

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Error codes used in OtariError.Code field.
const (
	codeAuthError         = "auth_error"
	codeBatchNotComplete  = "batch_not_complete"
	codeBudgetExceeded    = "budget_exceeded"
	codeContentFilter     = "content_filter"
	codeContextLength     = "context_length_exceeded"
	codeIdempotencyBusy   = "idempotency_in_flight"
	codeInsufficientFunds = "insufficient_funds"
	codeInvalidRequest    = "invalid_request"
	codeMissingAPIKey     = "missing_api_key"
	codeModelNotFound     = "model_not_found"
	codePermissionDenied  = "permission_denied"
	codeProviderError     = "provider_error"
	codeProviderSetup     = "provider_setup"
	codeRateLimit         = "rate_limit"
	codeTimeout           = "otari_timeout"
	codeUnsupported       = "unsupported"
	codeUpstreamProvider  = "upstream_provider"
)

// Sentinel errors for type checking with errors.Is().
var (
	// ErrAuthentication is matched by errors.Is on authentication failures
	// (HTTP 401, and HTTP 403 without a known gateway error code).
	ErrAuthentication = stderrors.New("authentication failed")

	// ErrBudgetExceeded is matched by errors.Is when a budget refused the
	// request (gateway code budget_exceeded). A *BudgetExceededError also
	// matches ErrPermissionDenied.
	ErrBudgetExceeded = stderrors.New("budget exceeded")

	// ErrBatchNotComplete is matched by errors.Is when retrieving batch
	// results on a batch that has not yet finished processing (HTTP 409).
	ErrBatchNotComplete = stderrors.New("batch not yet complete")

	// ErrContentFilter is matched by errors.Is when content is blocked by safety filters.
	ErrContentFilter = stderrors.New("content filtered")

	// ErrContextLength is matched by errors.Is when the context exceeds the model's limit.
	ErrContextLength = stderrors.New("context length exceeded")

	// ErrIdempotencyInFlight is matched by errors.Is when a keyed Chat,
	// Messages or Responses call was refused because an earlier request with
	// the same Idempotency-Key is still running (HTTP 409 with Retry-After).
	// The SDK does not retry: wait RetryAfter seconds, then resend the
	// identical request with the same key. See IdempotencyInFlightError.
	ErrIdempotencyInFlight = stderrors.New("idempotent request still in progress")

	// ErrInsufficientFunds is matched by errors.Is on payment-required errors (HTTP 402).
	ErrInsufficientFunds = stderrors.New("insufficient funds")

	// ErrInvalidRequest is matched by errors.Is when the request is malformed.
	ErrInvalidRequest = stderrors.New("invalid request")

	// ErrMissingAPIKey is matched by errors.Is when no API key is provided.
	ErrMissingAPIKey = stderrors.New("missing API key")

	// ErrModelNotFound is matched by errors.Is when the requested model doesn't exist (HTTP 404).
	ErrModelNotFound = stderrors.New("model not found")

	// ErrPermissionDenied is matched by errors.Is when the gateway refused an
	// authenticated request by policy, such as a model the key may not use or
	// a blocked user. Unlike ErrAuthentication, the credentials are valid.
	ErrPermissionDenied = stderrors.New("permission denied")

	// ErrProvider is matched by errors.Is for general provider-side errors.
	ErrProvider = stderrors.New("provider error")

	// ErrProviderSetup is matched by errors.Is when the gateway could not
	// serve the request because a provider or guardrail is not set up, or the
	// gateway's provider credential was rejected (HTTP 424). Retrying does not
	// help; an operator has to fix the configuration.
	ErrProviderSetup = stderrors.New("provider setup required")

	// ErrRateLimit is matched by errors.Is when the API rate limit is exceeded (HTTP 429).
	ErrRateLimit = stderrors.New("rate limit exceeded")

	// ErrRedirect is matched by errors.Is when the gateway answers with a
	// redirect. The SDK never follows one, because the request carries
	// credentials and the redirect may name another host.
	ErrRedirect = stderrors.New("refusing to follow redirect")

	// ErrTimeout is matched by errors.Is on otari timeout errors (HTTP 504).
	ErrTimeout = stderrors.New("otari timeout")

	// ErrUnsupported is matched by errors.Is when an operation is not supported by the provider.
	ErrUnsupported = stderrors.New("operation not supported by provider")

	// ErrUpstreamProvider is matched by errors.Is on upstream provider errors (HTTP 502).
	ErrUpstreamProvider = stderrors.New("upstream provider error")
)

// OtariError is the base error type for all otari SDK errors.
// It wraps the original error and includes provider context.
type OtariError struct {
	// Code is a short error code (e.g., "rate_limit", "auth_error").
	Code string

	// Provider is the name of the provider that returned the error.
	Provider string

	// Err is the underlying error (original provider error).
	Err error

	// StatusCode is the HTTP status of the gateway response the error was
	// mapped from. It is zero for errors that did not come from an HTTP
	// response.
	StatusCode int

	// GatewayCode is the stable gateway error code (for example
	// "budget_exceeded" or "model_not_allowed") read from the
	// Otari-Error-Code header or the response body. It is empty when the
	// response carried no well-formed code. Unlike Code, which holds the
	// SDK's own category, GatewayCode keeps unknown future codes too.
	GatewayCode string

	// RequestID is the Otari-Request-ID header of the error response, for
	// correlating the failure with gateway logs. It is empty when the
	// response carried no well-formed request ID.
	RequestID string

	// sentinel is the sentinel error for errors.Is() matching.
	sentinel error
}

// newOtariError constructs an OtariError. This exists so the unexported
// sentinel field can be set by typed error constructors.
func newOtariError(code, provider string, err, sentinel error) OtariError {
	return OtariError{
		Code:     code,
		Provider: provider,
		Err:      err,
		sentinel: sentinel,
	}
}

// Error implements the error interface.
func (e *OtariError) Error() string {
	msg := ""
	if e.Err != nil {
		msg = e.Err.Error()
	}
	if e.Provider != "" {
		return fmt.Sprintf("[%s] %s: %s", e.Provider, e.Code, msg)
	}
	return fmt.Sprintf("%s: %s", e.Code, msg)
}

// Is allows checking error types with errors.Is().
func (e *OtariError) Is(target error) bool {
	return e.sentinel != nil && target == e.sentinel
}

// Unwrap returns the underlying error for errors.Is() and errors.As().
func (e *OtariError) Unwrap() error {
	return e.Err
}

// base returns the embedded OtariError. Every typed error embeds OtariError,
// so this is promoted to all of them and lets AsOtariError reach the shared
// fields regardless of the concrete type.
func (e *OtariError) base() *OtariError {
	return e
}

// AsOtariError finds the first otari SDK error in err's chain and returns its
// shared OtariError fields (Code, StatusCode, GatewayCode, RequestID, ...).
// It works for every typed error, such as *RateLimitError or
// *BudgetExceededError, which errors.As with a *OtariError target does not.
func AsOtariError(err error) (*OtariError, bool) {
	var b interface{ base() *OtariError }
	if stderrors.As(err, &b) {
		return b.base(), true
	}
	return nil, false
}

// AuthenticationError is returned when authentication fails (HTTP 401, 403).
type AuthenticationError struct {
	OtariError
}

// BudgetExceededError is returned when a budget refused the request
// (gateway code budget_exceeded, HTTP 403). It matches both
// errors.Is(err, ErrBudgetExceeded) and errors.Is(err, ErrPermissionDenied).
type BudgetExceededError struct {
	OtariError

	// BudgetScope is the Otari-Budget-Scope header: "user" for the billed
	// user's own budget, otherwise the refusing ceiling's scope (for example
	// "organization" or "api_token"). Empty when absent.
	BudgetScope string

	// RetryAfter is the Retry-After header in seconds: when the refusing
	// budget's window resets. Zero when absent; it may be days away.
	RetryAfter int

	// EndUser is the service key end user the refusal names (end_user in the
	// body). Empty when the refusal is not about an end user.
	EndUser string

	// EndUserBudget is the Otari-End-User-Budget header naming the end
	// user's budget. Empty when absent.
	EndUserBudget string
}

// Is reports whether target is ErrBudgetExceeded or ErrPermissionDenied.
func (e *BudgetExceededError) Is(target error) bool {
	return target == ErrBudgetExceeded || target == ErrPermissionDenied
}

// BatchNotCompleteError is returned when RetrieveBatchResults is called on
// a batch that has not finished processing yet (HTTP 409).
type BatchNotCompleteError struct {
	OtariError
	BatchID string
	Status  string
}

// ContentFilterError is returned when content is blocked by safety filters.
type ContentFilterError struct {
	OtariError
}

// ContextLengthError is returned when the context exceeds the model's limit.
type ContextLengthError struct {
	OtariError
}

// IdempotencyInFlightError is returned by a buffered Completion, Message or
// Response call made with ContextWithIdempotencyKey when the gateway answered
// HTTP 409 because an earlier request with the same key is still running.
// The SDK classifies a 409 this way only when the request sent a key, the
// response carried an integer Retry-After header and no gateway error code;
// any other 409 keeps the status mapping. It matches
// errors.Is(err, ErrIdempotencyInFlight), never ErrBatchNotComplete.
//
// The SDK never retries. Wait RetryAfter seconds and resend the identical
// request with the same key; do not switch keys while the original may still
// be running, because a new key runs and bills the request again.
type IdempotencyInFlightError struct {
	OtariError

	// RetryAfter is the Retry-After header in seconds.
	RetryAfter int
}

// InsufficientFundsError is returned when the account has insufficient funds (HTTP 402).
type InsufficientFundsError struct {
	OtariError
}

// InvalidRequestError is returned when the request is malformed.
type InvalidRequestError struct {
	OtariError
}

// MissingAPIKeyError is returned when no API key is provided.
type MissingAPIKeyError struct {
	OtariError
	EnvVar string // The environment variable that should contain the key
}

// ModelNotFoundError is returned when the requested model doesn't exist (HTTP 404).
type ModelNotFoundError struct {
	OtariError
}

// PermissionDeniedError is returned when the gateway refused an
// authenticated request by policy (HTTP 403 with a gateway code such as
// model_not_allowed, user_blocked or guardrail_violation). Matches
// errors.Is(err, ErrPermissionDenied), not ErrAuthentication.
type PermissionDeniedError struct {
	OtariError
}

// ProviderSetupError is returned when the gateway could not serve the
// request because of provider or guardrail configuration (HTTP 424, gateway
// codes provider_not_configured, provider_credential_rejected and
// guardrail_not_configured). It is not retryable. Matches
// errors.Is(err, ErrProviderSetup).
type ProviderSetupError struct {
	OtariError
}

// ProviderError is returned for general provider-side errors.
//
// A gateway HTTP 400 or 422 without a known gateway error code is a request
// the gateway rejected as invalid: it stays a *ProviderError for
// compatibility, and errors.Is also matches ErrInvalidRequest.
type ProviderError struct {
	OtariError
	StatusCode int

	// invalidRequest marks a 400/422 status fallback so that errors.Is also
	// matches ErrInvalidRequest.
	invalidRequest bool
}

// Is reports whether target is ErrProvider, or ErrInvalidRequest for a 400
// or 422 status fallback.
func (e *ProviderError) Is(target error) bool {
	if e.invalidRequest && target == ErrInvalidRequest {
		return true
	}
	return e.OtariError.Is(target)
}

// RateLimitError is returned when the API rate limit is exceeded (HTTP 429).
type RateLimitError struct {
	OtariError
	RetryAfter int // Seconds until retry is allowed, if known
}

// TimeoutError is returned when the otari gateway times out (HTTP 504).
type TimeoutError struct {
	OtariError
}

// UnsupportedCapabilityError indicates a provider does not support a given
// operation (e.g. moderation). Use errors.As to detect:
//
//	var unsup *otari.UnsupportedCapabilityError
//	if errors.As(err, &unsup) {
//	    // unsup.Operation, unsup.Provider ...
//	}
//
// Also matches errors.Is(err, ErrUnsupported).
type UnsupportedCapabilityError struct {
	OtariError
	// Operation names the unsupported capability (e.g. "moderation",
	// "multimodal_moderation").
	Operation string
}

// UpstreamProviderError is returned when the upstream provider is
// unreachable (HTTP 502).
type UpstreamProviderError struct {
	OtariError
}

// newAuthenticationError creates a new AuthenticationError.
func newAuthenticationError(provider string, err error) *AuthenticationError {
	return &AuthenticationError{
		OtariError: newOtariError(codeAuthError, provider, err, ErrAuthentication),
	}
}

// newBatchNotCompleteError constructs a BatchNotCompleteError for the given
// batch and upstream-reported status. status may be empty when the server
// did not include a structured status field in the response.
func newBatchNotCompleteError(batchID, status string, cause error) *BatchNotCompleteError {
	if cause == nil {
		switch {
		case batchID != "" && status != "":
			cause = fmt.Errorf("batch %q is not yet complete (status: %s)", batchID, status)
		case batchID != "":
			cause = fmt.Errorf("batch %q is not yet complete", batchID)
		default:
			cause = stderrors.New("batch is not yet complete")
		}
	}
	return &BatchNotCompleteError{
		OtariError: newOtariError(codeBatchNotComplete, providerName, cause, ErrBatchNotComplete),
		BatchID:    batchID,
		Status:     status,
	}
}

// newContentFilterError creates a new ContentFilterError.
func newContentFilterError(provider string, err error) *ContentFilterError {
	return &ContentFilterError{
		OtariError: newOtariError(codeContentFilter, provider, err, ErrContentFilter),
	}
}

// newContextLengthError creates a new ContextLengthError.
func newContextLengthError(provider string, err error) *ContextLengthError {
	return &ContextLengthError{
		OtariError: newOtariError(codeContextLength, provider, err, ErrContextLength),
	}
}

// newInsufficientFundsError creates a new InsufficientFundsError.
func newInsufficientFundsError(provider string, err error) *InsufficientFundsError {
	return &InsufficientFundsError{
		OtariError: newOtariError(codeInsufficientFunds, provider, err, ErrInsufficientFunds),
	}
}

// newInvalidRequestError creates a new InvalidRequestError.
func newInvalidRequestError(provider string, err error) *InvalidRequestError {
	return &InvalidRequestError{
		OtariError: newOtariError(codeInvalidRequest, provider, err, ErrInvalidRequest),
	}
}

// newModelNotFoundError creates a new ModelNotFoundError.
func newModelNotFoundError(provider string, err error) *ModelNotFoundError {
	return &ModelNotFoundError{
		OtariError: newOtariError(codeModelNotFound, provider, err, ErrModelNotFound),
	}
}

// newPermissionDeniedError creates a new PermissionDeniedError.
func newPermissionDeniedError(provider string, err error) *PermissionDeniedError {
	return &PermissionDeniedError{
		OtariError: newOtariError(codePermissionDenied, provider, err, ErrPermissionDenied),
	}
}

// newProviderSetupError creates a new ProviderSetupError.
func newProviderSetupError(provider string, err error) *ProviderSetupError {
	return &ProviderSetupError{
		OtariError: newOtariError(codeProviderSetup, provider, err, ErrProviderSetup),
	}
}

// newProviderError creates a new ProviderError.
func newProviderError(provider string, err error) *ProviderError {
	return &ProviderError{
		OtariError: newOtariError(codeProviderError, provider, err, ErrProvider),
	}
}

// newRateLimitError creates a new RateLimitError.
func newRateLimitError(provider string, err error) *RateLimitError {
	return &RateLimitError{
		OtariError: newOtariError(codeRateLimit, provider, err, ErrRateLimit),
	}
}

// newUnsupportedCapabilityError creates a new UnsupportedCapabilityError for
// the given provider and operation (e.g. "moderation").
func newUnsupportedCapabilityError(provider, operation string, err error) *UnsupportedCapabilityError {
	return &UnsupportedCapabilityError{
		OtariError: newOtariError(codeUnsupported, provider, err, ErrUnsupported),
		Operation:  operation,
	}
}

// --- Unified HTTP error mapping -------------------------------------------
//
// Mirrors the Python reference's _map_api_exception status -> error table.
// Both the generated-client call path and the hand-written SSE streaming shim
// feed (status, header, body) here so there is a single mapping in both auth
// modes.

// unsupportedModerationRe matches the locked gateway phrasing that signals the
// selected provider does not support a moderation request.
var unsupportedModerationRe = regexp.MustCompile(`does not support (?:multimodal )?moderation`)

// errorDetail extracts the gateway's human-readable detail from a response
// body. The gateway encodes it under the FastAPI "detail" key; some upstream
// errors use "message"/"error". Falls back to the raw body, then a default.
func errorDetail(body []byte) string {
	if len(body) > 0 {
		var parsed map[string]json.RawMessage
		if err := json.Unmarshal(body, &parsed); err == nil {
			for _, key := range []string{"detail", "message", "error"} {
				if raw, ok := parsed[key]; ok {
					var s string
					if json.Unmarshal(raw, &s) == nil && s != "" {
						return s
					}
					// Non-string detail (e.g. a validation list): return as-is.
					trimmed := strings.TrimSpace(string(raw))
					if trimmed != "" && trimmed != "null" {
						return trimmed
					}
				}
			}
		}
		if s := strings.TrimSpace(string(body)); s != "" {
			return s
		}
	}
	return "an error occurred"
}

// mapHTTPError maps a non-2xx HTTP response (status + headers + body) to a
// typed otari error. batchID is used to enrich 409 batch errors; pass "" when
// not applicable.
//
// Classification order: the unsupported-moderation 400 special case, then the
// gateway error code (see gatewayCodeErrors), then the HTTP status. Every
// returned error carries StatusCode, GatewayCode and RequestID.
func mapHTTPError(status int, header http.Header, body []byte, batchID string) error {
	gatewayCode := extractGatewayCode(header, body)
	err := classifyHTTPError(status, header, body, batchID, gatewayCode)
	if b, ok := err.(interface{ base() *OtariError }); ok {
		e := b.base()
		e.StatusCode = status
		e.GatewayCode = gatewayCode
		e.RequestID = validHeaderID(header.Get("Otari-Request-ID"))
	}
	return err
}

func classifyHTTPError(status int, header http.Header, body []byte, batchID, gatewayCode string) error {
	detail := errorDetail(body)
	attemptID := header.Get("Otari-Attempt-ID")
	full := detail
	if attemptID != "" {
		full = fmt.Sprintf("%s (attempt_id=%s)", detail, attemptID)
	}
	cause := stderrors.New(full)

	// Unsupported-capability is surfaced regardless of auth mode.
	if status == http.StatusBadRequest && unsupportedModerationRe.MatchString(detail) {
		provider := parseUnsupportedProvider(detail)
		operation := "moderation"
		if strings.Contains(detail, "multimodal") {
			operation = "multimodal_moderation"
		}
		return newUnsupportedCapabilityError(provider, operation, cause)
	}

	if err := errorForGatewayCode(gatewayCode, header, body, cause); err != nil {
		return err
	}

	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		// A 403 without a known code stays an authentication error for
		// compatibility; coded refusals are classified above.
		return newAuthenticationError(providerName, cause)
	case http.StatusPaymentRequired:
		return newInsufficientFundsError(providerName, cause)
	case http.StatusNotFound:
		return newModelNotFoundError(providerName, cause)
	case http.StatusConflict:
		return newBatchNotCompleteError(batchID, batchStatusFromBody(body, detail), cause)
	case http.StatusFailedDependency:
		// The gateway only answers 424 for provider or guardrail setup.
		return newProviderSetupError(providerName, cause)
	case http.StatusTooManyRequests:
		err := newRateLimitError(providerName, cause)
		err.RetryAfter = retryAfterSeconds(header)
		return err
	case http.StatusGatewayTimeout:
		return &TimeoutError{
			OtariError: newOtariError(codeTimeout, providerName, cause, ErrTimeout),
		}
	}

	// 502 and any other 5xx are upstream-provider failures.
	if status == http.StatusBadGateway || (status >= 500 && status < 600) {
		return &UpstreamProviderError{
			OtariError: newOtariError(codeUpstreamProvider, providerName, cause, ErrUpstreamProvider),
		}
	}

	err := newProviderError(providerName, cause)
	err.StatusCode = status
	err.invalidRequest = status == http.StatusBadRequest || status == http.StatusUnprocessableEntity
	return err
}

// mapIdempotentHTTPError maps an error response to a request that sent an
// Idempotency-Key. A 409 is the gateway's in-flight answer only with evidence
// it sends: an integer Retry-After header and no gateway error code. Every
// other response, including a 422 for a key reused with a different request,
// goes through mapHTTPError unchanged.
func mapIdempotentHTTPError(status int, header http.Header, body []byte) error {
	if status == http.StatusConflict && extractGatewayCode(header, body) == "" {
		if retryAfter, ok := retryAfterHeaderSeconds(header); ok {
			cause := stderrors.New(errorDetail(body))
			if attemptID := header.Get("Otari-Attempt-ID"); attemptID != "" {
				cause = fmt.Errorf("%s (attempt_id=%s)", errorDetail(body), attemptID)
			}
			err := &IdempotencyInFlightError{
				OtariError: newOtariError(codeIdempotencyBusy, providerName, cause, ErrIdempotencyInFlight),
				RetryAfter: retryAfter,
			}
			err.StatusCode = status
			err.RequestID = validHeaderID(header.Get(headerRequestID))
			return err
		}
	}
	return mapHTTPError(status, header, body, "")
}

// retryAfterHeaderSeconds parses a Retry-After header given in whole,
// non-negative seconds, reporting false when it is absent or malformed.
func retryAfterHeaderSeconds(header http.Header) (int, bool) {
	raw := strings.TrimSpace(header.Get("Retry-After"))
	if !unsignedIntPattern.MatchString(raw) {
		return 0, false
	}
	secs, err := strconv.Atoi(raw)
	if err != nil {
		return 0, false
	}
	return secs, true
}

// errorForGatewayCode returns the typed error for a known gateway error code,
// or nil when the code is empty or not one the SDK classifies, so the caller
// falls back to the HTTP status.
func errorForGatewayCode(code string, header http.Header, body []byte, cause error) error {
	switch code {
	case "budget_exceeded":
		return &BudgetExceededError{
			OtariError:    newOtariError(codeBudgetExceeded, providerName, cause, ErrBudgetExceeded),
			BudgetScope:   validGatewayCode(header.Get("Otari-Budget-Scope")),
			RetryAfter:    retryAfterSeconds(header),
			EndUser:       bodyStringField(body, "end_user"),
			EndUserBudget: validHeaderID(header.Get("Otari-End-User-Budget")),
		}
	case "model_not_allowed", "model_not_serving", "user_blocked", "user_mismatch",
		"private_inference_not_allowed", "country_not_supported", "web_access_disabled",
		"end_user_budget_not_allowed", "end_user_limit_reached", "guardrail_violation":
		return newPermissionDeniedError(providerName, cause)
	case "provider_not_configured", "provider_credential_rejected", "guardrail_not_configured":
		return newProviderSetupError(providerName, cause)
	case "rate_limited", "upstream_rate_limited":
		err := newRateLimitError(providerName, cause)
		err.RetryAfter = retryAfterSeconds(header)
		return err
	case "insufficient_funds", "pricing_required":
		return newInsufficientFundsError(providerName, cause)
	case "model_not_found", "invalid_model":
		return newModelNotFoundError(providerName, cause)
	case "context_length_exceeded":
		return newContextLengthError(providerName, cause)
	}
	return nil
}

// gatewayCodeRe is the shape of a gateway error code. Anything else is
// treated as absent so a proxy or malformed value never leaks into errors.
var gatewayCodeRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// validGatewayCode trims s and returns it when it is a well-formed gateway
// code, or "" otherwise.
func validGatewayCode(s string) string {
	s = strings.TrimSpace(s)
	if gatewayCodeRe.MatchString(s) {
		return s
	}
	return ""
}

// maxHeaderIDLen bounds identifiers read from response headers.
const maxHeaderIDLen = 128

// validHeaderID returns s when it is 1 to 128 printable, non-whitespace
// ASCII characters, or "" otherwise. It never fabricates an ID.
func validHeaderID(s string) string {
	if s == "" || len(s) > maxHeaderIDLen {
		return ""
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 0x21 || s[i] > 0x7e {
			return ""
		}
	}
	return s
}

// extractGatewayCode reads the gateway error code, in order of precedence:
// the Otari-Error-Code header, a top-level "code" in the body (both the
// {"detail","code"} shape and the Messages envelope), then "code" inside an
// object "detail" (guardrail_violation). The first well-formed value wins.
func extractGatewayCode(header http.Header, body []byte) string {
	if code := validGatewayCode(header.Get("Otari-Error-Code")); code != "" {
		return code
	}
	if len(body) == 0 {
		return ""
	}
	var parsed struct {
		Code   json.RawMessage `json:"code"`
		Detail json.RawMessage `json:"detail"`
	}
	if json.Unmarshal(body, &parsed) != nil {
		return ""
	}
	if code := validGatewayCode(jsonStringOrEmpty(parsed.Code)); code != "" {
		return code
	}
	var detail struct {
		Code json.RawMessage `json:"code"`
	}
	if len(parsed.Detail) > 0 && parsed.Detail[0] == '{' && json.Unmarshal(parsed.Detail, &detail) == nil {
		return validGatewayCode(jsonStringOrEmpty(detail.Code))
	}
	return ""
}

// bodyStringField returns the top-level string field key of a JSON object
// body, or "" when the body is not an object or the field is not a string.
func bodyStringField(body []byte, key string) string {
	var parsed map[string]json.RawMessage
	if len(body) == 0 || json.Unmarshal(body, &parsed) != nil {
		return ""
	}
	return jsonStringOrEmpty(parsed[key])
}

// jsonStringOrEmpty decodes raw as a JSON string, returning "" for any other
// value. It wraps jsonString from response_metadata.go.
func jsonStringOrEmpty(raw json.RawMessage) string {
	s, _ := jsonString(raw)
	return s
}

// retryAfterSeconds parses a Retry-After header given in whole seconds,
// returning 0 when it is absent or not an integer.
func retryAfterSeconds(header http.Header) int {
	if ra := strings.TrimSpace(header.Get("Retry-After")); ra != "" {
		if secs, err := strconv.Atoi(ra); err == nil {
			return secs
		}
	}
	return 0
}

// batchStatusFromBody resolves the batch status for a 409 response. It prefers
// a structured "status" field in the JSON body and otherwise falls back to the
// "... status: <word>" phrasing in the detail message (matching the Python
// reference's regex extraction).
func batchStatusFromBody(body []byte, detail string) string {
	if len(body) > 0 {
		var parsed struct {
			Status string `json:"status"`
		}
		if json.Unmarshal(body, &parsed) == nil && parsed.Status != "" {
			return parsed.Status
		}
	}
	m := regexp.MustCompile(`status: (\w+)`).FindStringSubmatch(detail)
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

// ErrRequestTimeout is matched by errors.Is when a timeout the SDK enforces
// fired (see Timeouts), or when the caller's own http.Client timed out. It is
// distinct from ErrTimeout, which is the gateway's HTTP 504, and from the
// caller's context ending, which surfaces as context.Canceled or
// context.DeadlineExceeded without a *RequestTimeoutError.
var ErrRequestTimeout = stderrors.New("otari: request timeout")

// Timeout phases reported in RequestTimeoutError.Phase.
const (
	// TimeoutPhaseConnect: establishing the connection took too long.
	TimeoutPhaseConnect = "connect"
	// TimeoutPhaseHeaders: a stream's response headers took too long.
	TimeoutPhaseHeaders = "headers"
	// TimeoutPhaseTotal: a non-streaming request took too long, or the
	// caller's http.Client.Timeout fired.
	TimeoutPhaseTotal = "total"
	// TimeoutPhaseIdle: a stream body went quiet for too long.
	TimeoutPhaseIdle = "idle"
)

// RequestTimeoutError is returned when a client-side timeout fired before the
// request completed: one of the SDK's Timeouts knobs, or a limit of an
// http.Client supplied with WithHTTPClient. It matches
// errors.Is(err, ErrRequestTimeout) and errors.Is(err, context.DeadlineExceeded),
// never ErrTimeout (the gateway's 504).
type RequestTimeoutError struct {
	// Phase is the phase that timed out: TimeoutPhaseConnect,
	// TimeoutPhaseHeaders, TimeoutPhaseTotal or TimeoutPhaseIdle.
	Phase string

	// Timeout is the configured bound that fired. It is zero when the
	// timeout came from a limit the SDK did not configure, such as the
	// Timeout of an http.Client passed to WithHTTPClient.
	Timeout time.Duration

	// cause is the transport error, kept for the message only.
	cause error
}

// Error implements the error interface.
func (e *RequestTimeoutError) Error() string {
	msg := fmt.Sprintf("otari: request timeout in %s phase", e.Phase)
	if e.Timeout > 0 {
		msg += fmt.Sprintf(" after %v", e.Timeout)
	}
	if e.cause != nil {
		msg += ": " + e.cause.Error()
	}
	return msg
}

// Is reports whether target is ErrRequestTimeout.
func (e *RequestTimeoutError) Is(target error) bool {
	return target == ErrRequestTimeout
}

// Unwrap returns context.DeadlineExceeded, so existing
// errors.Is(err, context.DeadlineExceeded) checks keep matching.
func (e *RequestTimeoutError) Unwrap() error {
	return context.DeadlineExceeded
}
