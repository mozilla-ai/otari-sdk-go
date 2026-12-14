package otari

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// NoTimeout turns a Timeouts field off. Set it on a per-call Timeouts (see
// ContextWithTimeouts) to drop a bound the client sets, or on the client to
// drop a default.
const NoTimeout time.Duration = -1

// defaultTimeout bounds non-streaming requests and stream headers when the
// SDK builds the HTTP client and nothing else is configured.
const defaultTimeout = 120 * time.Second

// Timeouts holds the SDK's timeout knobs. A zero field is unset: it inherits
// the value from the layer below (per-call over client over default).
// NoTimeout turns the knob off. Any other negative value is invalid.
//
// The context passed to each call is never overridden: it composes with these
// knobs, and whichever fires first wins.
type Timeouts struct {
	// Connect bounds establishing a new connection (TCP dial, and the TLS
	// handshake when set on the client). It applies only when the SDK builds
	// the HTTP client; it is ignored with WithHTTPClient.
	Connect time.Duration

	// Total bounds a non-streaming request from start until its response
	// body is fully read. It never bounds a stream body.
	Total time.Duration

	// StreamHeaders bounds a streaming request from start until the
	// response status and headers arrive. When unset it takes Total.
	StreamHeaders time.Duration

	// StreamIdle bounds the wait for the next bytes of a stream body.
	// Any bytes reset it, including gateway keepalive comments and
	// message pings, so set it above the gateway keepalive interval
	// (15 s by default); 30 s or more is recommended.
	StreamIdle time.Duration
}

// merge returns t with every non-zero field of o laid over it.
func (t Timeouts) merge(o Timeouts) Timeouts {
	if o.Connect != 0 {
		t.Connect = o.Connect
	}
	if o.Total != 0 {
		t.Total = o.Total
	}
	if o.StreamHeaders != 0 {
		t.StreamHeaders = o.StreamHeaders
	}
	if o.StreamIdle != 0 {
		t.StreamIdle = o.StreamIdle
	}
	return t
}

// validate reports a field that is negative but not NoTimeout.
func (t Timeouts) validate() error {
	for _, f := range []struct {
		name string
		d    time.Duration
	}{
		{"Connect", t.Connect},
		{"Total", t.Total},
		{"StreamHeaders", t.StreamHeaders},
		{"StreamIdle", t.StreamIdle},
	} {
		if f.d < 0 && f.d != NoTimeout {
			return fmt.Errorf("timeout %s must be positive or NoTimeout, got %v", f.name, f.d)
		}
	}
	return nil
}

// effective resolves the bounds to enforce: StreamHeaders falls back to
// Total, and NoTimeout or unset becomes zero (no bound).
func (t Timeouts) effective() Timeouts {
	if t.StreamHeaders == 0 {
		t.StreamHeaders = t.Total
	}
	off := func(d time.Duration) time.Duration {
		if d < 0 {
			return 0
		}
		return d
	}
	return Timeouts{
		Connect:       off(t.Connect),
		Total:         off(t.Total),
		StreamHeaders: off(t.StreamHeaders),
		StreamIdle:    off(t.StreamIdle),
	}
}

// timeoutsKey is the context key for per-call Timeouts.
type timeoutsKey struct{}

// ContextWithTimeouts returns a context carrying per-call Timeouts for any
// request made with it, including ControlPlane calls and its Raw client.
// Set fields override the client's field by field; unset fields inherit;
// NoTimeout turns a knob off for the call. Calling it on a context that
// already carries Timeouts lays t over them. An invalid value (negative but
// not NoTimeout) makes the call fail with ErrInvalidRequest.
func ContextWithTimeouts(ctx context.Context, t Timeouts) context.Context {
	if prev, ok := ctx.Value(timeoutsKey{}).(Timeouts); ok {
		t = prev.merge(t)
	}
	return context.WithValue(ctx, timeoutsKey{}, t)
}

// timeoutsFromContext returns the per-call Timeouts carried by ctx.
func timeoutsFromContext(ctx context.Context) Timeouts {
	t, _ := ctx.Value(timeoutsKey{}).(Timeouts)
	return t
}

