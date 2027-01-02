package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stain-win/gaia/libs/go/client"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// The URLs are written out here, not taken from startup.go, so a wrong one there
// fails.
const (
	marker = "s3cr3t-marker-value-6f1d"

	wantGuide       = "https://stain-win.github.io/integrations/go"
	wantCertValid   = "https://stain-win.github.io/troubleshooting/cert.valid"
	wantPermissions = "https://stain-win.github.io/troubleshooting/cert.permissions"
	wantLocked      = "https://stain-win.github.io/troubleshooting/database.unlocked"
	wantPolicy      = "https://stain-win.github.io/troubleshooting/policy.access"
	wantReachable   = "https://stain-win.github.io/troubleshooting/daemon.reachable"
)

// bundle writes a throwaway certificate and key as the three bundle files and
// returns the four variables. Nothing listens on the address.
func bundle(t *testing.T) map[string]string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "go-service"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	dir := t.TempDir()
	write := func(name string, data []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	return map[string]string{
		"GAIA_ADDRESS":     "127.0.0.1:1",
		"GAIA_CA_CERT":     write("ca.crt", certPEM),
		"GAIA_CLIENT_CERT": write("go-service.crt", certPEM),
		"GAIA_CLIENT_KEY":  write("go-service.key", keyPEM),
	}
}

func getenv(env map[string]string) func(string) string {
	return func(k string) string { return env[k] }
}

func config(env map[string]string) client.Config {
	return client.Config{
		Address:        env["GAIA_ADDRESS"],
		CACertFile:     env["GAIA_CA_CERT"],
		ClientCertFile: env["GAIA_CLIENT_CERT"],
		ClientKeyFile:  env["GAIA_CLIENT_KEY"],
	}
}

// returns is a fetch that hands back a fixed answer.
func returns(value string, err error) func(client.Config) (string, error) {
	return func(client.Config) (string, error) { return value, err }
}

// mustNotFetch fails the test when the daemon would have been contacted.
func mustNotFetch(t *testing.T) func(client.Config) (string, error) {
	return func(client.Config) (string, error) {
		t.Error("the daemon was contacted")
		return "", errors.New("unexpected fetch")
	}
}

func remove(t *testing.T, path string) {
	t.Helper()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
}

// failure runs loadSecret, requires it to fail, and checks the shape every
// startup message has: one line with a cause, a fix and a URL.
func failure(t *testing.T, env map[string]string, fetch func(client.Config) (string, error), url string, want ...string) string {
	t.Helper()
	value, err := loadSecret(getenv(env), fetch)
	if err == nil {
		t.Fatal("loadSecret succeeded, want an error")
	}
	if value != "" {
		t.Error("loadSecret returned a value together with an error")
	}
	msg := err.Error()
	if !strings.HasPrefix(msg, "cannot read production/database_url: ") {
		t.Errorf("message does not say what could not be read: %q", msg)
	}
	if !strings.Contains(msg, ". Fix: ") || !strings.HasSuffix(msg, ". See "+url) {
		t.Errorf("message lacks a fix or does not end with %q: %q", url, msg)
	}
	if strings.ContainsAny(msg, "\r\n") {
		t.Errorf("message is more than one line: %q", msg)
	}
	for _, w := range want {
		if !strings.Contains(msg, w) {
			t.Errorf("message lacks %q: %q", w, msg)
		}
	}
	return msg
}

func TestLoadSecretUnsetVariable(t *testing.T) {
	for _, name := range []string{"GAIA_ADDRESS", "GAIA_CA_CERT", "GAIA_CLIENT_CERT", "GAIA_CLIENT_KEY"} {
		t.Run(name, func(t *testing.T) {
			// No bundle file exists, so opening one first would report a file.
			missing := filepath.Join(t.TempDir(), "none")
			env := map[string]string{
				"GAIA_ADDRESS": "daemon:50051", "GAIA_CA_CERT": missing,
				"GAIA_CLIENT_CERT": missing, "GAIA_CLIENT_KEY": missing,
			}
			delete(env, name)
			failure(t, env, mustNotFetch(t), wantGuide, name+" is not set")
		})
	}
}

func TestLoadSecretMissingBundleFile(t *testing.T) {
	for _, name := range []string{"GAIA_CA_CERT", "GAIA_CLIENT_CERT", "GAIA_CLIENT_KEY"} {
		t.Run(name, func(t *testing.T) {
			env := bundle(t)
			remove(t, env[name])
			failure(t, env, mustNotFetch(t), wantCertValid, name, env[name], "does not exist")
		})
	}
}

// A path that cannot be opened for another reason is still a file problem, not
// an unreachable daemon.
func TestLoadSecretBundlePathThroughAFile(t *testing.T) {
	env := bundle(t)
	env["GAIA_CLIENT_CERT"] = filepath.Join(env["GAIA_CA_CERT"], "go-service.crt")
	failure(t, env, mustNotFetch(t), wantCertValid, "GAIA_CLIENT_CERT cannot be opened", env["GAIA_CLIENT_CERT"])
}

