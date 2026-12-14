package otari_test

// Tier 1 (mocked replay) conformance harness.
//
// The shared pack in ../conformance/pack is vendored byte for byte from the
// canonical copy (see ../conformance/pack/SOURCE and README.md there). TestMain
// starts the pack's stdlib replay server once per test binary; each case then
// drives the public otari API against http://127.0.0.1:N/__case/<id>@<run>
// and asserts the case's "expect" block. Cases listed in xfail.json are
// expected to fail; one that passes fails the run (strict xfail).
//
// This tier checks how the SDK parses and classifies fixed gateway bytes. It
// makes no claim about a live gateway or a clean install of the module.

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/mozilla-ai/otari-sdk-go/otari"
)

const (
	conformancePackDir = "../conformance/pack"
	conformanceXfail   = "xfail.json"
	callToken          = "{{call}}"
)

// replayServer is the replay server started by TestMain. err is set when the
// server could not start; skip says the failure is a local skip, not an error.
var replayServer struct {
	baseURL string
	err     error
	skip    bool
}

func TestMain(m *testing.M) {
	// The harness passes credentials and base URLs explicitly, so the
	// environment must not leak into any client this binary builds.
	for _, k := range []string{"OTARI_API_KEY", "OTARI_AI_TOKEN", "OTARI_API_BASE"} {
		_ = os.Unsetenv(k)
	}

	stop := startReplayServer()
	code := m.Run()
	stop()
	os.Exit(code)
}