// streamRequestKey marks a request context as a streaming request.
type streamRequestKey struct{}

// connectTimeoutKey carries the connect bound to the SDK-built dialer.
type connectTimeoutKey struct{}

// deadlineTransport enforces the SDK timeouts below the http.Client, so every
// request (hand-written, generated and ControlPlane Raw) gets the same bounds.
// It wraps the transport and never modifies it.
type deadlineTransport struct {
	base     http.RoundTripper
	defaults Timeouts
	// sdkDial is true when base is the SDK-built transport whose dialer
	// reads the connect bound from the request context.
	sdkDial bool
}

func (d *deadlineTransport) baseTransport() http.RoundTripper {
	if d.base != nil {
		return d.base
	}
	return http.DefaultTransport
}

// CloseIdleConnections forwards to the wrapped transport.
func (d *deadlineTransport) CloseIdleConnections() {
	type closeIdler interface{ CloseIdleConnections() }
	if ci, ok := d.baseTransport().(closeIdler); ok {
		ci.CloseIdleConnections()
	}
}

// RoundTrip applies the Total bound to a buffered request, and the
// StreamHeaders and StreamIdle bounds to a streaming one. When an SDK bound
// fires, the request fails with a *RequestTimeoutError, unless the caller's
// own context ended first.
func (d *deadlineTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	parent := req.Context()
	perCall := timeoutsFromContext(parent)
	if err := perCall.validate(); err != nil {
		return nil, newInvalidRequestError(providerName, err)
	}
	eff := d.defaults.merge(perCall).effective()

	ctx := parent
	if d.sdkDial && eff.Connect > 0 {
		ctx = context.WithValue(ctx, connectTimeoutKey{}, eff.Connect)
	}
	stream, _ := parent.Value(streamRequestKey{}).(bool)

	var cancel func()
	var headersTimer *time.Timer
	if stream {
		cctx, cancelCause := context.WithCancelCause(ctx)
		ctx, cancel = cctx, func() { cancelCause(context.Canceled) }
		if h := eff.StreamHeaders; h > 0 {
			headersTimer = time.AfterFunc(h, func() {
				cancelCause(&RequestTimeoutError{Phase: TimeoutPhaseHeaders, Timeout: h})
			})
		}
		body := &deadlineBody{parent: parent, ctx: cctx, cancel: cancel}
		if idle := eff.StreamIdle; idle > 0 {
			body.idle = time.AfterFunc(idle, func() {
				cancelCause(&RequestTimeoutError{Phase: TimeoutPhaseIdle, Timeout: idle})
			})
			body.idle.Stop()
			body.idleTimeout = idle
		}
		return d.roundTrip(req, eff, ctx, parent, headersTimer, body)
	}

	if t := eff.Total; t > 0 {
		ctx, cancel = context.WithTimeoutCause(ctx, t, &RequestTimeoutError{Phase: TimeoutPhaseTotal, Timeout: t})
	} else {
		ctx, cancel = context.WithCancel(ctx)
	}
	return d.roundTrip(req, eff, ctx, parent, nil, &deadlineBody{parent: parent, ctx: ctx, cancel: cancel})
}

func (d *deadlineTransport) roundTrip(
	req *http.Request,
	eff Timeouts,
	ctx, parent context.Context,
	headersTimer *time.Timer,
	body *deadlineBody,
) (*http.Response, error) {
	resp, err := d.baseTransport().RoundTrip(req.WithContext(ctx))
	if headersTimer != nil {
		headersTimer.Stop()
	}
	if err != nil {
		defer body.cancel()
		if rte := sdkTimeout(parent, ctx); rte != nil {
			return nil, rte
		}
		if d.sdkDial && parent.Err() == nil && isConnectTimeout(err) {
			return nil, &RequestTimeoutError{Phase: TimeoutPhaseConnect, Timeout: eff.Connect, cause: err}
		}
		return nil, err
	}
	body.rc = resp.Body
	resp.Body = body
	return resp, nil
}

