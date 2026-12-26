// Package version holds build metadata injected at link time.
package version

import "runtime/debug"

// These values are overridden with -ldflags "-X" by the release workflow.
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func init() {
	// `go install ...@vX.Y.Z` builds carry the module version.
	if Version != "dev" {
		return
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		Version = info.Main.Version
	}
}

// UserAgent returns the User-Agent sent with every request.
func UserAgent() string {
	return "hitechcloud-cli/" + Version
}