// startReplayServer spawns the pack's replay server and reads its first
// stdout line. The server exits when its stdin closes, so it cannot outlive
// the test process. The returned func shuts it down.
func startReplayServer() func() {
	noop := func() {}
	python, err := exec.LookPath("python3")
	if err != nil {
		replayServer.err = fmt.Errorf("python3 not found on PATH: %w", err)
		replayServer.skip = os.Getenv("CI") != "true"
		return noop
	}

	cmd := exec.Command(python, "-I", filepath.Join(conformancePackDir, "replay_server.py"), "--exit-on-stdin-eof")
	cmd.Env = append(os.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		replayServer.err = err
		return noop
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		replayServer.err = err
		return noop
	}
	if err := cmd.Start(); err != nil {
		replayServer.err = fmt.Errorf("start replay server: %w", err)
		return noop
	}

	stop := func() {
		_ = stdin.Close()
		done := make(chan struct{})
		go func() { _ = cmd.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	}

	type line struct {
		s   string
		err error
	}
	lines := make(chan line, 1)
	go func() {
		s, err := bufio.NewReader(stdout).ReadString('\n')
		lines <- line{s, err}
		// Keep draining so the server never blocks on a full pipe.
		_, _ = io.Copy(io.Discard, stdout)
	}()

	select {
	case l := <-lines:
		if l.err != nil {
			replayServer.err = fmt.Errorf("read replay server banner: %w", l.err)
			stop()
			return noop
		}
		var banner struct {
			BaseURL         string `json:"base_url"`
			FixturesVersion int    `json:"fixtures_version"`
			ManifestSHA256  string `json:"manifest_sha256"`
		}
		if err := json.Unmarshal([]byte(l.s), &banner); err != nil || banner.BaseURL == "" {
			replayServer.err = fmt.Errorf("bad replay server banner %q: %v", l.s, err)
			stop()
			return noop
		}
		replayServer.baseURL = banner.BaseURL
	case <-time.After(10 * time.Second):
		replayServer.err = errors.New("replay server did not print its banner within 10s")
		stop()
		return noop
	}
	return stop
}

func requireReplayServer(t *testing.T) string {
	t.Helper()
	if replayServer.err != nil {
		if replayServer.skip {
			t.Skipf("conformance replay server unavailable (set CI=true to make this fatal): %v", replayServer.err)
		}
		t.Fatalf("conformance replay server unavailable: %v", replayServer.err)
	}
	return replayServer.baseURL
}

// --- Case model -------------------------------------------------------------

type conformanceCase struct {
	ID     string     `json:"id"`
	Stream bool       `json:"stream"`
	Call   caseCall   `json:"call"`
	Expect caseExpect `json:"expect"`
}

type caseCall struct {
	API        string      `json:"api"`
	Auth       string      `json:"auth"`
	Credential string      `json:"credential"`
	Input      string      `json:"input"`
	MaxRetries int         `json:"max_retries"`
	Model      string      `json:"model"`
	Stream     bool        `json:"stream"`
	Cancel     *caseCancel `json:"cancel"`
}

type caseCancel struct {
	AfterEvents int `json:"after_events"`
	DeadlineMs  int `json:"deadline_ms"`
	WithinMs    int `json:"within_ms"`
}

type caseExpect struct {
	Outcome                          string           `json:"outcome"`
	Text                             *string          `json:"text"`
	RequestID                        *string          `json:"request_id"`
	Error                            *caseError       `json:"error"`
	Stream                           *caseStream      `json:"stream"`
	AlsoAcceptable                   []map[string]any `json:"also_acceptable"`
	ClientReturnsWithinMs            int              `json:"client_returns_within_ms"`
	ServerObservesDisconnectWithinMs int              `json:"server_observes_disconnect_within_ms"`
}

type caseError struct {
	Kind        string  `json:"kind"`
	Status      *int    `json:"status"`
	Code        *string `json:"code"`
	RequestID   *string `json:"request_id"`
	RetryAfterS *int    `json:"retry_after_s"`
	BudgetScope *string `json:"budget_scope"`
	Provider    *string `json:"provider"`
}

type caseStream struct {
	Text     string          `json:"text"`
	Terminal *string         `json:"terminal"`
	Usage    json.RawMessage `json:"usage"`
}

type xfailEntry struct {
	Reason string `json:"reason"`
	Issue  string `json:"issue"`
}

func loadConformanceCases(t *testing.T) []conformanceCase {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(conformancePackDir, "cases", "*", "case.json"))
	require.NoError(t, err)
	require.NotEmpty(t, paths, "no conformance cases found under %s", conformancePackDir)
	sort.Strings(paths)

	cases := make([]conformanceCase, 0, len(paths))
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		require.NoError(t, err)
		var c conformanceCase
		require.NoError(t, json.Unmarshal(raw, &c), p)
		require.Equal(t, filepath.Base(filepath.Dir(p)), c.ID, "case id must match its directory: %s", p)
		cases = append(cases, c)
	}
	return cases
}

func loadXfail(t *testing.T) map[string]xfailEntry {
	t.Helper()
	raw, err := os.ReadFile(conformanceXfail)
	require.NoError(t, err)
	var entries map[string]xfailEntry
	require.NoError(t, json.Unmarshal(raw, &entries))
	for id, e := range entries {
		require.Contains(t, []string{"unsupported", "p0-pending"}, e.Reason, "xfail %s: bad reason", id)
		require.NotEmpty(t, e.Issue, "xfail %s: issue is required", id)
	}
	return entries
}

// --- Harness ----------------------------------------------------------------

func TestConformance(t *testing.T) {
	baseURL := requireReplayServer(t)
	cases := loadConformanceCases(t)
	xfail := loadXfail(t)

	known := map[string]bool{}
	for _, c := range cases {
		known[c.ID] = true
	}
	for id := range xfail {
		require.True(t, known[id], "xfail.json names unknown case %q", id)
	}

	for _, c := range cases {
		t.Run(c.ID, func(t *testing.T) {
			t.Parallel()
			replaySlots <- struct{}{}
			failures := runConformanceCase(t, baseURL, c)
			<-replaySlots
			entry, isXfail := xfail[c.ID]
			switch {
			case isXfail && len(failures) == 0:
				t.Errorf("xfail case passed (strict): remove %q from %s (reason %s, issue %s)",
					c.ID, conformanceXfail, entry.Reason, entry.Issue)
			case isXfail:
				t.Skipf("xfail (%s, %s):\n  %s", entry.Reason, entry.Issue, strings.Join(failures, "\n  "))
			case len(failures) > 0:
				t.Errorf("conformance case %s failed:\n  %s", c.ID, strings.Join(failures, "\n  "))
			}
		})
	}
}

