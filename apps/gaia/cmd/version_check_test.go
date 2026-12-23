package cmd

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"
	"time"

	"gopkg.in/yaml.v3"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		name string
		v1   string
		v2   string
		want int
	}{
		{name: "latest newer than current", v1: "1.2.3", v2: "1.2.4", want: -1},
		{name: "current equals latest", v1: "v1.2.3", v2: "1.2.3", want: 0},
		{name: "prerelease sorts before release", v1: "1.2.3-rc.1", v2: "1.2.3", want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := compareVersions(normalizeVersion(tt.v1), normalizeVersion(tt.v2)); got != tt.want {
				t.Fatalf("compareVersions(%q, %q) = %d, want %d", tt.v1, tt.v2, got, tt.want)
			}
		})
	}
}

func TestFindReleaseAssetMatchesSupportedPlatforms(t *testing.T) {
	release := &GitHubRelease{
		TagName: "v1.2.3",
		Assets: []GitHubAsset{
			{Name: "checksums.txt", BrowserDownloadURL: "https://example.test/checksums.txt"},
			{Name: "gaia_1.2.3_Linux_x86_64.tar.gz", BrowserDownloadURL: "https://example.test/linux-amd64.tar.gz"},
			{Name: "gaia_1.2.3_Linux_arm64.tar.gz", BrowserDownloadURL: "https://example.test/linux-arm64.tar.gz"},
			{Name: "gaia_1.2.3_Darwin_x86_64.tar.gz", BrowserDownloadURL: "https://example.test/darwin-amd64.tar.gz"},
			{Name: "gaia_1.2.3_Darwin_arm64.tar.gz", BrowserDownloadURL: "https://example.test/darwin-arm64.tar.gz"},
		},
	}

	tests := []struct {
		name    string
		goos    string
		goarch  string
		wantURL string
	}{
		{name: "linux amd64", goos: "linux", goarch: "amd64", wantURL: "https://example.test/linux-amd64.tar.gz"},
		{name: "linux arm64", goos: "linux", goarch: "arm64", wantURL: "https://example.test/linux-arm64.tar.gz"},
		{name: "darwin amd64", goos: "darwin", goarch: "amd64", wantURL: "https://example.test/darwin-amd64.tar.gz"},
		{name: "darwin arm64", goos: "darwin", goarch: "arm64", wantURL: "https://example.test/darwin-arm64.tar.gz"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			asset, err := findReleaseAsset(release, tt.goos, tt.goarch)
			if err != nil {
				t.Fatalf("findReleaseAsset returned error: %v", err)
			}
			if asset.BrowserDownloadURL != tt.wantURL {
				t.Fatalf("asset URL = %q, want %q", asset.BrowserDownloadURL, tt.wantURL)
			}
		})
	}
}

func TestFindReleaseAssetRejectsUnsupportedPlatform(t *testing.T) {
	release := &GitHubRelease{TagName: "v1.2.3"}

	_, err := findReleaseAsset(release, "freebsd", "amd64")
	if err == nil {
		t.Fatal("expected unsupported platform error")
	}
	if !strings.Contains(err.Error(), "manual update") {
		t.Fatalf("error = %q, want manual update guidance", err.Error())
	}
}

// goReleaserArchives returns the archive names GoReleaser gives a release,
// keyed by "goos/goarch", by rendering the name_template in .goreleaser.yaml
// for every platform the file builds.
func goReleaserArchives(t *testing.T, tag string) map[string]string {
	t.Helper()

	var cfg struct {
		ProjectName string `yaml:"project_name"`
		Builds      []struct {
			Goos   []string `yaml:"goos"`
			Goarch []string `yaml:"goarch"`
		} `yaml:"builds"`
		Archives []struct {
			NameTemplate    string `yaml:"name_template"`
			FormatOverrides []struct {
				Goos    string   `yaml:"goos"`
				Formats []string `yaml:"formats"`
			} `yaml:"format_overrides"`
		} `yaml:"archives"`
	}
	if err := yaml.Unmarshal(mustReadFile(t, filepath.Join("..", "..", "..", ".goreleaser.yaml")), &cfg); err != nil {
		t.Fatalf("parse .goreleaser.yaml: %v", err)
	}
	if len(cfg.Builds) != 1 || len(cfg.Archives) != 1 {
		t.Fatalf("got %d builds and %d archives in .goreleaser.yaml, want 1 of each", len(cfg.Builds), len(cfg.Archives))
	}

	// GoReleaser's "title" capitalizes the first letter of one-word names.
	title := func(s string) string { return strings.ToUpper(s[:1]) + s[1:] }
	tmpl, err := template.New("name").Funcs(template.FuncMap{"title": title}).Parse(cfg.Archives[0].NameTemplate)
	if err != nil {
		t.Fatalf("parse archive name_template: %v", err)
	}

	names := map[string]string{}
	for _, goos := range cfg.Builds[0].Goos {
		format := "tar.gz" // GoReleaser's default
		for _, o := range cfg.Archives[0].FormatOverrides {
			if o.Goos == goos && len(o.Formats) > 0 {
				format = o.Formats[0]
			}
		}
		for _, goarch := range cfg.Builds[0].Goarch {
			var name strings.Builder
			// GoReleaser's .Version is the tag without its leading "v".
			if err := tmpl.Execute(&name, map[string]string{
				"ProjectName": cfg.ProjectName, "Version": strings.TrimPrefix(tag, "v"), "Os": goos, "Arch": goarch, "Arm": "",
			}); err != nil {
				t.Fatalf("render archive name for %s/%s: %v", goos, goarch, err)
			}
			names[goos+"/"+goarch] = name.String() + "." + format
		}
	}
	return names
}

