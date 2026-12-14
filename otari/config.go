package otari

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// config holds the configuration for the otari client.
type config struct {
	// apiKey is the API key for authentication.
	apiKey string

	// baseURL is the base URL for the API.
	baseURL string

	// extra holds provider-specific configuration options.
	extra map[string]any

	// timeouts holds the client-level timeout knobs set by WithTimeout and
	// WithTimeouts. Unset fields fall back to defaultTimeout only when the
	// SDK builds the HTTP client.
	timeouts Timeouts

	// httpClient is a custom HTTP client. Access via httpClientValue() method which
	// handles lazy creation with the configured timeout if not explicitly set.
	httpClient     *http.Client
	httpClientOnce sync.Once
}

// Option is a function that modifies the config.
type Option func(*config) error

// newConfig creates a config with the given options applied.
func newConfig(opts ...Option) (*config, error) {
	cfg := &config{}

	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(cfg); err != nil {
			return nil, err
		}
	}

	return cfg, nil
}

// WithAPIKey sets the API key. Whitespace is automatically trimmed.
func WithAPIKey(key string) Option {
	return func(c *config) error {
		key = strings.TrimSpace(key)
		if key == "" {
			return fmt.Errorf("API key cannot be empty")
		}
		c.apiKey = key
		return nil
	}
}

// WithBaseURL sets the base URL.
func WithBaseURL(baseURL string) Option {
	return func(c *config) error {
		baseURL = strings.TrimSpace(baseURL)
		if baseURL == "" {
			return fmt.Errorf("base URL cannot be empty")
		}

		parsed, err := url.Parse(baseURL)
		if err != nil {
			return fmt.Errorf("invalid base URL: %w", err)
		}

		if parsed.Scheme == "" || parsed.Host == "" {
			return fmt.Errorf("base URL must have scheme and host")
		}

		c.baseURL = baseURL
		return nil
	}
}

// WithHTTPClient sets a custom HTTP client. The SDK uses a copy of it that
// refuses redirects (see ErrRedirect), so its CheckRedirect is not called.
// The client itself and its Transport are never modified.
//
// The client's own limits keep applying, including its Timeout, which in
// net/http also caps reading a stream body; use a client with Timeout 0 and
// the Timeouts knobs to bound streams by idle time instead. When the client's
// Timeout fires, the error is a *RequestTimeoutError whose Timeout is zero.
// The SDK's default timeout does not apply to a custom client: only knobs set
// with WithTimeout, WithTimeouts or ContextWithTimeouts are added on top, as
// tighter bounds. Timeouts.Connect is ignored.
func WithHTTPClient(client *http.Client) Option {
	return func(c *config) error {
		if client == nil {
			return fmt.Errorf("HTTP client cannot be nil")
		}
		c.httpClient = client
		return nil
	}
}

// WithTimeout bounds non-streaming requests (Timeouts.Total) and the wait for
// a stream's response headers (Timeouts.StreamHeaders) by d. It does not bound
// a stream body; see WithTimeouts for StreamIdle. The default, when the SDK
// builds the HTTP client, is 120 seconds.
func WithTimeout(d time.Duration) Option {
	return func(c *config) error {
		if d <= 0 {
			return fmt.Errorf("timeout must be positive, got %v", d)
		}
		c.timeouts.Total = d
		c.timeouts.StreamHeaders = d
		return nil
	}
}

// WithTimeouts sets the client-level timeout knobs. Fields are merged one by
// one over earlier options (such as WithTimeout): a zero field leaves the
// current value, NoTimeout turns the knob off. A negative value other than
// NoTimeout is an error. Per-call values set with ContextWithTimeouts
// override these field by field.
func WithTimeouts(t Timeouts) Option {
	return func(c *config) error {
		if err := t.validate(); err != nil {
			return err
		}
		c.timeouts = c.timeouts.merge(t)
		return nil
	}
}