// replaySlots bounds concurrent cases. The replay server is a stdlib
// ThreadingHTTPServer whose listen backlog is 5, so dialing all cases at once
// can be refused with a connection reset.
var replaySlots = make(chan struct{}, 4)

// callResult is what one public API call produced.
type callResult struct {
	err       error
	text      string
	requestID string // from the response-metadata API
	gotMeta   bool
	events    int    // stream events received
	usage     any    // usage as surfaced by the SDK, nil when none
	terminal  string // last terminal event type or finish_reason marker
	elapsed   time.Duration
}

func runConformanceCase(t *testing.T, baseURL string, c conformanceCase) []string {
	t.Helper()
	ns := c.ID + "@" + runToken(t)
	client, err := newConformanceClient(baseURL+"/__case/"+ns, c.Call)
	if err != nil {
		return []string{fmt.Sprintf("build client: %v", err)}
	}

	var failures []string
	switch {
	case c.Call.Cancel != nil:
		failures = runCancelCase(baseURL, ns, client, c)
	case c.ID == "rid.nonstream.ok":
		// Per-call request IDs: two calls in one namespace report _1 then _2.
		for call := 1; call <= 2; call++ {
			res := doConformanceCall(context.Background(), client, c.Call, 0)
			for _, f := range evaluate(c.Expect, res, call) {
				failures = append(failures, fmt.Sprintf("call %d: %s", call, f))
			}
		}
	default:
		res := doConformanceCall(context.Background(), client, c.Call, 0)
		failures = evaluateWithAllowances(t, c.Expect, res, 1)
	}

	if obs, err := fetchObserved(baseURL, ns, 0); err != nil {
		failures = append(failures, fmt.Sprintf("observed: %v", err))
	} else if len(obs.Mismatches) > 0 {
		failures = append(failures, fmt.Sprintf("request did not match the case (conformance_mismatch): %s", obs.Mismatches))
	}
	return failures
}

func runToken(t *testing.T) string {
	t.Helper()
	b := make([]byte, 6)
	_, err := rand.Read(b)
	require.NoError(t, err)
	return "go-" + hex.EncodeToString(b)
}

func newConformanceClient(baseURL string, call caseCall) (*otari.Client, error) {
	// The SDK does not retry, so call.max_retries (always 0) needs no option.
	opts := []otari.Option{otari.WithBaseURL(baseURL)}
	switch call.Auth {
	case "api_key":
		opts = append(opts, otari.WithOtariKey(call.Credential))
	case "platform":
		opts = append(opts, otari.WithPlatformMode(), otari.WithAPIKey(call.Credential))
	default:
		return nil, fmt.Errorf("unknown call.auth %q", call.Auth)
	}
	return otari.New(opts...)
}

// doConformanceCall makes call.api with call.stream and consumes the result.
// cancelAfter > 0 stops reading after that many events; the caller cancels.
func doConformanceCall(ctx context.Context, client *otari.Client, call caseCall, cancelAfter int) callResult {
	return doConformanceCallWithHook(ctx, client, call, cancelAfter, nil)
}