// deadlineBody ties the request's SDK context to its response body: reads
// that fail because an SDK bound fired return the *RequestTimeoutError, and
// Close releases the context. When idle is set, it arms the idle timer for
// the duration of each Read.
type deadlineBody struct {
	rc          io.ReadCloser
	parent, ctx context.Context
	cancel      func()
	idle        *time.Timer
	idleTimeout time.Duration
	closeOnce   sync.Once
}

func (b *deadlineBody) Read(p []byte) (int, error) {
	if b.idle != nil {
		b.idle.Reset(b.idleTimeout)
	}
	n, err := b.rc.Read(p)
	if b.idle != nil {
		b.idle.Stop()
	}
	if err != nil {
		// Checked on io.EOF too, so a fired SDK bound is never a clean end.
		if rte := sdkTimeout(b.parent, b.ctx); rte != nil {
			return n, rte
		}
	}
	return n, err
}

func (b *deadlineBody) Close() error {
	err := b.rc.Close()
	b.closeOnce.Do(func() {
		if b.idle != nil {
			b.idle.Stop()
		}
		b.cancel()
	})
	return err
}

// sdkTimeout returns the *RequestTimeoutError that ended ctx, or nil when ctx
// is live, ended for another reason, or the parent (caller) context ended
// too: the caller's own cancellation or deadline always wins.
func sdkTimeout(parent, ctx context.Context) *RequestTimeoutError {
	if parent.Err() != nil || ctx.Err() == nil {
		return nil
	}
	var rte *RequestTimeoutError
	if errors.As(context.Cause(ctx), &rte) {
		return rte
	}
	return nil
}

// isConnectTimeout reports whether err is a dial or TLS handshake timeout.
func isConnectTimeout(err error) bool {
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == "dial" && opErr.Timeout() {
		return true
	}
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout() && strings.Contains(err.Error(), "TLS handshake timeout")
}

// classifyTimeout maps a transport error to a *RequestTimeoutError when it is
// a timeout the caller's context did not cause: an SDK bound, or a limit of
// the caller's own http.Client (whose duration the SDK does not know). phase
// is used when the error does not say which phase timed out. It returns nil
// when err should keep its existing wrapping, including whenever ctx ended,
// so context.Canceled and context.DeadlineExceeded from the caller stay
// distinguishable from SDK timeouts.
func classifyTimeout(ctx context.Context, err error, phase string) *RequestTimeoutError {
	if err == nil || ctx.Err() != nil {
		return nil
	}
	var rte *RequestTimeoutError
	if errors.As(err, &rte) {
		return rte
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		if isConnectTimeout(err) {
			phase = TimeoutPhaseConnect
		}
		return &RequestTimeoutError{Phase: phase, cause: err}
	}
	return nil
}

// sdkTransport returns the transport for an SDK-built client: a clone of
// http.DefaultTransport whose dialer honors the per-request connect bound.
// A client-level connect bound also caps the TLS handshake, so that clone is
// per client; otherwise one clone is shared. It returns nil when
// http.DefaultTransport has been replaced with another type, in which case
// the replacement is used as is and Connect does not apply.
func sdkTransport(connect time.Duration) (http.RoundTripper, bool) {
	var t *http.Transport
	if connect <= 0 {
		t = sharedSDKTransport()
	} else {
		t = newSDKTransport(connect)
	}
	if t == nil {
		return nil, false
	}
	return t, true
}

var sharedSDKTransport = sync.OnceValue(func() *http.Transport { return newSDKTransport(0) })

func newSDKTransport(connect time.Duration) *http.Transport {
	def, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil
	}
	t := def.Clone()
	// Matches http.DefaultTransport's dialer.
	dialer := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		d := *dialer
		if c, ok := ctx.Value(connectTimeoutKey{}).(time.Duration); ok && c > 0 {
			d.Timeout = c
		}
		return d.DialContext(ctx, network, addr)
	}
	if connect > 0 {
		t.TLSHandshakeTimeout = connect
	}
	return t
}