// WithOtariKey sets the otari API key for non-platform mode authentication.
// The key is sent as a Bearer-formatted value in the Otari-Key header.
func WithOtariKey(key string) Option {
	return withExtra(extraKeyOtariKey, key)
}

// WithPlatformMode explicitly enables platform mode authentication.
// In platform mode, the token (from WithAPIKey or the OTARI_AI_TOKEN env var)
// is used as standard Bearer
// authentication, and the base URL defaults to the hosted gateway.
func WithPlatformMode() Option {
	return withExtra(extraKeyPlatformMode, true)
}

// withExtra sets extra provider-specific configuration.
func withExtra(key string, value any) Option {
	return func(c *config) error {
		key = strings.TrimSpace(key)
		if key == "" {
			return fmt.Errorf("extra key cannot be empty")
		}
		if c.extra == nil {
			c.extra = make(map[string]any)
		}
		c.extra[key] = value
		return nil
	}
}

// extraValue retrieves a provider-specific configuration value.
func (c *config) extraValue(key string) (any, bool) {
	if c.extra == nil {
		return nil, false
	}
	v, ok := c.extra[key]
	return v, ok
}

// httpClientValue returns the HTTP client the SDK sends with: a copy of the
// custom client, or one the SDK builds. Either way it refuses redirects, and
// its transport (wrapped, never modified) enforces the Timeouts knobs.
//
// The SDK-built client has no http.Client.Timeout: that field would also cap
// stream bodies. Total is enforced per request by the transport instead.
func (c *config) httpClientValue() *http.Client {
	c.httpClientOnce.Do(func() {
		var hc *http.Client
		dt := &deadlineTransport{defaults: c.timeouts}
		if c.httpClient != nil {
			custom := *c.httpClient
			hc = &custom
			dt.base = custom.Transport
		} else {
			hc = &http.Client{}
			// An unset StreamHeaders falls back to Total (see effective).
			dt.defaults = Timeouts{Total: defaultTimeout}.merge(c.timeouts)
			dt.base, dt.sdkDial = sdkTransport(dt.defaults.effective().Connect)
		}
		hc.Transport = dt
		hc.CheckRedirect = refuseRedirect
		c.httpClient = hc
	})
	return c.httpClient
}

// refuseRedirect is the http.Client.CheckRedirect of every client the SDK
// sends with. net/http drops Authorization when a redirect leaves the host,
// but it keeps Otari-Key and the request body, so following one would hand
// both to whatever address the response named.
func refuseRedirect(req *http.Request, _ []*http.Request) error {
	return fmt.Errorf(
		"%w to %s://%s; set the base URL to the address the gateway answers on",
		ErrRedirect, req.URL.Scheme, req.URL.Host,
	)
}

// resolveEnv returns the value of the specified environment variable,
// trimming whitespace. Returns empty string if the variable is not set or empty.
func resolveEnv(envVar string) string {
	if envVar == "" {
		return ""
	}
	return strings.TrimSpace(os.Getenv(envVar))
}

// resolvePlatformToken resolves the platform token from the OTARI_AI_TOKEN
// environment variable. Returns empty string if it is not set.
func resolvePlatformToken() string {
	return resolveEnv(envPlatformToken)
}

// resolveBaseURL resolves the base URL from config, environment variable, or default value.
func (c *config) resolveBaseURL(envVar, defaultVal string) (string, error) {
	baseURL := c.baseURL
	if baseURL == "" {
		baseURL = resolveEnv(envVar)
	}
	if baseURL == "" {
		baseURL = defaultVal
	}
	if baseURL == "" {
		return "", nil
	}

	baseURL = strings.TrimSpace(baseURL)

	parsed, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("invalid base URL %q: %w", baseURL, err)
	}

	if parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("base URL %q must have scheme and host", baseURL)
	}

	return baseURL, nil
}

// resolveAPIKey returns the API key from config if set, otherwise falls back
// to the specified environment variable.
func (c *config) resolveAPIKey(envVar string) string {
	if c.apiKey != "" {
		return c.apiKey
	}
	return os.Getenv(envVar)
}
