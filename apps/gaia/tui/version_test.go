package tui

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestVersionFromBuildInfo(t *testing.T) {
	const sym = "github.com/stain-win/gaia/apps/gaia/cmd."
	tests := []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		{
			name: "makefile form with single quotes and dirty suffix",
			info: &debug.BuildInfo{Settings: []debug.BuildSetting{{
				Key: "-ldflags",
				Value: "-X '" + sym + "version=v1.2.3-4-gabc1234-dirty' " +
					"-X '" + sym + "gitCommit=abc1234' -X '" + sym + "buildDate=2026-01-01T00:00:00Z'",
			}}},
			want: "v1.2.3-4-gabc1234-dirty",
		},
		{
			name: "goreleaser form unquoted",
			info: &debug.BuildInfo{Settings: []debug.BuildSetting{{
				Key:   "-ldflags",
				Value: "-s -w -X " + sym + "version=1.2.3 -X " + sym + "gitCommit=abc1234",
			}}},
			want: "1.2.3",
		},
		{
			name: "-X= form",
			info: &debug.BuildInfo{Settings: []debug.BuildSetting{{
				Key:   "-ldflags",
				Value: "-X=" + sym + "version=v9.9.9",
			}}},
			want: "v9.9.9",
		},
		{
			name: "ldflags without cmd.version falls back to main version",
			info: &debug.BuildInfo{
				Main:     debug.Module{Version: "v0.5.0"},
				Settings: []debug.BuildSetting{{Key: "-ldflags", Value: "-s -w -X main.other=1"}},
			},
			want: "v0.5.0",
		},
		{
			name: "devel main version gives dev",
			info: &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}},
			want: "dev",
		},
		{
			name: "empty main version gives dev",
			info: &debug.BuildInfo{},
			want: "dev",
		},
		{
			name: "nil settings",
			info: &debug.BuildInfo{Settings: nil},
			want: "dev",
		},
		{
			name: "nil info",
			info: nil,
			want: "dev",
		},
		{
			name: "empty value falls back",
			info: &debug.BuildInfo{Settings: []debug.BuildSetting{{
				Key:   "-ldflags",
				Value: "-X '" + sym + "version=' -X '" + sym + "gitCommit=abc'",
			}}},
			want: "dev",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := versionFromBuildInfo(tt.info)
			if got != tt.want {
				t.Fatalf("versionFromBuildInfo() = %q, want %q", got, tt.want)
			}
			if strings.ContainsAny(got, " \t\n'\"") || strings.Contains(got, "-X") || strings.Contains(got, "gitCommit") {
				t.Errorf("version %q leaked ldflags content", got)
			}
		})
	}
}

func TestVersionFormat(t *testing.T) {
	tests := []struct{ in, want string }{
		{"1.2.3", "v1.2.3"},
		{"v1.2.3", "v1.2.3"},
		{"dev", "dev"},
		{"abc1234", "abc1234"},
		{"", "dev"},
	}
	for _, tt := range tests {
		if got := formatVersion(tt.in); got != tt.want {
			t.Errorf("formatVersion(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestVersionDisplayNonEmpty(t *testing.T) {
	if displayVersion() == "" {
		t.Fatal("displayVersion() must never be empty")
	}
}