// The client's own error for these is neither a file error nor a gRPC status, so
// without the check they read as a daemon that cannot be reached.
func TestLoadSecretUnusableBundle(t *testing.T) {
	junk := []byte("s3cr3t-marker-value-6f1d is not a certificate\n")
	for _, tc := range []struct {
		name, variable string
		content        func(t *testing.T) []byte
		want           []string
	}{
		{"junk CA", "GAIA_CA_CERT", func(*testing.T) []byte { return junk },
			[]string{"GAIA_CA_CERT names ", "is not a PEM certificate"}},
		{"junk certificate", "GAIA_CLIENT_CERT", func(*testing.T) []byte { return junk },
			[]string{"GAIA_CLIENT_CERT names ", "is not a PEM certificate"}},
		{"junk key", "GAIA_CLIENT_KEY", func(*testing.T) []byte { return junk },
			[]string{"the client certificate and key do not load"}},
		{"key of another certificate", "GAIA_CLIENT_KEY", func(t *testing.T) []byte {
			data, err := os.ReadFile(bundle(t)["GAIA_CLIENT_KEY"])
			if err != nil {
				t.Fatal(err)
			}
			return data
		}, []string{"the client certificate and key do not load", "private key does not match public key"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := bundle(t)
			content := tc.content(t)
			if err := os.WriteFile(env[tc.variable], content, 0o600); err != nil {
				t.Fatal(err)
			}
			msg := failure(t, env, mustNotFetch(t), wantCertValid, tc.want...)
			// Nothing of a bundle file, key material included, is ever shown.
			for _, line := range strings.Split(string(content), "\n") {
				if line != "" && !strings.HasPrefix(line, "-----") && strings.Contains(msg, line) {
					t.Errorf("message holds a line of the file: %q", msg)
				}
			}
			if strings.Contains(msg, marker) {
				t.Errorf("message holds the content of the file: %q", msg)
			}
		})
	}
}

func TestLoadSecretFileOrder(t *testing.T) {
	env := bundle(t)
	remove(t, env["GAIA_CLIENT_CERT"])
	remove(t, env["GAIA_CLIENT_KEY"])
	failure(t, env, mustNotFetch(t), wantCertValid, "GAIA_CLIENT_CERT")

	remove(t, env["GAIA_CA_CERT"])
	failure(t, env, mustNotFetch(t), wantCertValid, "GAIA_CA_CERT")
}

func skipAsRoot(t *testing.T) {
	t.Helper()
	if os.Getuid() == 0 {
		t.Skip("root opens a file of any mode")
	}
}

func TestLoadSecretUnreadableFile(t *testing.T) {
	skipAsRoot(t)
	env := bundle(t)
	if err := os.Chmod(env["GAIA_CLIENT_KEY"], 0); err != nil {
		t.Fatal(err)
	}
	msg := failure(t, env, mustNotFetch(t), wantPermissions,
		"GAIA_CLIENT_KEY", env["GAIA_CLIENT_KEY"], "permission denied",
		"the user that registered the client", "mode 0600")
	for _, forbidden := range []string{"0644", "0666", "0777", "sudo", "root", "--unsafe"} {
		if strings.Contains(msg, forbidden) {
			t.Errorf("fix must not suggest %q: %q", forbidden, msg)
		}
	}
}

// daemonErrors are what a fetch can fail with, wrapped as the client wraps them.
var daemonErrors = []struct {
	name string
	err  error
	url  string
	want string
}{
	{"locked", status.Error(codes.FailedPrecondition, "daemon is locked"), wantLocked, "the Gaia daemon is locked"},
	{"policy", status.Error(codes.PermissionDenied, "permission denied"), wantPolicy, "policy"},
	// The daemon's own words for these two (apps/gaia/daemon/revocation.go). It
	// sends both with the status code of a policy refusal.
	{"revoked", status.Error(codes.PermissionDenied, "client has been revoked"), wantCertValid,
		"client has been revoked. Fix: ask the operator, who may have revoked it on purpose"},
	{"unregistered", status.Error(codes.PermissionDenied, "client is not registered"), wantCertValid,
		"client is not registered. Fix: register it with `gaia clients register go-service`"},
	{"unavailable", status.Error(codes.Unavailable, "connection refused"), wantReachable, "cannot reach the Gaia daemon"},
	{"grpc deadline", status.Error(codes.DeadlineExceeded, "context deadline exceeded"), wantReachable, "cannot reach the Gaia daemon"},
	{"context deadline", context.DeadlineExceeded, wantReachable, "cannot reach the Gaia daemon"},
	{"other", errors.New("handshake failure\nsecond line"), wantReachable, "handshake failure second line"},
	{"not found", status.Error(codes.NotFound, "secret not found"), wantGuide, "no such secret"},
}

