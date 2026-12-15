package otari

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	authOriginHosted     = "dummy-hosted-token"
	authOriginSelfHosted = "dummy-self-hosted-key"
	authOriginStale      = "dummy-stale-hosted-token"
	authOriginAdmin      = "dummy-admin-key"
	authOriginEnvAdmin   = "dummy-env-admin-key"
	authOriginEnvMaster  = "dummy-env-master-key"
)

// Environment changes forbid parallel subtests. Clear every credential and origin
// input even when a case does not use it, so host configuration cannot affect it.
func authOriginEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"OTARI_API_KEY", "OTARI_AI_TOKEN", "OTARI_ADMIN_KEY", "OTARI_MASTER_KEY",
		"OTARI_API_BASE", "OTARI_MODEL", "OPENAI_API_KEY", "ANTHROPIC_API_KEY",
		"MISTRAL_API_KEY", "GEMINI_API_KEY", "GOOGLE_API_KEY",
	} {
		t.Setenv(key, "")
	}
}

type authOriginRecorder struct {
	mu       sync.Mutex
	requests []*http.Request
}

func (r *authOriginRecorder) record(req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.requests = append(r.requests, req.Clone(req.Context()))
}

func (r *authOriginRecorder) snapshot() []*http.Request {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]*http.Request(nil), r.requests...)
}

