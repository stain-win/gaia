package tui

import (
	"runtime/debug"
	"strings"
	"sync"
	"unicode"
)

// versionSymbol is the linker symbol the build stamps the release version into
// (see the Makefile and .goreleaser.yaml). The tui package cannot import cmd,
// so the value is read back from the ldflags recorded in the binary.
const versionSymbol = "github.com/stain-win/gaia/apps/gaia/cmd.version="

// appVersion is the raw version token for this binary, computed once.
var appVersion = sync.OnceValue(func() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	return versionFromBuildInfo(info)
})

// versionFromBuildInfo extracts the version from the binary's build info. It
// prefers the ldflags-stamped cmd.version, then the module version, then "dev".
// Only the value token is ever returned, never the surrounding ldflags string,
// which can carry local paths.
func versionFromBuildInfo(info *debug.BuildInfo) string {
	if info == nil {
		return "dev"
	}
	for _, s := range info.Settings {
		if s.Key != "-ldflags" {
			continue
		}
		idx := strings.Index(s.Value, versionSymbol)
		if idx < 0 {
			continue
		}
		rest := s.Value[idx+len(versionSymbol):]
		end := strings.IndexFunc(rest, func(r rune) bool {
			return unicode.IsSpace(r) || r == '\'' || r == '"'
		})
		if end >= 0 {
			rest = rest[:end]
		}
		if rest != "" {
			return rest
		}
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	return "dev"
}

// formatVersion prefixes purely numeric-leading versions with "v"; "dev" and
// other non-numeric values are returned unchanged.
func formatVersion(raw string) string {
	if raw == "" {
		return "dev"
	}
	if raw[0] >= '0' && raw[0] <= '9' {
		return "v" + raw
	}
	return raw
}

// displayVersion returns the version as shown in the header and splash.
func displayVersion() string {
	return formatVersion(appVersion())
}
