package otari

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStatusFallbackInvalidRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		status      int
		body        string
		wantInvalid bool
	}{
		{"400 unknown code", http.StatusBadRequest, `{"detail":"x","code":"future_thing"}`, true},
		{"400 no code", http.StatusBadRequest, `{"detail":"x"}`, true},
		{"422 no code", http.StatusUnprocessableEntity, `{"detail":"x"}`, true},
		{"418 no code", http.StatusTeapot, `{"detail":"x"}`, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := mapHTTPError(tc.status, http.Header{}, []byte(tc.body), "")

			var perr *ProviderError
			require.True(t, errors.As(err, &perr), "stays a *ProviderError for compatibility")
			require.Equal(t, tc.status, perr.StatusCode)
			require.ErrorIs(t, err, ErrProvider)
			require.Equal(t, tc.wantInvalid, errors.Is(err, ErrInvalidRequest))
		})
	}

	t.Run("known code still wins", func(t *testing.T) {
		t.Parallel()
		err := mapHTTPError(http.StatusBadRequest, http.Header{}, []byte(`{"detail":"x","code":"invalid_model"}`), "")
		require.ErrorIs(t, err, ErrModelNotFound)
		require.False(t, errors.Is(err, ErrInvalidRequest))
	})
}

func TestResponseMetadataRejectsMalformedRequestID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header string
		want   string
	}{
		{"valid", "req_abc-123", "req_abc-123"},
		{"spaces", "bad id with spaces", ""},
		{"too long", string(make([]byte, 129)), ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := http.Header{}
			h.Set("Otari-Request-ID", tc.header)
			require.Equal(t, tc.want, responseMetadata(h).RequestID)
		})
	}
}

func TestStreamErrorCarriesRequestID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		rid  string
		body string
		want string
	}{
		{"error frame", "req_stream_1", "data: {\"error\":{\"message\":\"boom\",\"code\":\"upstream_error\"}}\n\ndata: [DONE]\n\n", "req_stream_1"},
		{"truncation", "req_stream_2", "data: {\"id\":\"c1\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"Hel\"}}]}\n\n", "req_stream_2"},
		{"malformed id", "bad id", "data: {\"error\":{\"message\":\"boom\"}}\n\n", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				w.Header().Set("Otari-Request-ID", tc.rid)
				_, _ = io.WriteString(w, tc.body)
			}))
			t.Cleanup(srv.Close)
			client, err := New(WithBaseURL(srv.URL), WithOtariKey("k"))
			require.NoError(t, err)

			chunks, errs := client.CompletionStream(t.Context(), mockCompletionParams())
			for range chunks {
			}
			serr := <-errs
			require.ErrorIs(t, serr, ErrProvider)
			oe, ok := AsOtariError(serr)
			require.True(t, ok, fmt.Sprintf("%T", serr))
			require.Equal(t, tc.want, oe.RequestID)
		})
	}
}
