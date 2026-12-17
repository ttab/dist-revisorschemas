package distrevisorschemas

import (
	"embed"
	"runtime/debug"
)

var version = "v0.0.0-dev"

func init() { //nolint:gochecknoinits // reads the version once from the build info
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}

	for _, m := range info.Deps {
		if m.Path != "github.com/ttab/dist-revisorschemas" {
			continue
		}

		version = m.Version

		break
	}
}

//go:embed *.json
var specifications embed.FS

func Version() string {
	return version
}

func Files() embed.FS {
	return specifications
}
