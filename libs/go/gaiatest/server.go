// Package gaiatest starts a real, temporary Gaia daemon for unit and
// integration tests.
//
// Usage:
//
//	func TestMyFeature(t *testing.T) {
//	    srv := gaiatest.NewServer(t, gaiatest.WithSecrets(map[string]map[string]string{
//	        "app": {"db-password": "test"},
//	    }))
//	    c, err := client.NewClient(srv.ClientConfig())
//	    // c.GetSecret(ctx, "app", "db-password") returns "test".
//	}
//
// The daemon is stopped and its files are removed when the test ends.
// The gaia binary must be in PATH or pointed to by the GAIA_BIN environment
// variable. The daemon runs in unsafe mode: never give it a real secret.
package gaiatest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stain-win/gaia/libs/go/client"
)

const (
	// clientName is the registered client whose certificate tests connect with.
	// The daemon reserves gaia_client, the name of the certificate files.
	clientName = "gaiatest"
	// commonName is both the client and the namespace of the shared secrets.
	commonName = "common"
	// readyLine is the last line that "gaia dev" prints when it is unlocked.
	readyLine = "Press Ctrl+C to stop."

	startTimeout   = 30 * time.Second
	commandTimeout = 30 * time.Second
	stopTimeout    = 5 * time.Second
)

// Server is a temporary Gaia daemon started for testing.
// Call Cleanup (or rely on t.Cleanup) to stop the process and remove its files.
type Server struct {
	// Addr is the gRPC listen address, e.g. "127.0.0.1:50123".
	Addr string
	// CertDir is the directory holding ca.crt, gaia_client.crt, gaia_client.key.
	// They belong to a registered client, not to an administrator.
	CertDir string

	cmd    *exec.Cmd
	guard  *exec.Cmd
	exited chan struct{} // closed when the daemon process has ended
	tmpDir string
	once   sync.Once
}

// Option configures a Server before startup.
type Option func(*serverConfig)

type serverConfig struct {
	passphrase string
	bin        string
	secrets    map[string]map[string]string
}

// WithPassphrase sets the master passphrase for the temporary daemon.
// Defaults to "gaiatest-dev".
func WithPassphrase(p string) Option {
	return func(c *serverConfig) { c.passphrase = p }
}

// WithBin sets the path to the gaia binary explicitly.
func WithBin(path string) Option {
	return func(c *serverConfig) { c.bin = path }
}

// WithSecrets stores secrets, as namespace, name and value, before NewServer
// returns. The namespace "common" holds the secrets shared by all clients.
func WithSecrets(secrets map[string]map[string]string) Option {
	return func(c *serverConfig) { c.secrets = secrets }
}

// NewServer starts a temporary Gaia daemon and registers t.Cleanup to stop it.
// The daemon is unlocked and holds the secrets of WithSecrets when NewServer
// returns. If anything fails, it ends the test with the daemon's own output.
func NewServer(t testing.TB, opts ...Option) *Server {
	t.Helper()
	cfg := serverConfig{passphrase: "gaiatest-dev"}
	for _, o := range opts {
		o(&cfg)
	}
	srv, err := start(cfg, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Cleanup)
	return srv
}

// ClientConfig returns what client.NewClient needs to connect to the daemon.
func (s *Server) ClientConfig() client.Config {
	return client.Config{
		Address:        s.Addr,
		CACertFile:     filepath.Join(s.CertDir, "ca.crt"),
		ClientCertFile: filepath.Join(s.CertDir, "gaia_client.crt"),
		ClientKeyFile:  filepath.Join(s.CertDir, "gaia_client.key"),
		Timeout:        10 * time.Second,
	}
}

// Cleanup stops the daemon process and removes its files, private keys
// included. Calling it again does nothing.
func (s *Server) Cleanup() {
	s.once.Do(func() {
		if s.guard != nil {
			_ = s.guard.Process.Kill()
			_ = s.guard.Wait()
		}
		// SIGTERM lets the daemon wipe its key. Windows has no SIGTERM.
		if s.cmd.Process.Signal(syscall.SIGTERM) == nil {
			select {
			case <-s.exited:
			case <-time.After(stopTimeout):
			}
		}
		_ = s.cmd.Process.Kill()
		<-s.exited
		_ = os.RemoveAll(s.tmpDir)
	})
}

