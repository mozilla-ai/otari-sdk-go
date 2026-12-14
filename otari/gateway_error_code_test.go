package otari

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func gatewayHeader(kv ...string) http.Header {
	h := http.Header{}
	for i := 0; i+1 < len(kv); i += 2 {
		h.Set(kv[i], kv[i+1])
	}
	return h
}

func TestMapHTTPErrorGatewayCodes(t *testing.T) {
	t.Parallel()

	const budgetBody = `{"detail":"Budget limit exceeded","code":"budget_exceeded","end_user":"alice"}`

	tests := []struct {
		name          string
		status        int
		header        http.Header
		body          string
		wantIs        []error
		wantNotIs     []error
		wantCode      string
		wantGateway   string
		wantRequestID string
		check         func(*testing.T, error)
	}{
		{
			name:      "401 without code stays authentication",
			status:    http.StatusUnauthorized,
			body:      `{"detail":"Invalid API key"}`,
			wantIs:    []error{ErrAuthentication},
			wantNotIs: []error{ErrPermissionDenied},
			wantCode:  codeAuthError,
		},
		{
			name:   "403 budget_exceeded via header and body",
			status: http.StatusForbidden,
			header: gatewayHeader(
				"Otari-Error-Code", "budget_exceeded",
				"Otari-Budget-Scope", "user",
				"Otari-End-User-Budget", "budget-123",
				"Retry-After", "3600",
				"Otari-Request-ID", "req_abc123",
			),
			body:          budgetBody,
			wantIs:        []error{ErrBudgetExceeded, ErrPermissionDenied},
			wantNotIs:     []error{ErrAuthentication},
			wantCode:      codeBudgetExceeded,
			wantGateway:   "budget_exceeded",
			wantRequestID: "req_abc123",
			check: func(t *testing.T, err error) {
				var budget *BudgetExceededError
				require.ErrorAs(t, err, &budget)
				require.Equal(t, "user", budget.BudgetScope)
				require.Equal(t, 3600, budget.RetryAfter)
				require.Equal(t, "alice", budget.EndUser)
				require.Equal(t, "budget-123", budget.EndUserBudget)
				require.Equal(t, http.StatusForbidden, budget.StatusCode)
				require.NotContains(t, err.Error(), "req_abc123")
				var auth *AuthenticationError
				require.False(t, errors.As(err, &auth))
			},
		},
		{
			name:        "403 budget_exceeded via body only",
			status:      http.StatusForbidden,
			header:      gatewayHeader("Otari-Budget-Scope", "organization", "Retry-After", "60"),
			body:        `{"detail":"Budget limit exceeded","code":"budget_exceeded"}`,
			wantIs:      []error{ErrBudgetExceeded, ErrPermissionDenied},
			wantNotIs:   []error{ErrAuthentication},
			wantCode:    codeBudgetExceeded,
			wantGateway: "budget_exceeded",
			check: func(t *testing.T, err error) {
				var budget *BudgetExceededError
				require.ErrorAs(t, err, &budget)
				require.Equal(t, "organization", budget.BudgetScope)
				require.Equal(t, 60, budget.RetryAfter)
				require.Empty(t, budget.EndUser)
			},
		},
		{
			name:          "403 budget_exceeded via Messages envelope",
			status:        http.StatusForbidden,
			header:        gatewayHeader("Otari-Budget-Scope", "api_token", "Otari-Request-ID", "req_msg"),
			body:          `{"type":"error","error":{"type":"permission_error","message":"Budget limit exceeded"},"code":"budget_exceeded"}`,
			wantIs:        []error{ErrBudgetExceeded, ErrPermissionDenied},
			wantNotIs:     []error{ErrAuthentication},
			wantCode:      codeBudgetExceeded,
			wantGateway:   "budget_exceeded",
			wantRequestID: "req_msg",
			check: func(t *testing.T, err error) {
				var budget *BudgetExceededError
				require.ErrorAs(t, err, &budget)
				require.Equal(t, "api_token", budget.BudgetScope)
			},
		},
		{
			name:        "403 model_not_allowed is permission denied",
			status:      http.StatusForbidden,
			header:      gatewayHeader("Otari-Error-Code", "model_not_allowed"),
			body:        `{"detail":"Model not allowed","code":"model_not_allowed"}`,
			wantIs:      []error{ErrPermissionDenied},
			wantNotIs:   []error{ErrAuthentication, ErrBudgetExceeded},
			wantCode:    codePermissionDenied,
			wantGateway: "model_not_allowed",
			check: func(t *testing.T, err error) {
				var denied *PermissionDeniedError
				require.ErrorAs(t, err, &denied)
			},
		},
		{
			name:        "403 guardrail_violation via detail object",
			status:      http.StatusForbidden,
			body:        `{"detail":{"code":"guardrail_violation","message":"blocked","guardrails":[]}}`,
			wantIs:      []error{ErrPermissionDenied},
			wantNotIs:   []error{ErrAuthentication},
			wantCode:    codePermissionDenied,
			wantGateway: "guardrail_violation",
		},
		{
			name:      "403 without code stays authentication",
			status:    http.StatusForbidden,
			body:      `{"detail":"Forbidden"}`,
			wantIs:    []error{ErrAuthentication},
			wantNotIs: []error{ErrPermissionDenied},
			wantCode:  codeAuthError,
		},
		{
			name:        "424 provider_not_configured",
			status:      http.StatusFailedDependency,
			header:      gatewayHeader("Otari-Error-Code", "provider_not_configured"),
			body:        `{"detail":"Provider not configured","code":"provider_not_configured"}`,
			wantIs:      []error{ErrProviderSetup},
			wantNotIs:   []error{ErrUpstreamProvider, ErrProvider},
			wantCode:    codeProviderSetup,
			wantGateway: "provider_not_configured",
			check: func(t *testing.T, err error) {
				var setup *ProviderSetupError
				require.ErrorAs(t, err, &setup)
			},
		},
		{
			name:        "424 provider_credential_rejected",
			status:      http.StatusFailedDependency,
			body:        `{"detail":"Credential rejected","code":"provider_credential_rejected"}`,
			wantIs:      []error{ErrProviderSetup},
			wantCode:    codeProviderSetup,
			wantGateway: "provider_credential_rejected",
		},
		{
			name:     "424 without code is provider setup",
			status:   http.StatusFailedDependency,
			body:     `{"detail":"Failed dependency"}`,
			wantIs:   []error{ErrProviderSetup},
			wantCode: codeProviderSetup,
		},
		{
			name:        "429 rate_limited with Retry-After",
			status:      http.StatusTooManyRequests,
			header:      gatewayHeader("Otari-Error-Code", "rate_limited", "Retry-After", "17"),
			body:        `{"detail":"Rate limited","code":"rate_limited"}`,
			wantIs:      []error{ErrRateLimit},
			wantCode:    codeRateLimit,
			wantGateway: "rate_limited",
			check: func(t *testing.T, err error) {
				var rl *RateLimitError
				require.ErrorAs(t, err, &rl)
				require.Equal(t, 17, rl.RetryAfter)
			},
		},
		{
			name:        "402 insufficient_funds",
			status:      http.StatusPaymentRequired,
			body:        `{"detail":"No funds","code":"insufficient_funds","billing_url":"https://example.com"}`,
			wantIs:      []error{ErrInsufficientFunds},
			wantCode:    codeInsufficientFunds,
			wantGateway: "insufficient_funds",
		},
		{
			name:        "400 invalid_model is model not found",
			status:      http.StatusBadRequest,
			body:        `{"detail":"Unknown model","code":"invalid_model"}`,
			wantIs:      []error{ErrModelNotFound},
			wantCode:    codeModelNotFound,
			wantGateway: "invalid_model",
		},
		{
			name:        "400 context_length_exceeded",
			status:      http.StatusBadRequest,
			body:        `{"detail":"Prompt too long","code":"context_length_exceeded"}`,
			wantIs:      []error{ErrContextLength},
			wantCode:    codeContextLength,
			wantGateway: "context_length_exceeded",
		},
		{
			name:     "504 HTML proxy page without headers",
			status:   http.StatusGatewayTimeout,
			body:     `<html><body><h1>504 Gateway Time-out</h1></body></html>`,
			wantIs:   []error{ErrTimeout},
			wantCode: codeTimeout,
		},
		{
			name:        "400 unknown code falls back by status",
			status:      http.StatusBadRequest,
			body:        `{"detail":"x","code":"future_thing"}`,
			wantIs:      []error{ErrProvider},
			wantCode:    codeProviderError,
			wantGateway: "future_thing",
			check: func(t *testing.T, err error) {
				var pe *ProviderError
				require.ErrorAs(t, err, &pe)
				require.Equal(t, http.StatusBadRequest, pe.StatusCode)
			},
		},
		{
			name:        "403 unknown code falls back to authentication",
			status:      http.StatusForbidden,
			body:        `{"detail":"x","code":"future_thing"}`,
			wantIs:      []error{ErrAuthentication},
			wantNotIs:   []error{ErrPermissionDenied},
			wantCode:    codeAuthError,
			wantGateway: "future_thing",
		},
		{
			name:        "422 validation without known code stays on status fallback",
			status:      http.StatusUnprocessableEntity,
			body:        `{"detail":[{"loc":["body","model"],"msg":"field required","type":"missing"}],"code":"invalid_request"}`,
			wantIs:      []error{ErrProvider},
			wantCode:    codeProviderError,
			wantGateway: "invalid_request",
		},
		{
			name:        "header wins over body",
			status:      http.StatusForbidden,
			header:      gatewayHeader("Otari-Error-Code", "model_not_allowed"),
			body:        `{"detail":"x","code":"budget_exceeded"}`,
			wantIs:      []error{ErrPermissionDenied},
			wantNotIs:   []error{ErrBudgetExceeded},
			wantCode:    codePermissionDenied,
			wantGateway: "model_not_allowed",
		},
		{
			name:        "header code is trimmed",
			status:      http.StatusForbidden,
			header:      gatewayHeader("Otari-Error-Code", "  user_blocked  "),
			wantIs:      []error{ErrPermissionDenied},
			wantCode:    codePermissionDenied,
			wantGateway: "user_blocked",
		},
		{
			name:        "malformed header code falls back to body code",
			status:      http.StatusForbidden,
			header:      gatewayHeader("Otari-Error-Code", "Budget-Exceeded!"),
			body:        `{"detail":"x","code":"model_not_allowed"}`,
			wantIs:      []error{ErrPermissionDenied},
			wantCode:    codePermissionDenied,
			wantGateway: "model_not_allowed",
		},
		{
			name:   "malformed code and request id are rejected",
			status: http.StatusForbidden,
			header: gatewayHeader(
				"Otari-Error-Code", "BUDGET EXCEEDED",
				"Otari-Request-ID", "req with spaces",
			),
			body:      `{"detail":"x","code":"` + strings.Repeat("a", 65) + `"}`,
			wantIs:    []error{ErrAuthentication},
			wantNotIs: []error{ErrBudgetExceeded, ErrPermissionDenied},
			wantCode:  codeAuthError,
		},
		{
			name:      "overlong request id is rejected",
			status:    http.StatusUnauthorized,
			header:    gatewayHeader("Otari-Request-ID", strings.Repeat("r", 129)),
			wantIs:    []error{ErrAuthentication},
			wantNotIs: []error{ErrPermissionDenied},
			wantCode:  codeAuthError,
		},
		{
			name:          "attempt id stays in message, request id does not",
			status:        http.StatusBadGateway,
			header:        gatewayHeader("Otari-Attempt-ID", "att_1", "Otari-Request-ID", "req_1"),
			body:          `{"detail":"upstream failed"}`,
			wantIs:        []error{ErrUpstreamProvider},
			wantCode:      codeUpstreamProvider,
			wantRequestID: "req_1",
			check: func(t *testing.T, err error) {
				require.Contains(t, err.Error(), "upstream failed (attempt_id=att_1)")
				require.NotContains(t, err.Error(), "req_1")
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			header := tc.header
			if header == nil {
				header = http.Header{}
			}
			err := mapHTTPError(tc.status, header, []byte(tc.body), "")
			require.Error(t, err)
			for _, target := range tc.wantIs {
				require.ErrorIs(t, err, target)
			}
			for _, target := range tc.wantNotIs {
				require.NotErrorIs(t, err, target)
			}

			base, ok := AsOtariError(err)
			require.True(t, ok)
			require.Equal(t, tc.wantCode, base.Code)
			require.Equal(t, tc.status, base.StatusCode)
			require.Equal(t, tc.wantGateway, base.GatewayCode)
			require.Equal(t, tc.wantRequestID, base.RequestID)

			if tc.check != nil {
				tc.check(t, err)
			}
		})
	}
}