func doConformanceCallWithHook(ctx context.Context, client *otari.Client, call caseCall, cancelAfter int, onCancelPoint func()) callResult {
	start := time.Now()
	var res callResult
	switch {
	case call.API == "chat" && !call.Stream:
		out, meta, err := client.CompletionWithMetadata(ctx, chatParams(call))
		res.err, res.requestID, res.gotMeta = err, meta.RequestID, true
		if err == nil && len(out.Choices) > 0 {
			res.text, _ = out.Choices[0].Message.Content.(string)
		}
	case call.API == "messages" && !call.Stream:
		out, meta, err := client.MessageWithMetadata(ctx, messageParams(call))
		res.err, res.requestID, res.gotMeta = err, meta.RequestID, true
		res.text = messagesText(out)
	case call.API == "responses" && !call.Stream:
		out, meta, err := client.ResponseWithMetadata(ctx, otari.ResponseParams{Model: call.Model, Input: call.Input})
		res.err, res.requestID, res.gotMeta = err, meta.RequestID, true
		res.text, _ = out["output_text"].(string)
	case call.API == "chat":
		chunks, errs, meta := client.CompletionStreamWithMetadata(ctx, chatParams(call))
		lastFinish := ""
		for chunk := range chunks {
			res.events++
			for _, ch := range chunk.Choices {
				res.text += ch.Delta.Content
				if ch.FinishReason != "" {
					lastFinish = ch.FinishReason
				}
			}
			if chunk.Usage != nil {
				res.usage = map[string]any{
					"prompt_tokens":     chunk.Usage.PromptTokens,
					"completion_tokens": chunk.Usage.CompletionTokens,
					"total_tokens":      chunk.Usage.TotalTokens,
				}
			}
			if cancelAfter > 0 && res.events == cancelAfter {
				onCancelPoint()
				start = time.Now()
				drain(chunks)
				break
			}
		}
		if lastFinish != "" {
			res.terminal = "finish_reason:" + lastFinish
		}
		res.err = <-errs
		res.requestID, res.gotMeta = readMeta(meta)
	case call.API == "messages" || call.API == "responses":
		var events <-chan map[string]any
		var errs <-chan error
		var meta <-chan otari.ResponseMetadata
		if call.API == "messages" {
			events, errs, meta = client.MessageStreamWithMetadata(ctx, messageParams(call))
		} else {
			events, errs, meta = client.ResponseStreamWithMetadata(ctx, otari.ResponseParams{Model: call.Model, Input: call.Input})
		}
		for ev := range events {
			res.events++
			typ, _ := ev["type"].(string)
			switch typ {
			case "response.output_text.delta":
				d, _ := ev["delta"].(string)
				res.text += d
			case "content_block_delta":
				if d, ok := ev["delta"].(map[string]any); ok {
					s, _ := d["text"].(string)
					res.text += s
				}
			case "response.completed", "response.incomplete", "response.failed":
				res.terminal = typ
				if r, ok := ev["response"].(map[string]any); ok {
					res.usage = r["usage"]
				}
			case "message_delta":
				res.usage = ev["usage"]
			case "message_stop":
				res.terminal = typ
			}
			if cancelAfter > 0 && res.events == cancelAfter {
				onCancelPoint()
				start = time.Now()
				for range events {
				}
				break
			}
		}
		res.err = <-errs
		res.requestID, res.gotMeta = readMeta(meta)
	default:
		res.err = fmt.Errorf("harness: unknown call.api %q", call.API)
	}
	res.elapsed = time.Since(start)
	return res
}

func drain[T any](ch <-chan T) {
	for range ch {
	}
}

func readMeta(meta <-chan otari.ResponseMetadata) (string, bool) {
	m, ok := <-meta
	return m.RequestID, ok
}

func chatParams(call caseCall) otari.CompletionParams {
	return otari.CompletionParams{
		Model:    call.Model,
		Messages: []otari.Message{{Role: "user", Content: call.Input}},
	}
}

func messageParams(call caseCall) otari.MessageParams {
	return otari.MessageParams{
		Model:     call.Model,
		Messages:  []map[string]any{{"role": "user", "content": call.Input}},
		MaxTokens: 16,
	}
}

