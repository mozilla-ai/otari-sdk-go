package otari_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/mozilla-ai/otari-sdk-go/otari"
)

// Integration tests for Idempotency-Key replay against a real gateway, a fake
// provider and a lossy proxy (the sdk-replay-fixture: a local gateway image
// with no egress). They skip unless the fixture's environment is exported:
//
//	eval "$(./fixture.sh env)"   # OTARI_FIXTURE_PROXY_URL, _GATEWAY_URL, _CONTROL_URL, _MASTER_KEY, _MODEL
//	go test ./otari/ -run TestIdempotencyReplayIntegration -v
//
// The SDK points at the lossy proxy. The test drops a response after the
// gateway has fully answered (so it has billed and stored it), then retries
// by hand with the same key, as a caller would. The SDK never retries.
//
// The subtests share the fixture's gate and drop counters, so they run
// sequentially and compare counter deltas.

type replayFixture struct {
	proxyURL, gatewayURL, controlURL, masterKey, model string
}

func loadReplayFixture(t *testing.T) replayFixture {
	t.Helper()
	f := replayFixture{
		proxyURL:   os.Getenv("OTARI_FIXTURE_PROXY_URL"),
		gatewayURL: os.Getenv("OTARI_FIXTURE_GATEWAY_URL"),
		controlURL: os.Getenv("OTARI_FIXTURE_CONTROL_URL"),
		masterKey:  os.Getenv("OTARI_FIXTURE_MASTER_KEY"),
		model:      os.Getenv("OTARI_FIXTURE_MODEL"),
	}
	if f.proxyURL == "" || f.gatewayURL == "" || f.controlURL == "" || f.masterKey == "" {
		t.Skip("replay fixture not running; export OTARI_FIXTURE_* (see the sdk-replay-fixture README)")
	}
	if f.model == "" {
		f.model = "fake:fake-model"
	}
	resp, err := http.Get(f.controlURL + "/state")
	if err != nil {
		t.Skipf("replay fixture control API unreachable: %v", err)
	}
	_ = resp.Body.Close()
	return f
}

func (f replayFixture) do(t *testing.T, method, url, bearer string, in, out any) {
	t.Helper()
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		require.NoError(t, err)
		body = bytes.NewReader(raw)
	}
	// Not t.Context(): cleanups (reopening the gate) call this after it ends.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Less(t, resp.StatusCode, 300, "%s %s: %s", method, url, raw)
	if out != nil {
		require.NoError(t, json.Unmarshal(raw, out))
	}
}

type fixtureDrop struct {
	Status         int            `json:"status"`
	Headers        map[string]any `json:"headers"`
	JSON           map[string]any `json:"json"`
	IdempotencyKey string         `json:"idempotencyKey"`
}

type fixtureState struct {
	ProviderHits  int           `json:"providerHits"`
	ProxyRequests int           `json:"proxyRequests"`
	Drops         []fixtureDrop `json:"drops"`
}

func (f replayFixture) state(t *testing.T) fixtureState {
	t.Helper()
	var s fixtureState
	f.do(t, http.MethodGet, f.controlURL+"/state", "", nil, &s)
	return s
}

func (f replayFixture) control(t *testing.T, path string, in any) {
	t.Helper()
	f.do(t, http.MethodPost, f.controlURL+path, "", in, nil)
}

// caller creates a fresh gateway user with an API key and returns the user ID
// and a client pointed at the lossy proxy with that key.
func (f replayFixture) caller(t *testing.T, label string) (string, *otari.Client) {
	t.Helper()
	userID := "go-sdk-" + label + "-" + randomHex(t, 6)
	var created struct {
		Key string `json:"key"`
	}
	f.do(t, http.MethodPost, f.gatewayURL+"/api/v1/keys", f.masterKey,
		map[string]any{"user_id": userID, "key_name": "go-sdk-idempotency"}, &created)
	require.NotEmpty(t, created.Key)
	c, err := otari.New(otari.WithBaseURL(f.proxyURL), otari.WithOtariKey(created.Key))
	require.NoError(t, err)
	return userID, c
}