// TestReleaseArchiveNameMatchesGoReleaser fails when `gaia update` and
// .goreleaser.yaml stop agreeing on the archive names.
func TestReleaseArchiveNameMatchesGoReleaser(t *testing.T) {
	for _, tag := range []string{"v1.2.3", "v1.2.3-rc.4"} {
		for platform, want := range goReleaserArchives(t, tag) {
			goos, goarch, _ := strings.Cut(platform, "/")
			got, err := releaseArchiveName(tag, goos, goarch)
			if goos == "windows" {
				if err == nil {
					t.Errorf("%s %s: got %q, want an unsupported platform error", tag, platform, got)
				}
				continue
			}
			if err != nil {
				t.Errorf("%s %s: %v", tag, platform, err)
			} else if got != want {
				t.Errorf("%s %s: gaia update asks for %q, GoReleaser publishes %q", tag, platform, got, want)
			}
		}
	}
}

// TestReleaseArchiveNameMatchesPublishedRelease pins the names to the files
// that v0.0.1 has on GitHub.
func TestReleaseArchiveNameMatchesPublishedRelease(t *testing.T) {
	want := map[string]string{
		"linux/amd64":  "gaia_0.0.1_Linux_x86_64.tar.gz",
		"linux/arm64":  "gaia_0.0.1_Linux_arm64.tar.gz",
		"darwin/amd64": "gaia_0.0.1_Darwin_x86_64.tar.gz",
		"darwin/arm64": "gaia_0.0.1_Darwin_arm64.tar.gz",
	}
	for platform, name := range want {
		goos, goarch, _ := strings.Cut(platform, "/")
		got, err := releaseArchiveName("v0.0.1", goos, goarch)
		if err != nil || got != name {
			t.Errorf("%s: got %q, %v, want %q", platform, got, err, name)
		}
	}
}

func TestUpdateInstructionsNameTheReleaseArchive(t *testing.T) {
	release := &GitHubRelease{TagName: "v1.2.3"}
	for platform, archive := range goReleaserArchives(t, release.TagName) {
		goos, goarch, _ := strings.Cut(platform, "/")
		got := updateInstructions(release, goos, goarch)

		if goos == "windows" {
			if !strings.Contains(got, "gaia.exe") {
				t.Errorf("%s: no Windows steps in:\n%s", platform, got)
			}
			continue
		}
		fetch := map[string]string{"linux": "wget ", "darwin": "curl -LO "}[goos]
		for _, line := range []string{
			fetch + "https://github.com/stain-win/gaia/releases/download/v1.2.3/" + archive,
			"tar -xzf " + archive,
		} {
			if !strings.Contains(got, "\n"+line+"\n") {
				t.Errorf("%s: no line %q in:\n%s", platform, line, got)
			}
		}
	}

	if got := updateInstructions(release, "linux", "riscv64"); !strings.Contains(got, "releases/latest") {
		t.Errorf("unreleased platform: want the generic steps, got:\n%s", got)
	}
}

func TestInstallReleaseArchiveFailsChecksumMismatchBeforeReplacement(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "gaia_1.2.3_Linux_x86_64.tar.gz")
	writeGaiaArchive(t, archivePath, []byte("new-binary"))

	targetPath := filepath.Join(dir, "gaia")
	if err := os.WriteFile(targetPath, []byte("old-binary"), 0o755); err != nil {
		t.Fatalf("write target: %v", err)
	}

	err := installReleaseArchive(archivePath, []byte("0000000000000000000000000000000000000000000000000000000000000000  "+filepath.Base(archivePath)+"\n"), targetPath)
	if err == nil {
		t.Fatal("expected checksum mismatch error")
	}
	if !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("error = %q, want checksum failure", err.Error())
	}

	got, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if string(got) != "old-binary" {
		t.Fatalf("target was replaced despite checksum failure: %q", got)
	}
}

func TestInstallReleaseArchiveReplacesExecutableWith0755Mode(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "gaia_1.2.3_Darwin_arm64.tar.gz")
	writeGaiaArchive(t, archivePath, []byte("new-binary"))

	targetPath := filepath.Join(dir, "gaia")
	if err := os.WriteFile(targetPath, []byte("old-binary"), 0o644); err != nil {
		t.Fatalf("write target: %v", err)
	}

	sum := sha256.Sum256(mustReadFile(t, archivePath))
	checksums := []byte(fmt.Sprintf("%x  %s\n", sum, filepath.Base(archivePath)))

	if err := installReleaseArchive(archivePath, checksums, targetPath); err != nil {
		t.Fatalf("installReleaseArchive returned error: %v", err)
	}

	got, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if string(got) != "new-binary" {
		t.Fatalf("target content = %q, want new binary", got)
	}

	info, err := os.Stat(targetPath)
	if err != nil {
		t.Fatalf("stat target: %v", err)
	}
	if gotMode := info.Mode().Perm(); gotMode != 0o755 {
		t.Fatalf("target mode = %o, want 0755", gotMode)
	}
}

func writeGaiaArchive(t *testing.T, archivePath string, content []byte) {
	t.Helper()

	file, err := os.Create(archivePath)
	if err != nil {
		t.Fatalf("create archive: %v", err)
	}

	gzw := gzip.NewWriter(file)

	tw := tar.NewWriter(gzw)

	if err := tw.WriteHeader(&tar.Header{
		Name:    "gaia",
		Mode:    0o755,
		Size:    int64(len(content)),
		ModTime: time.Unix(0, 0),
	}); err != nil {
		t.Fatalf("write tar header: %v", err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatalf("write tar content: %v", err)
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar writer: %v", err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatalf("close gzip writer: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close archive: %v", err)
	}
}

func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}
