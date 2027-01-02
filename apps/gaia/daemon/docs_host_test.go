package daemon

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const repoRoot = "../../.."

func readRepoFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(b)
}

// TestDocsHostDefault proves the compiled default, the GoReleaser default and
// the un-flagged build all name the same host (D-03), and that the default is
// itself a bare https origin.
func TestDocsHostDefault(t *testing.T) {
	if !regexp.MustCompile(`^https://[^/\s]+$`).MatchString(DefaultDocsHost) {
		t.Errorf("DefaultDocsHost %q is not an https origin with no path", DefaultDocsHost)
	}
	if !docsHostRE.MatchString(DefaultDocsHost) {
		t.Errorf("DefaultDocsHost %q does not match docsHostPattern", DefaultDocsHost)
	}
	if docsURLHost != DefaultDocsHost {
		t.Errorf("docsURLHost = %q in an un-flagged build, want DefaultDocsHost %q", docsURLHost, DefaultDocsHost)
	}

	goreleaser := readRepoFile(t, ".goreleaser.yaml")
	if n := strings.Count(goreleaser, "daemon.docsURLHost="); n != 1 {
		t.Fatalf(".goreleaser.yaml sets daemon.docsURLHost %d times, want exactly once", n)
	}
	m := regexp.MustCompile(`envOrDefault "DOCS_HOST" "([^"]*)"`).FindStringSubmatch(goreleaser)
	if m == nil {
		t.Fatal(`.goreleaser.yaml has no envOrDefault "DOCS_HOST" "<default>" ldflag`)
	}
	if m[1] != DefaultDocsHost {
		t.Errorf("GoReleaser default host %q != daemon.DefaultDocsHost %q", m[1], DefaultDocsHost)
	}
}

// TestDocsURLFor covers the default, an injected valid host, and injected
// hosts that are not bare https origins (the compiled default stands in).
func TestDocsURLFor(t *testing.T) {
	rows := []struct {
		name string
		host string
		want string
	}{
		{"default", DefaultDocsHost, DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"valid injected host", "https://docs.example.test", "https://docs.example.test/troubleshooting/cert.valid"},
		{"valid host with port", "https://docs.example.test:8443", "https://docs.example.test:8443/troubleshooting/cert.valid"},
		{"empty falls back", "", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"http refused", "http://docs.example.test", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"path refused", "https://docs.example.test/path", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"trailing slash refused", "https://docs.example.test/", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"userinfo refused", "https://user@docs.example.test", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"query refused", "https://docs.example.test?x=1", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"fragment refused", "https://docs.example.test#x", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"space refused", "https://docs.example.test x", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"newline refused", "https://docs.example.test\nx", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"quote refused", "https://docs.example.test'", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"command substitution refused", "https://a.test/$(touch PWNED)", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"leading dot refused", "https://.example.test", DefaultDocsHost + "/troubleshooting/cert.valid"},
		{"bad port refused", "https://docs.example.test:808080", DefaultDocsHost + "/troubleshooting/cert.valid"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if got := docsURLFor(row.host, CheckIDCertValid); got != row.want {
				t.Errorf("docsURLFor(%q) = %q, want %q", row.host, got, row.want)
			}
		})
	}
}

// TestDocsHostPatternMatchesBuildScripts keeps the expression the Makefile and
// the release workflow check in step with the one the binary checks.
func TestDocsHostPatternMatchesBuildScripts(t *testing.T) {
	makefile := readRepoFile(t, "Makefile")
	if want := strings.ReplaceAll(docsHostPattern, "$", "$$"); !strings.Contains(makefile, want) {
		t.Errorf("Makefile does not carry the docs host pattern %s", want)
	}
	release := readRepoFile(t, ".github/workflows/release.yml")
	if !strings.Contains(release, docsHostPattern) {
		t.Errorf("release.yml does not carry the docs host pattern %s", docsHostPattern)
	}
}

// TestDocsHost covers the host that text outside docs_url names: the built-in
// one, an injected valid one, and the default for one that is not a bare origin.
func TestDocsHost(t *testing.T) {
	saved := docsURLHost
	t.Cleanup(func() { docsURLHost = saved })

	for host, want := range map[string]string{
		DefaultDocsHost:               DefaultDocsHost,
		"https://docs.example.test":   "https://docs.example.test",
		"https://docs.example.test/x": DefaultDocsHost,
		"http://docs.example.test":    DefaultDocsHost,
	} {
		docsURLHost = host
		if got := DocsHost(); got != want {
			t.Errorf("DocsHost() with %q = %q, want %q", host, got, want)
		}
	}
}
