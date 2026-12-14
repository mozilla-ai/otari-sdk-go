package otari

import (
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSDKUserAgent(t *testing.T) {
	const modulePath = "github.com/mozilla-ai/otari-sdk-go"

	t.Run("dependency", func(t *testing.T) {
		info := &debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app", Version: "v1.0.0"},
			Deps: []*debug.Module{{Path: modulePath, Version: "v0.74.0"}},
		}
		require.Equal(t, "otari-go/0.74.0", sdkUserAgent(info, true))
	})

	t.Run("local checkout", func(t *testing.T) {
		info := &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "(devel)"}}
		require.Equal(t, "otari-go", sdkUserAgent(info, true))
	})

	t.Run("local replacement", func(t *testing.T) {
		info := &debug.BuildInfo{
			Deps: []*debug.Module{{
				Path: modulePath, Version: "v0.74.0",
				Replace: &debug.Module{Path: "../otari-sdk-go"},
			}},
		}
		require.Equal(t, "otari-go", sdkUserAgent(info, true))
	})

	t.Run("missing build metadata", func(t *testing.T) {
		require.Equal(t, "otari-go", sdkUserAgent(nil, false))
	})
}
