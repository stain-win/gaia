package cmd

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sigstore/sigstore-go/pkg/bundle"
	"github.com/sigstore/sigstore-go/pkg/verify"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// serveRelease replaces the network with a map of address to body.
func serveRelease(t *testing.T, files map[string][]byte) {
	t.Helper()
	saved := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = saved })
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body, ok := files[r.URL.String()]
		code := http.StatusOK
		if !ok {
			code = http.StatusNotFound
		}
		return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(body)), Request: r}, nil
	})
}

func gaiaArchive(t *testing.T, header tar.Header, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	header.Size = int64(len(content))
	if err := tw.WriteHeader(&header); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// Whoever can replace the files of a release can also leave its signature out.
// The archive and checksums.txt agree here, and the install must still refuse.
func TestUpdateInstall_RefusesUnsignedRelease(t *testing.T) {
	name, err := releaseArchiveName("v9.9.9", runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Skipf("no release archive for this platform: %v", err)
	}
	const base = "https://github.com/stain-win/gaia/releases/download/v9.9.9/"
	archive := gaiaArchive(t, tar.Header{Name: "gaia", Mode: 0o755, Typeflag: tar.TypeReg}, "tampered binary")
	serveRelease(t, map[string][]byte{
		base + name:            archive,
		base + "checksums.txt": fmt.Appendf(nil, "%x  %s\n", sha256.Sum256(archive), name),
	})
	release := &GitHubRelease{TagName: "v9.9.9", Assets: []GitHubAsset{
		{Name: name, BrowserDownloadURL: base + name},
		{Name: "checksums.txt", BrowserDownloadURL: base + "checksums.txt"},
	}}

	installed := filepath.Join(t.TempDir(), "gaia")
	savedExecutable, savedVersion, savedYes, savedSkip := currentExecutable, version, updateYes, updateSkipSignature
	t.Cleanup(func() {
		currentExecutable, version, updateYes, updateSkipSignature = savedExecutable, savedVersion, savedYes, savedSkip
	})
	currentExecutable = func() (string, error) { return installed, nil }
	version, updateYes = "1.0.0", true

	for _, tc := range []struct {
		name    string
		skip    bool
		want    string
		wantErr string
	}{
		{name: "refused by default", want: "original", wantErr: "no signature"},
		{name: "installed with --skip-signature", skip: true, want: "tampered binary"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(installed, []byte("original"), 0o755); err != nil {
				t.Fatal(err)
			}
			updateSkipSignature = tc.skip
			err := runVersionInstall(release, "1.0.0", "9.9.9", -1)
			if tc.wantErr == "" && err != nil {
				t.Fatalf("runVersionInstall: %v", err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Errorf("runVersionInstall error = %v, want one containing %q", err, tc.wantErr)
			}
			got, readErr := os.ReadFile(installed)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if string(got) != tc.want {
				t.Errorf("installed binary = %q, want %q", got, tc.want)
			}
		})
	}
}

// The identity in the signature of the real v0.0.1 release is accepted for that
// tag and no other.
func TestSigstoreIdentity_PinnedToReleaseWorkflowAndTag(t *testing.T) {
	b, err := bundle.LoadJSONFromPath(filepath.Join("testdata", "checksums-v0.0.1.sigstore.json"))
	if err != nil {
		t.Fatalf("load the v0.0.1 bundle: %v", err)
	}
	content, err := b.VerificationContent()
	if err != nil {
		t.Fatal(err)
	}
	san := content.Certificate().URIs[0].String()

	accepts := func(tag, san string) bool {
		m, err := verify.NewSANMatcher(sigstoreExpectedSAN(tag), "")
		if err != nil {
			t.Fatal(err)
		}
		return m.SubjectAlternativeName == san
	}
	if !accepts("v0.0.1", san) {
		t.Errorf("identity %q of v0.0.1 is refused", san)
	}
	for _, other := range []string{
		"https://github.com/stain-win/gaia/.github/workflows/ci.yml@refs/tags/v0.0.1",
		"https://github.com/stain-win/gaia/.github/workflows/release.yml@refs/heads/main",
		"https://github.com/stain-win/gaia/.github/workflows/release.yml@refs/tags/v0.0.2",
	} {
		if accepts("v0.0.1", other) {
			t.Errorf("identity %q is accepted for v0.0.1", other)
		}
	}
}

func TestReleaseDownloads_StayOnGitHubOverHTTPS(t *testing.T) {
	for address, ok := range map[string]bool{
		"https://github.com/stain-win/gaia/releases/download/v1.0.0/checksums.txt": true,
		"https://api.github.com/repos/stain-win/gaia/releases/latest":              true,
		"https://release-assets.githubusercontent.com/x":                           true,
		"https://objects.githubusercontent.com/x":                                  true,
		"http://github.com/x":                          false,
		"https://example.test/x":                       false,
		"https://githubusercontent.com.example.test/x": false,
		"https://evilgithubusercontent.com/x":          false,
		"file:///etc/passwd":                           false,
	} {
		u, err := url.Parse(address)
		if err != nil {
			t.Fatal(err)
		}
		if err := checkReleaseURL(u); (err == nil) != ok {
			t.Errorf("checkReleaseURL(%s) = %v, want allowed %v", address, err, ok)
		}
	}

	saved := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = saved })
	var hosts []string
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		hosts = append(hosts, r.URL.Host)
		return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {"http://example.test/gaia"}},
			Body: http.NoBody, Request: r}, nil
	})
	if err := downloadFile(t.Context(), "https://github.com/x", filepath.Join(t.TempDir(), "x")); err == nil {
		t.Error("a redirect to another host over http was followed")
	}
	if len(hosts) != 1 {
		t.Errorf("requests went to %v, want github.com alone", hosts)
	}
}

func TestGetLatestRelease_RefusesUnexpectedTag(t *testing.T) {
	for tag, ok := range map[string]bool{
		"v0.0.2":            true,
		"v0.0.1-rc.17":      true,
		"0.0.2":             false,
		"v1.0.0; rm -rf ~":  false,
		"v1.0.0/../../etc":  false,
		"v1.0.0-$(id)":      false,
		"v1.0.0\nv2.0.0":    false,
		"../../../tmp/evil": false,
	} {
		body, err := json.Marshal(GitHubRelease{TagName: tag})
		if err != nil {
			t.Fatal(err)
		}
		serveRelease(t, map[string][]byte{githubReleasesAPI: body})
		if _, err := getLatestRelease(); (err == nil) != ok {
			t.Errorf("getLatestRelease with tag %q = %v, want accepted %v", tag, err, ok)
		}
	}
}

func TestExtractGaiaBinary_TakesOnlyRegularFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.tar.gz")
	link := gaiaArchive(t, tar.Header{Name: "gaia", Linkname: "/etc/passwd", Typeflag: tar.TypeSymlink}, "")
	if err := os.WriteFile(path, link, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := extractGaiaBinary(path, filepath.Join(dir, "out")); err == nil {
		t.Error("a symlink named gaia was accepted as the binary")
	}
	if err := copyLimited(io.Discard, strings.NewReader("12345"), 4); err == nil {
		t.Error("copyLimited accepted more than its limit")
	}
	if err := copyLimited(io.Discard, strings.NewReader("1234"), 4); err != nil {
		t.Errorf("copyLimited at its limit: %v", err)
	}
}
