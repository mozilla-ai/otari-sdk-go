package otari

import (
	"runtime/debug"
	"strings"

	"github.com/mozilla-ai/otari-sdk-go/otari/client"
)

// SpecVersion is the gateway/spec version the generated core was built from,
// stamped into the core by the gateway codegen pipeline. It lets callers tell
// which gateway spec this SDK targets.
const SpecVersion = client.SpecVersion

var userAgent = sdkUserAgent(debug.ReadBuildInfo())

// Build metadata supplies the SDK's module version when the build uses a
// versioned module. Local checkouts and module replacements use the product alone.
func sdkUserAgent(info *debug.BuildInfo, ok bool) string {
	const product = "otari-go"
	const modulePath = "github.com/mozilla-ai/otari-sdk-go"

	if ok {
		for _, mod := range append([]*debug.Module{&info.Main}, info.Deps...) {
			if mod.Path == modulePath && mod.Replace == nil && strings.HasPrefix(mod.Version, "v") {
				return product + "/" + strings.TrimPrefix(mod.Version, "v")
			}
		}
	}
	return product
}