func wrapped(err error) error {
	return fmt.Errorf("failed to verify connection to Gaia daemon: %w", err)
}

func TestLoadSecretDaemonErrors(t *testing.T) {
	for _, tc := range daemonErrors {
		t.Run(tc.name, func(t *testing.T) {
			failure(t, bundle(t), returns("", wrapped(tc.err)), tc.url, tc.want)
			// GetSecret errors reach the loader unwrapped.
			failure(t, bundle(t), returns("", tc.err), tc.url, tc.want)
		})
	}
}

// The Rust and Next.js services count characters, not bytes; so does this one.
func TestLengthCountsCharacters(t *testing.T) {
	const secret = "pässwörd-€" // 10 characters, 14 bytes
	if got := loadedLine(secret); !strings.HasSuffix(got, "(10 characters)") {
		t.Errorf("loadedLine = %q", got)
	}
	rec := httptest.NewRecorder()
	(&server{secret: secret}).routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := rec.Body.String(); got != "secret loaded (10 characters)\n" {
		t.Errorf("GET / = %q", got)
	}
}

func TestLoadSecretEmptyValue(t *testing.T) {
	failure(t, bundle(t), returns("", nil), wantGuide, "production/database_url is empty")
}

func TestMissingCertificateBeatsUnreachableDaemon(t *testing.T) {
	env := bundle(t)
	// With every file present the address answers nothing.
	failure(t, env, fetchSecret, wantReachable, "cannot reach the Gaia daemon")

	remove(t, env["GAIA_CLIENT_CERT"])
	failure(t, env, fetchSecret, wantCertValid, env["GAIA_CLIENT_CERT"])
}

// The errors of the published client itself, not a stand-in: a file that goes
// missing or unreadable after the check still lands on the right page.
func TestExplainRealClientFileErrors(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		env := bundle(t)
		remove(t, env["GAIA_CLIENT_CERT"])
		_, err := client.NewClient(config(env))
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("errors.Is(err, fs.ErrNotExist) is false for %v", err)
		}
		if got := explain(err); got.url != wantCertValid || !strings.Contains(got.cause, env["GAIA_CLIENT_CERT"]) {
			t.Errorf("explain = cause %q url %q", got.cause, got.url)
		}
	})
	t.Run("unreadable", func(t *testing.T) {
		skipAsRoot(t)
		env := bundle(t)
		if err := os.Chmod(env["GAIA_CLIENT_KEY"], 0); err != nil {
			t.Fatal(err)
		}
		_, err := client.NewClient(config(env))
		if !errors.Is(err, fs.ErrPermission) {
			t.Fatalf("errors.Is(err, fs.ErrPermission) is false for %v", err)
		}
		if got := explain(err); got.url != wantPermissions || !strings.Contains(got.cause, env["GAIA_CLIENT_KEY"]) {
			t.Errorf("explain = cause %q url %q", got.cause, got.url)
		}
	})
}

// A marker stands in for the secret on every path that prints or answers.
func TestNothingHoldsTheSecretValue(t *testing.T) {
	fetches := map[string]func(client.Config) (string, error){}
	for _, tc := range daemonErrors {
		fetches[tc.name] = returns(marker, wrapped(tc.err))
	}
	for name, fetch := range fetches {
		t.Run(name, func(t *testing.T) {
			_, err := loadSecret(getenv(bundle(t)), fetch)
			if err == nil || strings.Contains(err.Error(), marker) {
				t.Errorf("message holds the value or is missing: %v", err)
			}
		})
	}

	t.Run("loaded", func(t *testing.T) {
		value, err := loadSecret(getenv(bundle(t)), returns(marker, nil))
		if err != nil || value != marker {
			t.Fatalf("loadSecret = %q, %v", value, err)
		}
		want := fmt.Sprintf("go-service: read production/database_url over mTLS (%d characters)", len(marker))
		if got := loadedLine(value); got != want {
			t.Errorf("loadedLine = %q, want %q", got, want)
		}
	})

	t.Run("routes", func(t *testing.T) {
		handler := (&server{secret: marker}).routes()
		for _, tc := range []struct {
			path string
			code int
			body string
		}{
			{"/health", http.StatusOK, "ok\n"},
			{"/", http.StatusOK, fmt.Sprintf("secret loaded (%d characters)\n", len(marker))},
			{"/database_url", http.StatusNotFound, "404 page not found\n"},
		} {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			body, _ := io.ReadAll(rec.Body)
			if rec.Code != tc.code || string(body) != tc.body {
				t.Errorf("GET %s = %d %q, want %d %q", tc.path, rec.Code, body, tc.code, tc.body)
			}
		}
	})
}