func (f replayFixture) usageRows(t *testing.T, userID string) int {
	t.Helper()
	var rows []json.RawMessage
	f.do(t, http.MethodGet, f.gatewayURL+"/api/v1/users/"+userID+"/usage?limit=1000", f.masterKey, nil, &rows)
	return len(rows)
}

func (f replayFixture) spend(t *testing.T, userID string) float64 {
	t.Helper()
	var user struct {
		Spend float64 `json:"spend"`
	}
	f.do(t, http.MethodGet, f.gatewayURL+"/api/v1/users/"+userID, f.masterKey, nil, &user)
	return user.Spend
}

func randomHex(t *testing.T, n int) string {
	t.Helper()
	b := make([]byte, n)
	_, err := rand.Read(b)
	require.NoError(t, err)
	return hex.EncodeToString(b)
}

func newKey(t *testing.T) string { return "go-sdk-" + randomHex(t, 16) }

// replayResult is what one SDK call returned, in a protocol-neutral shape.
type replayResult struct {
	id   string
	body map[string]any // nil for chat, whose result is typed
	md   otari.ResponseMetadata
}

// replayProtocol drives one buffered SDK entry point.
type replayProtocol struct {
	name string
	call func(ctx context.Context, c *otari.Client, model, prompt string) (replayResult, error)
}

func replayProtocols() []replayProtocol {
	return []replayProtocol{
		{"chat", func(ctx context.Context, c *otari.Client, model, prompt string) (replayResult, error) {
			out, md, err := c.CompletionWithMetadata(ctx, otari.CompletionParams{
				Model: model, Messages: []otari.Message{{Role: "user", Content: prompt}},
			})
			if err != nil {
				return replayResult{md: md}, err
			}
			return replayResult{id: out.ID, md: md}, nil
		}},
		{"messages", func(ctx context.Context, c *otari.Client, model, prompt string) (replayResult, error) {
			out, md, err := c.MessageWithMetadata(ctx, otari.MessageParams{
				Model: model, MaxTokens: 32, Messages: []map[string]any{{"role": "user", "content": prompt}},
			})
			if err != nil {
				return replayResult{md: md}, err
			}
			id, _ := out["id"].(string)
			return replayResult{id: id, body: out, md: md}, nil
		}},
		{"responses", func(ctx context.Context, c *otari.Client, model, prompt string) (replayResult, error) {
			out, md, err := c.ResponseWithMetadata(ctx, otari.ResponseParams{Model: model, Input: prompt})
			if err != nil {
				return replayResult{md: md}, err
			}
			id, _ := out["id"].(string)
			return replayResult{id: id, body: out, md: md}, nil
		}},
	}
}

// retrySameKey resends the identical request with the same key, as a caller
// would, waiting out an in-flight 409 per its Retry-After.
func retrySameKey(t *testing.T, p replayProtocol, c *otari.Client, model, key string) replayResult {
	t.Helper()
	ctx := otari.ContextWithIdempotencyKey(t.Context(), key)
	for attempt := 0; attempt < 10; attempt++ {
		res, err := p.call(ctx, c, model, "say hi")
		var inFlight *otari.IdempotencyInFlightError
		if errors.As(err, &inFlight) {
			time.Sleep(time.Duration(inFlight.RetryAfter) * time.Second)
			continue
		}
		require.NoError(t, err)
		return res
	}
	t.Fatal("request still in flight after 10 retries")
	return replayResult{}
}

func headerString(h map[string]any, name string) string {
	v, _ := h[strings.ToLower(name)].(string)
	return v
}