func messagesText(out map[string]any) string {
	blocks, _ := out["content"].([]any)
	var sb strings.Builder
	for _, b := range blocks {
		if m, ok := b.(map[string]any); ok {
			s, _ := m["text"].(string)
			sb.WriteString(s)
		}
	}
	return sb.String()
}

// --- Cancellation -----------------------------------------------------------

func runCancelCase(baseURL, ns string, client *otari.Client, c conformanceCase) []string {
	cc := c.Call.Cancel
	var res callResult
	switch {
	case cc.AfterEvents > 0:
		// Read the given number of events, then cancel ctx (the Go idiom).
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		res = doConformanceCallWithHook(ctx, client, c.Call, cc.AfterEvents, cancel)
	case cc.DeadlineMs > 0:
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cc.DeadlineMs)*time.Millisecond)
		defer cancel()
		res = doConformanceCall(ctx, client, c.Call, 0)
	default:
		return []string{"harness: cancel block has neither after_events nor deadline_ms"}
	}

	var failures []string
	within := time.Duration(cc.WithinMs) * time.Millisecond
	if c.Expect.ClientReturnsWithinMs > 0 {
		within = time.Duration(c.Expect.ClientReturnsWithinMs) * time.Millisecond
	}
	if res.elapsed > within {
		failures = append(failures, fmt.Sprintf("call returned after %s, want <= %s", res.elapsed, within))
	}

	outcomes := []string{c.Expect.Outcome}
	for _, alt := range c.Expect.AlsoAcceptable {
		if o, ok := alt["outcome"].(string); ok {
			outcomes = append(outcomes, o)
		}
	}
	got := classifyCancelOutcome(res.err)
	if !contains(outcomes, got) {
		failures = append(failures, fmt.Sprintf("outcome %s (err=%v), want one of %v", got, res.err, outcomes))
	}
	failures = append(failures, checkStr("request_id (metadata)", c.Expect.RequestID, res.requestID, 1)...)

	wait := c.Expect.ServerObservesDisconnectWithinMs
	obs, err := fetchObserved(baseURL, ns, wait)
	switch {
	case err != nil:
		failures = append(failures, fmt.Sprintf("observed: %v", err))
	case !obs.Disconnected:
		failures = append(failures, fmt.Sprintf("server did not observe a disconnect within %dms (completed=%d)", wait, obs.Completed))
	case obs.Completed != 0:
		failures = append(failures, fmt.Sprintf("server completed %d responses, want 0", obs.Completed))
	}
	return failures
}

func classifyCancelOutcome(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, otari.ErrTimeout):
		return "timeout"
	}
	if _, ok := otari.AsOtariError(err); ok {
		return "stream_error"
	}
	return "error"
}

type observed struct {
	Requests            int             `json:"requests"`
	RequestIDs          []string        `json:"request_ids"`
	Completed           int             `json:"completed"`
	Disconnected        bool            `json:"disconnected"`
	DisconnectedAfterMs *int            `json:"disconnected_after_ms"`
	Mismatches          json.RawMessage `json:"mismatches"`
}

var observedClient = &http.Client{Timeout: 10 * time.Second}

