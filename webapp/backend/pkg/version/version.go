package version

// VERSION is the app-global version string, which will be replaced with a
// new value during packaging
const VERSION = "0.11.0"

// BuildVersion is set with -ldflags -X for builds that aren't releases, e.g. "master#0e54f4f"
var BuildVersion string

func Display() string {
	if BuildVersion != "" {
		return BuildVersion
	}
	return VERSION
}