func TestIdempotencyReplayIntegration(t *testing.T) {
	f := loadReplayFixture(t)
	const onePricedCall = 0.00005 // 10 input tokens at $1/M plus 20 output tokens at $2/M

	for _, p := range replayProtocols() {
		t.Run("A lost response replays/"+p.name, func(t *testing.T) {
			userID, c := f.caller(t, "a-"+p.name)
			key := newKey(t)

			// Warm a keep-alive connection, so the dropped request rides a
			// reused one: the case where net/http would resend by itself.
			_, err := c.ListModels(t.Context())
			require.NoError(t, err)

			s0 := f.state(t)
			f.control(t, "/drop-next", map[string]any{"count": 1})
			_, err = p.call(otari.ContextWithIdempotencyKey(t.Context(), key), c, f.model, "say hi")
			require.Error(t, err, "the dropped call must not succeed")
			require.ErrorIs(t, err, otari.ErrProvider, "a lost response is a transport error")
			require.NotErrorIs(t, err, otari.ErrTimeout, "a lost response is not a gateway 504")
			require.NotContains(t, err.Error(), key)

			s1 := f.state(t)
			require.Equal(t, 1, s1.ProxyRequests-s0.ProxyRequests, "the SDK sent the keyed request exactly once")
			require.Len(t, s1.Drops, len(s0.Drops)+1)
			dropped := s1.Drops[len(s1.Drops)-1]
			require.Equal(t, http.StatusOK, dropped.Status)
			require.Equal(t, key, dropped.IdempotencyKey)
			droppedReqID := headerString(dropped.Headers, "Otari-Request-ID")
			require.NotEmpty(t, droppedReqID)
			require.Equal(t, 1, s1.ProviderHits-s0.ProviderHits)

			for i := range 2 {
				res := retrySameKey(t, p, c, f.model, key)
				require.True(t, res.md.IdempotentReplayed,
					"replay %d: Otari-Idempotent-Replayed must be true (false means the gateway's idempotency is off)", i+1)
				require.Equal(t, droppedReqID, res.md.RequestID, "replay carries the original request ID")
				require.Equal(t, dropped.JSON["id"], res.id, "replay returns the original response id")
				require.NotNil(t, res.md.Cost)
				usage, _ := dropped.JSON["usage"].(map[string]any)
				require.Equal(t, usage["cost_usd"], res.md.Cost.CostUSD, "replay carries the original inline cost")
				if res.body != nil {
					require.Equal(t, dropped.JSON, res.body, "replay body equals the dropped body")
				}
			}

			s2 := f.state(t)
			require.Equal(t, 1, s2.ProviderHits-s0.ProviderHits, "one provider execution in total")
			require.Equal(t, 1, f.usageRows(t, userID), "one usage row in total")
			require.InDelta(t, onePricedCall, f.spend(t, userID), 1e-12, "billed exactly once")
			t.Logf("%s: providerHits +%d, proxyRequests +%d, usageRows %d, spend %.6f, request_id %s, id %v",
				p.name, s2.ProviderHits-s0.ProviderHits, s2.ProxyRequests-s0.ProxyRequests,
				f.usageRows(t, userID), f.spend(t, userID), droppedReqID, dropped.JSON["id"])
		})
	}

	for _, p := range replayProtocols() {
		t.Run("B in-flight 409/"+p.name, func(t *testing.T) {
			userID, c := f.caller(t, "b-"+p.name)
			key := newKey(t)
			ctx := otari.ContextWithIdempotencyKey(t.Context(), key)
			s0 := f.state(t)

			f.control(t, "/gate", map[string]any{"closed": true})
			t.Cleanup(func() { f.control(t, "/gate", map[string]any{"closed": false}) })

			type outcome struct {
				res replayResult
				err error
			}
			first := make(chan outcome, 1)
			go func() {
				res, err := p.call(ctx, c, f.model, "say hi")
				first <- outcome{res, err}
			}()
			require.Eventually(t, func() bool { return f.state(t).ProviderHits-s0.ProviderHits >= 1 },
				10*time.Second, 50*time.Millisecond)

			_, err := p.call(ctx, c, f.model, "say hi")
			require.ErrorIs(t, err, otari.ErrIdempotencyInFlight)
			require.NotErrorIs(t, err, otari.ErrBatchNotComplete)
			var inFlight *otari.IdempotencyInFlightError
			require.ErrorAs(t, err, &inFlight)
			require.Equal(t, 5, inFlight.RetryAfter)
			require.Equal(t, http.StatusConflict, inFlight.StatusCode)
			require.Equal(t, 1, f.state(t).ProviderHits-s0.ProviderHits)

			f.control(t, "/gate", map[string]any{"closed": false})
			got := <-first
			require.NoError(t, got.err)
			require.False(t, got.res.md.IdempotentReplayed)

			third, err := p.call(ctx, c, f.model, "say hi")
			require.NoError(t, err)
			require.True(t, third.md.IdempotentReplayed)
			require.Equal(t, got.res.id, third.id)
			require.Equal(t, got.res.md.RequestID, third.md.RequestID)

			require.Equal(t, 1, f.state(t).ProviderHits-s0.ProviderHits)
			require.Equal(t, 1, f.usageRows(t, userID))
		})
	}

	for _, p := range replayProtocols() {
		t.Run("C key reused with a different request/"+p.name, func(t *testing.T) {
			userID, c := f.caller(t, "c-"+p.name)
			ctx := otari.ContextWithIdempotencyKey(t.Context(), newKey(t))
			_, err := p.call(ctx, c, f.model, "say hi")
			require.NoError(t, err)

			s0 := f.state(t)
			_, err = p.call(ctx, c, f.model, "something else")
			require.ErrorIs(t, err, otari.ErrInvalidRequest)
			require.NotErrorIs(t, err, otari.ErrIdempotencyInFlight)
			oe, ok := otari.AsOtariError(err)
			require.True(t, ok)
			require.Equal(t, http.StatusUnprocessableEntity, oe.StatusCode)
			require.Equal(t, 0, f.state(t).ProviderHits-s0.ProviderHits)
			require.Equal(t, 1, f.usageRows(t, userID))
		})
	}

	for _, p := range replayProtocols() {
		t.Run("D unkeyed control executes twice/"+p.name, func(t *testing.T) {
			userID, c := f.caller(t, "d-"+p.name)
			s0 := f.state(t)
			a, err := p.call(t.Context(), c, f.model, "say hi")
			require.NoError(t, err)
			b, err := p.call(t.Context(), c, f.model, "say hi")
			require.NoError(t, err)
			require.NotEqual(t, a.id, b.id)
			require.False(t, a.md.IdempotentReplayed || b.md.IdempotentReplayed)
			require.Equal(t, 2, f.state(t).ProviderHits-s0.ProviderHits)
			require.Equal(t, 2, f.usageRows(t, userID))
		})
	}

	t.Run("E keyed streams never reach the proxy", func(t *testing.T) {
		_, c := f.caller(t, "e")
		ctx := otari.ContextWithIdempotencyKey(t.Context(), newKey(t))
		s0 := f.state(t)

		chunks, errs := c.CompletionStream(ctx, otari.CompletionParams{
			Model: f.model, Messages: []otari.Message{{Role: "user", Content: "say hi"}},
		})
		for range chunks { //nolint:revive // drain
		}
		require.ErrorIs(t, <-errs, otari.ErrInvalidRequest)

		events, errs2 := c.MessageStream(ctx, otari.MessageParams{
			Model: f.model, MaxTokens: 32, Messages: []map[string]any{{"role": "user", "content": "say hi"}},
		})
		for range events { //nolint:revive // drain
		}
		require.ErrorIs(t, <-errs2, otari.ErrInvalidRequest)

		revents, errs3 := c.ResponseStream(ctx, otari.ResponseParams{Model: f.model, Input: "say hi"})
		for range revents { //nolint:revive // drain
		}
		require.ErrorIs(t, <-errs3, otari.ErrInvalidRequest)

		s1 := f.state(t)
		require.Equal(t, 0, s1.ProxyRequests-s0.ProxyRequests, "a keyed stream must not open a connection")
		require.Equal(t, 0, s1.ProviderHits-s0.ProviderHits)
	})
}