func fetchObserved(baseURL, ns string, waitMs int) (observed, error) {
	var obs observed
	url := baseURL + "/__control/observed/" + ns
	if waitMs > 0 {
		url += fmt.Sprintf("?wait_ms=%d", waitMs)
	}
	resp, err := observedClient.Get(url)
	if err != nil {
		return obs, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return obs, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(&obs); err != nil {
		return obs, err
	}
	if string(obs.Mismatches) == "[]" || string(obs.Mismatches) == "null" {
		obs.Mismatches = nil
	}
	return obs, nil
}

// --- Assertions -------------------------------------------------------------

// evaluateWithAllowances checks the primary expectation, then each documented
// also_acceptable alternative. An alternative that passes is logged.
func evaluateWithAllowances(t *testing.T, exp caseExpect, res callResult, call int) []string {
	t.Helper()
	failures := evaluate(exp, res, call)
	if len(failures) == 0 {
		return nil
	}
	for _, alt := range exp.AlsoAcceptable {
		altExp := exp
		if o, ok := alt["outcome"].(string); ok {
			altExp.Outcome = o
			if o == "stream_error" && altExp.Error == nil {
				altExp.Error = &caseError{Kind: "stream_error"}
			}
		}
		if k, ok := alt["error.kind"].(string); ok && exp.Error != nil {
			e := *exp.Error
			e.Kind = k
			altExp.Error = &e
		}
		if len(evaluate(altExp, res, call)) == 0 {
			t.Logf("passed under allowance %v (reason: %v)", alt, alt["reason"])
			return nil
		}
	}
	return failures
}

func evaluate(exp caseExpect, res callResult, call int) []string {
	var f []string
	add := func(format string, args ...any) { f = append(f, fmt.Sprintf(format, args...)) }

	switch exp.Outcome {
	case "ok":
		if res.err != nil {
			add("outcome: got error %v, want ok", res.err)
			break
		}
		if exp.Text != nil && res.text != *exp.Text {
			add("text: got %q, want %q", res.text, *exp.Text)
		}
		if exp.Stream != nil {
			f = append(f, checkStreamOK(exp.Stream, res)...)
		}
	case "http_error":
		if res.err == nil {
			add("outcome: got ok, want http_error")
			break
		}
		if res.events > 0 {
			add("http_error: %d stream events were yielded before the error", res.events)
		}
		f = append(f, checkError(exp.Error, res.err, call)...)
	case "stream_error", "stream_truncated":
		if res.err == nil {
			add("outcome: got ok (silent success), want %s", exp.Outcome)
			break
		}
		if errors.Is(res.err, context.Canceled) || errors.Is(res.err, context.DeadlineExceeded) {
			add("outcome: got context error %v, want %s", res.err, exp.Outcome)
		}
		if exp.Stream != nil && res.text != exp.Stream.Text {
			add("stream.text before the error: got %q, want %q", res.text, exp.Stream.Text)
		}
		f = append(f, checkError(exp.Error, res.err, call)...)
	default:
		add("harness: unsupported outcome %q", exp.Outcome)
	}

	if !res.gotMeta && exp.RequestID != nil {
		add("request_id: no response metadata was published")
	}
	f = append(f, checkStr("request_id (metadata)", exp.RequestID, res.requestID, call)...)
	return f
}

func checkStreamOK(exp *caseStream, res callResult) []string {
	var f []string
	if res.text != exp.Text {
		f = append(f, fmt.Sprintf("stream.text: got %q, want %q", res.text, exp.Text))
	}
	if exp.Terminal != nil {
		switch want := *exp.Terminal; want {
		case "[DONE]":
			// The Go chat stream does not surface [DONE]; a nil error after
			// the channel closed is the observable terminal.
		case "eof_after_finish_reason":
			if !strings.HasPrefix(res.terminal, "finish_reason:") {
				f = append(f, fmt.Sprintf("stream.terminal: no chunk carried a finish_reason (got %q)", res.terminal))
			}
		default:
			if res.terminal != want {
				f = append(f, fmt.Sprintf("stream.terminal: got %q, want %q", res.terminal, want))
			}
		}
	}
	if exp.Usage != nil {
		var want any
		_ = json.Unmarshal(exp.Usage, &want)
		got := normalizeJSON(res.usage)
		if !reflect.DeepEqual(got, want) {
			f = append(f, fmt.Sprintf("stream.usage: got %v, want %v", got, want))
		}
	}
	return f
}

func normalizeJSON(v any) any {
	if v == nil {
		return nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	_ = json.Unmarshal(raw, &out)
	return out
}

// checkError compares an error against expect.error using the kinds adapter
// and the fields OtariError exposes after item 1.
func checkError(exp *caseError, err error, call int) []string {
	if exp == nil {
		return nil
	}
	var f []string
	if msg := matchKind(exp.Kind, err); msg != "" {
		f = append(f, fmt.Sprintf("error.kind %s: %s (err=%T %v)", exp.Kind, msg, err, err))
	}

	base, ok := otari.AsOtariError(err)
	if !ok {
		if exp.Code != nil || exp.Status != nil || (exp.RequestID != nil && *exp.RequestID != "") {
			f = append(f, fmt.Sprintf("error is %T, not an otari error; cannot read status/code/request_id", err))
		}
		return f
	}
	if exp.Status != nil && base.StatusCode != *exp.Status {
		f = append(f, fmt.Sprintf("error.status: got %d, want %d", base.StatusCode, *exp.Status))
	}
	f = append(f, checkStr("error.code", exp.Code, base.GatewayCode, call)...)
	f = append(f, checkStr("error.request_id", exp.RequestID, base.RequestID, call)...)

	var budget *otari.BudgetExceededError
	var rate *otari.RateLimitError
	isBudget := errors.As(err, &budget)
	isRate := errors.As(err, &rate)

	if exp.RetryAfterS != nil || exp.Kind == "rate_limit" || exp.Kind == "budget_exceeded" {
		got := 0
		switch {
		case isBudget:
			got = budget.RetryAfter
		case isRate:
			got = rate.RetryAfter
		}
		want := 0
		if exp.RetryAfterS != nil {
			want = *exp.RetryAfterS
		}
		if got != want {
			f = append(f, fmt.Sprintf("error.retry_after_s: got %d, want %d", got, want))
		}
	}
	if exp.BudgetScope != nil || isBudget {
		got := ""
		if isBudget {
			got = budget.BudgetScope
		}
		f = append(f, checkStr("error.budget_scope", exp.BudgetScope, got, call)...)
	}
	// error.provider (provider_failure.provider) is not exposed on Go stream
	// errors: OtariError.Provider is the SDK name, not the upstream provider.
	return f
}

// kindSentinels is the adapter from kinds.json to the Go sentinel errors.
var kindSentinels = map[string][]error{
	"authentication":     {otari.ErrAuthentication},
	"budget_exceeded":    {otari.ErrBudgetExceeded, otari.ErrPermissionDenied},
	"permission_denied":  {otari.ErrPermissionDenied},
	"insufficient_funds": {otari.ErrInsufficientFunds},
	"provider_setup":     {otari.ErrProviderSetup},
	"rate_limit":         {otari.ErrRateLimit},
	"model_not_found":    {otari.ErrModelNotFound},
	"invalid_request":    {otari.ErrInvalidRequest},
	"context_length":     {otari.ErrContextLength},
	"provider_error":     {otari.ErrUpstreamProvider},
	"timeout":            {otari.ErrTimeout},
	"api_error":          {otari.ErrUpstreamProvider},
}

// exclusiveKinds must not match any other kind's first sentinel, so a coded
// refusal can never also look like an authentication failure.
var exclusiveSentinels = []error{
	otari.ErrAuthentication, otari.ErrPermissionDenied, otari.ErrInsufficientFunds,
	otari.ErrProviderSetup, otari.ErrRateLimit, otari.ErrModelNotFound,
	otari.ErrInvalidRequest, otari.ErrContextLength, otari.ErrTimeout,
}

func matchKind(kind string, err error) string {
	switch kind {
	case "stream_error":
		if _, ok := otari.AsOtariError(err); !ok {
			return "want a typed otari error"
		}
		return ""
	case "stream_truncated":
		return "" // any error; silent success is caught by the outcome check
	case "cancelled":
		if !errors.Is(err, context.Canceled) {
			return "want context.Canceled"
		}
		return ""
	}
	want, ok := kindSentinels[kind]
	if !ok {
		return "harness has no adapter for this kind"
	}
	for _, s := range want {
		if !errors.Is(err, s) {
			return fmt.Sprintf("errors.Is(err, %v) is false", s)
		}
	}
	for _, s := range exclusiveSentinels {
		if contains(want, s) {
			continue
		}
		if errors.Is(err, s) {
			return fmt.Sprintf("errors.Is(err, %v) is also true", s)
		}
	}
	return ""
}

// checkStr compares an optional expected string (null means absent, so "")
// with the SDK value, substituting {{call}}.
func checkStr(name string, want *string, got string, call int) []string {
	w := ""
	if want != nil {
		w = strings.ReplaceAll(*want, callToken, fmt.Sprint(call))
	}
	if got != w {
		return []string{fmt.Sprintf("%s: got %q, want %q", name, got, w)}
	}
	return nil
}

func contains[T comparable](xs []T, x T) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// --- Pack integrity ---------------------------------------------------------

// TestConformancePackIntegrity fails on any local edit to the vendored pack:
// a byte mismatch against MANIFEST.json, an unlisted or missing file, or a
// SOURCE that does not pin this MANIFEST.json. It needs no python3.
func TestConformancePackIntegrity(t *testing.T) {
	t.Parallel()

	manifestBytes, err := os.ReadFile(filepath.Join(conformancePackDir, "MANIFEST.json"))
	require.NoError(t, err)
	var manifest struct {
		FixturesVersion int               `json:"fixtures_version"`
		Files           map[string]string `json:"files"`
	}
	require.NoError(t, json.Unmarshal(manifestBytes, &manifest))
	require.NotEmpty(t, manifest.Files)

	onDisk := map[string]bool{}
	err = filepath.WalkDir(conformancePackDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(conformancePackDir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if d.Name() == "__pycache__" {
				return filepath.SkipDir
			}
			return nil
		}
		// Vendor-local files the manifest never covers (pack.py LOCAL_FILES).
		if rel == "SOURCE" || rel == "MANIFEST.json" || strings.HasSuffix(rel, ".pyc") {
			return nil
		}
		onDisk[rel] = true
		return nil
	})
	require.NoError(t, err)

	for rel := range onDisk {
		_, listed := manifest.Files[rel]
		require.True(t, listed, "file %s is not listed in MANIFEST.json (local edit?)", rel)
	}
	for rel, want := range manifest.Files {
		require.True(t, onDisk[rel], "MANIFEST.json lists %s but it is missing", rel)
		require.Equal(t, want, sha256File(t, filepath.Join(conformancePackDir, filepath.FromSlash(rel))),
			"sha256 mismatch for %s (the pack must stay byte-identical to the canonical copy)", rel)
	}

	source := readSource(t)
	for _, k := range []string{"canonical_repo", "canonical_commit", "manifest_sha256", "fixtures_version"} {
		require.NotEmpty(t, source[k], "SOURCE lacks %s", k)
	}
	require.Equal(t, "mozilla-ai/otari-sdk-python", source["canonical_repo"])
	require.Equal(t, sha256Bytes(manifestBytes), source["manifest_sha256"], "SOURCE manifest_sha256 does not match MANIFEST.json")
	require.Equal(t, fmt.Sprint(manifest.FixturesVersion), source["fixtures_version"], "SOURCE fixtures_version does not match MANIFEST.json")
	if source["canonical_commit"] == "scratch-unmerged" {
		t.Logf("pack vendored from an unmerged scratch copy; re-vendor from the canonical merge commit before merge")
	}
}

func readSource(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(conformancePackDir, "SOURCE"))
	require.NoError(t, err, "SOURCE missing (vendored copies must record canonical_commit and manifest_sha256)")
	out := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		require.True(t, ok, "SOURCE line %q is not key=value", line)
		out[k] = v
	}
	return out
}

func sha256File(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	return sha256Bytes(raw)
}

func sha256Bytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