// start runs the daemon with all its files in dir.
func start(cfg serverConfig, dir string) (_ *Server, err error) {
	bin, err := resolveBin(cfg.bin)
	if err != nil {
		return nil, err
	}
	addr, err := freeAddr()
	if err != nil {
		return nil, err
	}

	daemonDir := filepath.Join(dir, "daemon")
	configFile := filepath.Join(dir, "config.yaml")
	// A JSON string is a YAML string too.
	if err := writeJSON(configFile, map[string]any{"daemon": map[string]string{"listen_addr": addr}}); err != nil {
		return nil, err
	}
	logPath := filepath.Join(dir, "daemon.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("gaiatest: prepare the test server: %w", err)
	}
	defer func() { _ = logFile.Close() }()

	cmd := exec.Command(bin, "dev", "--dir", daemonDir, "--config", configFile)
	cmd.Dir = dir
	cmd.Env = append(cleanEnv(), "GAIA_PASSPHRASE="+cfg.passphrase)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("gaiatest: start %s: %w", bin, err)
	}
	srv := &Server{
		Addr:    addr,
		CertDir: filepath.Join(dir, "client"),
		cmd:     cmd,
		exited:  make(chan struct{}),
		tmpDir:  dir,
	}
	go func() {
		_ = cmd.Wait()
		close(srv.exited)
	}()
	defer func() {
		if err != nil {
			srv.Cleanup()
		}
	}()

	srv.guard = startGuard(cmd.Process.Pid, dir)

	if err := srv.waitReady(logPath); err != nil {
		return nil, err
	}
	run := func(args ...string) error {
		return runGaia(bin, append([]string{"--config", filepath.Join(daemonDir, "gaia-config.yaml")}, args...)...)
	}
	if err := srv.register(run); err != nil {
		return nil, err
	}
	if err := srv.importSecrets(run, cfg.secrets); err != nil {
		return nil, err
	}
	return srv, nil
}

// startGuard starts a process that ends the daemon and removes its files when
// the test process ends without Cleanup: after a timeout, a panic in another
// goroutine or os.Exit. Its standard input closes then. There is none where
// there is no sh, as on Windows.
func startGuard(daemonPid int, dir string) *exec.Cmd {
	// Ctrl+C in the terminal must not end it before it has done its work.
	const script = `trap '' INT HUP TERM; read -r _; kill -9 "$1"; rm -rf "$2"; sleep 1; rm -rf "$2"`
	guard := exec.Command("sh", "-c", script, "gaiatest-guard", strconv.Itoa(daemonPid), dir)
	guard.Env = cleanEnv()
	// Nothing is written to the pipe. It lives as long as this process.
	if _, err := guard.StdinPipe(); err != nil {
		return nil
	}
	if err := guard.Start(); err != nil {
		return nil
	}
	return guard
}

// waitReady returns when the daemon has written that it is unlocked.
func (s *Server) waitReady(logPath string) error {
	deadline := time.Now().Add(startTimeout)
	for {
		ended := false
		select {
		case <-s.exited:
			ended = true
		default:
		}
		out, _ := os.ReadFile(logPath)
		switch {
		case ended:
			return fmt.Errorf("gaiatest: the daemon ended while starting: %s", out)
		case strings.Contains(string(out), readyLine):
			return nil
		case time.Now().After(deadline):
			return fmt.Errorf("gaiatest: the daemon was not ready in time: %s", out)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// register creates the test client and gives its files the names CertDir promises.
func (s *Server) register(run func(...string) error) error {
	if err := run("clients", "register", clientName, "--output-dir", s.CertDir); err != nil {
		return err
	}
	for _, ext := range []string{".crt", ".key"} {
		if err := os.Rename(filepath.Join(s.CertDir, clientName+ext), filepath.Join(s.CertDir, "gaia_client"+ext)); err != nil {
			return fmt.Errorf("gaiatest: prepare the test server: %w", err)
		}
	}
	return nil
}

func (s *Server) importSecrets(run func(...string) error, secrets map[string]map[string]string) error {
	if len(secrets) == 0 {
		return nil
	}
	// The import wants client, namespace, name and value.
	byClient := map[string]map[string]map[string]string{}
	for namespace, values := range secrets {
		owner := clientName
		if namespace == commonName {
			owner = commonName
		}
		if byClient[owner] == nil {
			byClient[owner] = map[string]map[string]string{}
		}
		byClient[owner][namespace] = values
	}
	file := filepath.Join(s.tmpDir, "secrets.json")
	if err := writeJSON(file, byClient); err != nil {
		return err
	}
	defer func() { _ = os.Remove(file) }()
	return run("secrets", "import", file)
}

func runGaia(bin string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = cleanEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("gaiatest: a command of Gaia failed: %s", fmt.Sprintf("%s: %v\n%s", strings.Join(args, " "), err, out))
	}
	return nil
}

func writeJSON(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("gaiatest: prepare the test server: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("gaiatest: prepare the test server: %w", err)
	}
	return nil
}

// cleanEnv is the environment without Gaia's variables, which would point the
// test daemon at the files of another one.
func cleanEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GAIA_") {
			env = append(env, kv)
		}
	}
	return env
}

// resolveBin finds the gaia binary via GAIA_BIN env var or PATH.
func resolveBin(explicit string) (string, error) {
	bin := explicit
	if bin == "" {
		bin = os.Getenv("GAIA_BIN")
	}
	if bin == "" {
		bin = "gaia"
	}
	path, err := exec.LookPath(bin)
	if err != nil {
		return "", errors.New("gaiatest: cannot find the Gaia binary: put it in PATH or set GAIA_BIN to its path")
	}
	// The daemon runs in another directory.
	return filepath.Abs(path)
}

// freeAddr returns a free TCP address on this computer.
func freeAddr() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("gaiatest: prepare the test server: %w", err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String(), nil
}