func TestMapHTTPErrorBatchNotCompleteUnchanged(t *testing.T) {
	t.Parallel()

	err := mapHTTPError(http.StatusConflict, http.Header{}, []byte(`{"detail":"Batch is not complete","status":"in_progress"}`), "batch_1")

	require.ErrorIs(t, err, ErrBatchNotComplete)
	var bnc *BatchNotCompleteError
	require.ErrorAs(t, err, &bnc)
	require.Equal(t, "batch_1", bnc.BatchID)
	require.Equal(t, "in_progress", bnc.Status)
	require.Equal(t, codeBatchNotComplete, bnc.Code)
	require.Equal(t, http.StatusConflict, bnc.StatusCode)
	require.Empty(t, bnc.GatewayCode)
}

func TestAsOtariErrorNonOtari(t *testing.T) {
	t.Parallel()

	base, ok := AsOtariError(errors.New("plain"))
	require.False(t, ok)
	require.Nil(t, base)
}

func budgetExceededHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Otari-Error-Code", "budget_exceeded")
	w.Header().Set("Otari-Budget-Scope", "workspace")
	w.Header().Set("Retry-After", "120")
	w.Header().Set("Otari-Request-ID", "req_budget")
	w.WriteHeader(http.StatusForbidden)
	_, _ = io.WriteString(w, `{"detail":"Budget limit exceeded","code":"budget_exceeded"}`)
}