// RoundTrip deliberately has no network fallback, including for hosted origins.
func (r *authOriginRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	r.record(req)
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"object":"list","data":[]}`)),
		Request:    req,
	}, nil
}

// authOriginLoopbackOnly returns an HTTP client that refuses any non-loopback
// host before dialing, so a regression in origin resolution fails the test
// instead of sending dummy credentials to a hosted origin.
func authOriginLoopbackOnly() *http.Client {
	return &http.Client{Transport: authOriginLoopbackTransport{}}
}

type authOriginLoopbackTransport struct{}

func (authOriginLoopbackTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if ip := net.ParseIP(req.URL.Hostname()); ip == nil || !ip.IsLoopback() {
		return nil, fmt.Errorf("refusing non-loopback host in test")
	}
	return http.DefaultTransport.RoundTrip(req)
}

func authOriginGateway(t *testing.T, recorder *authOriginRecorder) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		recorder.record(req)
		w.Header().Set("Content-Type", "application/json")
		if req.URL.Path == "/api/v1/keys" {
			_, _ = io.WriteString(w, `[]`)
		} else {
			_, _ = io.WriteString(w, `{"object":"list","data":[]}`)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func authOriginHeaders(t *testing.T, req *http.Request, header, marker string) {
	t.Helper()
	// Boolean assertions avoid including even dummy auth-header values in output.
	require.True(t, len(req.Header.Values(header)) == 1, "expected one credential header")
	require.True(t, req.Header.Get(header) == "Bearer "+marker, "unexpected credential format or marker")
	otherHeader := map[string]string{"Authorization": "Otari-Key", "Otari-Key": "Authorization"}
	require.Zero(t, len(req.Header.Values(otherHeader[header])), "unexpected second auth header")
	for _, excluded := range []string{
		authOriginHosted, authOriginSelfHosted, authOriginStale,
		authOriginAdmin, authOriginEnvAdmin, authOriginEnvMaster,
	} {
		if excluded == marker {
			continue
		}
		for _, values := range req.Header {
			for _, value := range values {
				require.False(t, strings.Contains(value, excluded), "unselected credential appeared in a header")
			}
		}
	}
}

func TestAuthOrigin(t *testing.T) {
	cases := []struct {
		name string
		run  func(*testing.T)
	}{
		{"hosted_default", func(t *testing.T) {
			authOriginHostedRequest(t, "", "https://api.otari.ai")
		}},
		{"hosted_eu_override", func(t *testing.T) {
			t.Run("env", func(t *testing.T) {
				authOriginEnv(t)
				authOriginHostedRequest(t, "https://eu.api.otari.ai", "https://eu.api.otari.ai")
			})
			t.Run("explicit", func(t *testing.T) {
				authOriginEnv(t)
				authOriginHostedRequest(t, "", "https://eu.api.otari.ai", WithBaseURL("https://eu.api.otari.ai"))
			})
		}},
		{"explicit_origin_over_env", func(t *testing.T) {
			for _, platform := range []bool{false, true} {
				name := "self_hosted"
				if platform {
					name = "platform"
				}
				t.Run(name, func(t *testing.T) {
					authOriginEnv(t)
					t.Setenv("OTARI_AI_TOKEN", authOriginHosted)
					t.Setenv("OTARI_API_KEY", authOriginSelfHosted)
					envRequests := &authOriginRecorder{}
					envGateway := authOriginGateway(t, envRequests)
					t.Setenv("OTARI_API_BASE", envGateway.URL)
					recorder := &authOriginRecorder{}
					srv := authOriginGateway(t, recorder)
					opts := []Option{WithBaseURL(srv.URL), WithHTTPClient(authOriginLoopbackOnly())}
					header, marker := "Otari-Key", authOriginSelfHosted
					if platform {
						opts = append(opts, WithPlatformMode())
						header, marker = "Authorization", authOriginHosted
					}
					c, err := New(opts...)
					require.NoError(t, err)
					_, err = c.ListModels(t.Context())
					require.NoError(t, err)
					requests := recorder.snapshot()
					require.Equal(t, 1, len(requests), "expected one request")
					require.Equal(t, strings.TrimPrefix(srv.URL, "http://"), requests[0].Host)
					require.Zero(t, len(envRequests.snapshot()), "environment origin received a request")
					require.Equal(t, "/api/v1/models", requests[0].URL.Path)
					authOriginHeaders(t, requests[0], header, marker)
				})
			}
		}},
		{"explicit_self_hosted_with_stale_hosted_token", func(t *testing.T) {
			t.Setenv("OTARI_AI_TOKEN", authOriginStale)
			recorder := &authOriginRecorder{}
			srv := authOriginGateway(t, recorder)
			c, err := New(WithBaseURL(srv.URL), WithOtariKey(authOriginSelfHosted), WithHTTPClient(authOriginLoopbackOnly()))
			require.NoError(t, err)
			_, err = c.ListModels(t.Context())
			require.NoError(t, err)
			requests := recorder.snapshot()
			require.Equal(t, 1, len(requests), "expected one request")
			require.Equal(t, "/api/v1/models", requests[0].URL.Path)
			authOriginHeaders(t, requests[0], "Otari-Key", authOriginSelfHosted)
		}},
		{"mixed_env_credentials", func(t *testing.T) {
			t.Setenv("OTARI_AI_TOKEN", authOriginHosted)
			t.Setenv("OTARI_API_KEY", authOriginSelfHosted)
			recorder := &authOriginRecorder{}
			srv := authOriginGateway(t, recorder)
			t.Setenv("OTARI_API_BASE", srv.URL)
			// README and New select self-hosted auth when an env API key exists.
			c, err := New(WithHTTPClient(authOriginLoopbackOnly()))
			require.NoError(t, err)
			_, err = c.ListModels(t.Context())
			require.NoError(t, err)
			requests := recorder.snapshot()
			require.Equal(t, 1, len(requests), "expected one request")
			require.Equal(t, "/api/v1/models", requests[0].URL.Path)
			authOriginHeaders(t, requests[0], "Otari-Key", authOriginSelfHosted)
		}},
		{"admin_precedence", func(t *testing.T) {
			// Go has no admin/master env resolution or hosted management fallback:
			// ControlPlane requires an explicit key and creates fresh default headers.
			for _, mode := range []string{"env_only", "platform", "self_hosted"} {
				t.Run(mode, func(t *testing.T) {
					authOriginEnv(t)
					t.Setenv("OTARI_AI_TOKEN", authOriginHosted)
					t.Setenv("OTARI_API_KEY", authOriginSelfHosted)
					t.Setenv("OTARI_ADMIN_KEY", authOriginEnvAdmin)
					t.Setenv("OTARI_MASTER_KEY", authOriginEnvMaster)
					recorder := &authOriginRecorder{}
					srv := authOriginGateway(t, recorder)
					t.Setenv("OTARI_API_BASE", srv.URL)
					opts := []Option{WithHTTPClient(authOriginLoopbackOnly())}
					switch mode {
					case "platform":
						opts = append(opts, WithPlatformMode())
					case "self_hosted":
						opts = append(opts, WithOtariKey(authOriginSelfHosted))
					}
					c, err := New(opts...)
					require.NoError(t, err)
					_, _, err = c.ControlPlane(authOriginAdmin).Keys.List(t.Context(), nil, nil)
					require.NoError(t, err)
					requests := recorder.snapshot()
					require.Equal(t, 1, len(requests), "expected one request")
					require.Equal(t, "/api/v1/keys", requests[0].URL.Path)
					authOriginHeaders(t, requests[0], "Authorization", authOriginAdmin)
				})
			}
		}},
		{"wrong_origin_redirect_refused", authOriginRedirects},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			authOriginEnv(t)
			tc.run(t)
		})
	}
}

func authOriginHostedRequest(t *testing.T, base, wantOrigin string, extra ...Option) {
	t.Helper()
	t.Setenv("OTARI_AI_TOKEN", authOriginHosted)
	t.Setenv("OTARI_API_BASE", base)
	recorder := &authOriginRecorder{}
	c, err := New(append([]Option{WithPlatformMode(), WithHTTPClient(&http.Client{Transport: recorder})}, extra...)...)
	require.NoError(t, err)
	_, err = c.ListModels(t.Context())
	require.NoError(t, err)
	requests := recorder.snapshot()
	require.Equal(t, 1, len(requests), "expected one request")
	require.Equal(t, wantOrigin, requests[0].URL.Scheme+"://"+requests[0].URL.Host)
	require.Equal(t, "/api/v1/models", requests[0].URL.Path)
	authOriginHeaders(t, requests[0], "Authorization", authOriginHosted)
}

func authOriginRedirects(t *testing.T) {
	// redirect_test.go covers request implementations and custom clients. This
	// matrix adds credential selection and leak assertions for both auth modes.
	for _, mode := range []string{"platform", "self_hosted"} {
		t.Run(mode, func(t *testing.T) {
			for _, operation := range []string{"inference", "stream", "management"} {
				t.Run(operation, func(t *testing.T) {
					authOriginEnv(t)
					targetRequests, gatewayRequests := &authOriginRecorder{}, &authOriginRecorder{}
					target := authOriginGateway(t, targetRequests)
					gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
						gatewayRequests.record(req)
						http.Redirect(w, req, target.URL+req.URL.Path, http.StatusTemporaryRedirect)
					}))
					t.Cleanup(gateway.Close)
					opts := []Option{WithBaseURL(gateway.URL), WithHTTPClient(authOriginLoopbackOnly())}
					header, marker := "Otari-Key", authOriginSelfHosted
					if mode == "platform" {
						opts = append(opts, WithPlatformMode(), WithAPIKey(authOriginHosted))
						header, marker = "Authorization", authOriginHosted
					} else {
						opts = append(opts, WithOtariKey(authOriginSelfHosted))
					}
					c, err := New(opts...)
					require.NoError(t, err)
					switch operation {
					case "inference":
						_, err = c.Completion(t.Context(), mockCompletionParams())
					case "stream":
						chunks, errs := c.CompletionStream(t.Context(), mockCompletionParams())
						for range chunks {
						}
						err = <-errs
						_, open := <-errs
						require.False(t, open, "stream error channel must close")
					case "management":
						_, _, err = c.ControlPlane(authOriginAdmin).Keys.List(t.Context(), nil, nil)
						header, marker = "Authorization", authOriginAdmin
					}
					require.ErrorIs(t, err, ErrRedirect)
					requests := gatewayRequests.snapshot()
					require.Equal(t, 1, len(requests), "expected one request")
					authOriginHeaders(t, requests[0], header, marker)
					// Zero target requests proves no credential marker reached the attacker.
					require.Zero(t, len(targetRequests.snapshot()), "redirect target received a request")
				})
			}
		})
	}
}