func requireBudgetExceeded(t *testing.T, err error) {
	t.Helper()
	require.ErrorIs(t, err, ErrBudgetExceeded)
	require.ErrorIs(t, err, ErrPermissionDenied)
	require.NotErrorIs(t, err, ErrAuthentication)
	var budget *BudgetExceededError
	require.ErrorAs(t, err, &budget)
	require.Equal(t, "workspace", budget.BudgetScope)
	require.Equal(t, 120, budget.RetryAfter)
	require.Equal(t, "req_budget", budget.RequestID)
	require.Equal(t, "budget_exceeded", budget.GatewayCode)
	require.Equal(t, http.StatusForbidden, budget.StatusCode)
}

func TestClientGatewayCodeBothAuthModes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		opts       []Option
		wantHeader string
		wantValue  string
	}{
		{
			name:       "platform mode",
			opts:       []Option{WithAPIKey("tk_platform"), WithPlatformMode()},
			wantHeader: "Authorization",
			wantValue:  "Bearer tk_platform",
		},
		{
			name:       "self-hosted otari key",
			opts:       []Option{WithOtariKey("sk_self")},
			wantHeader: "Otari-Key",
			wantValue:  "sk_self",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !strings.Contains(r.Header.Get(tc.wantHeader), tc.wantValue) {
					w.WriteHeader(http.StatusTeapot)
					return
				}
				budgetExceededHandler(w, r)
			}))
			t.Cleanup(srv.Close)

			client, err := New(append([]Option{WithBaseURL(srv.URL)}, tc.opts...)...)
			require.NoError(t, err)

			_, err = client.Completion(t.Context(), CompletionParams{
				Model:    "openai:gpt-4o-mini",
				Messages: []Message{{Role: RoleUser, Content: "hi"}},
			})
			requireBudgetExceeded(t, err)
		})
	}
}

func TestStreamingPreFirstChunkGatewayCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		stream func(*testing.T, *Client) error
	}{
		{
			name: "chat completion",
			stream: func(t *testing.T, c *Client) error {
				chunks, errs := c.CompletionStream(t.Context(), CompletionParams{Model: "m", Messages: []Message{{Role: RoleUser, Content: "hi"}}})
				for chunk := range chunks {
					t.Errorf("unexpected chunk: %+v", chunk)
				}
				return <-errs
			},
		},
		{
			name: "message",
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

			srv := httptest.NewServer(http.HandlerFunc(budgetExceededHandler))
			t.Cleanup(srv.Close)

			client, err := New(WithBaseURL(srv.URL), WithOtariKey("k"))
			require.NoError(t, err)

			requireBudgetExceeded(t, tc.stream(t, client))
		})
	}
}
