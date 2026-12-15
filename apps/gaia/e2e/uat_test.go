//go:build unix

// Package e2e automates the Phase 01 (unattended onboarding path) UAT checklist
// recorded in .planning/phases/01-unattended-onboarding-path/01-UAT.md.
//
// Every test here drives a freshly built gaia binary as a subprocess, with no
// terminal attached, exactly as an unattended caller (CI job, container
// entrypoint, AI coding agent) would. Test names carry the UAT number they
// automate so a failure maps straight back to the checklist row.
//
// The suite runs under plain `go test ./...` (and therefore `make test` and CI)
// and is skipped with -short.
//
// Two UAT expectations cannot be asserted from outside the process and stay
// human judgments; they are called out where they apply:
//   - UAT 11: "the passphrase buffer is wiped" on the interrupt path.
//   - UAT 1 / 12: "reads clearly to a first-time reader".
package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// Harness
// ---------------------------------------------------------------------------

const (
	// devPassphrase is deliberately weak (unsafe mode does not enforce strength)
	// and deliberately distinctive, so a leak into argv/env/logs is greppable.
	devPassphrase = "uat-dev-passphrase-7f3a9c"
	// safePassphrase clears the production entropy gate.
	safePassphrase = "Tr0ub4dor&3-correct-horse-battery-staple-9471"

	commandTimeout = 60 * time.Second
	listenTimeout  = 20 * time.Second
)

var (
	buildOnce sync.Once
	buildDir  string
	binPath   string
	errBuild  error
)

func TestMain(m *testing.M) {
	code := m.Run()
	if buildDir != "" {
		_ = os.RemoveAll(buildDir)
	}
	os.Exit(code)
}

// gaiaBin builds the gaia binary from the enclosing module once per test run
// and returns its path. Building from HEAD (rather than using whatever `gaia`
// is on PATH) is the point: a stale installed binary is exactly what made UAT
// test 1 misreport on its first attempt.
func gaiaBin(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("spawned-binary UAT suite skipped in -short mode")
	}
	buildOnce.Do(func() {
		buildDir, errBuild = os.MkdirTemp("", "gaia-uat-bin-")
		if errBuild != nil {
			return
		}
		binPath = filepath.Join(buildDir, "gaia")
		cmd := exec.Command("go", "build", "-o", binPath, ".")
		cmd.Dir = ".." // apps/gaia module root
		if out, err := cmd.CombinedOutput(); err != nil {
			errBuild = fmt.Errorf("go build failed: %w\n%s", err, out)
		}
	})
	if errBuild != nil {
		t.Fatalf("building gaia: %v", errBuild)
	}
	return binPath
}

// isolatedEnv returns a child environment with every GAIA_* variable removed
// and HOME pointed at a scratch directory, so neither the developer's real
// config nor a stray env override can leak into a test.
func isolatedEnv(home string, extra ...string) []string {
	env := []string{
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
	}
	for _, kv := range os.Environ() {
		switch {
		case strings.HasPrefix(kv, "GAIA_"),
			strings.HasPrefix(kv, "HOME="),
			strings.HasPrefix(kv, "XDG_CONFIG_HOME="):
			continue
		}
		env = append(env, kv)
	}
	return append(env, extra...)
}

type result struct {
	stdout string
	stderr string
	code   int
}

func (r result) combined() string { return r.stdout + r.stderr }

// run executes gaia to completion with stdin attached to /dev/null (never a
// TTY) and returns its streams and exit code.
func run(t *testing.T, env []string, args ...string) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, gaiaBin(t), args...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("gaia %v timed out after %s\nstdout:\n%s\nstderr:\n%s",
			args, commandTimeout, stdout.String(), stderr.String())
	}
	res := result{stdout: stdout.String(), stderr: stderr.String()}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exitErr):
		res.code = exitErr.ExitCode()
	default:
		t.Fatalf("gaia %v could not be run: %v", args, err)
	}
	return res
}

// daemonProc is a long-running `gaia start` child.
type daemonProc struct {
	cmd    *exec.Cmd
	stdout bytes.Buffer
	stderr bytes.Buffer
	done   chan struct{}
}

func spawnDaemon(t *testing.T, env []string, args ...string) *daemonProc {
	t.Helper()
	d := &daemonProc{done: make(chan struct{})}
	d.cmd = exec.Command(gaiaBin(t), args...)
	d.cmd.Env = env
	d.cmd.Stdout, d.cmd.Stderr = &d.stdout, &d.stderr
	if err := d.cmd.Start(); err != nil {
		t.Fatalf("starting gaia %v: %v", args, err)
	}
	go func() {
		_ = d.cmd.Wait()
		close(d.done)
	}()
	t.Cleanup(func() {
		select {
		case <-d.done:
		default:
			_ = d.cmd.Process.Kill()
			<-d.done
		}
	})
	return d
}

func (d *daemonProc) exited() bool {
	select {
	case <-d.done:
		return true
	default:
		return false
	}
}

// waitExit blocks until the process is gone. Output buffers are only safe to
// read after this returns.
func (d *daemonProc) waitExit(t *testing.T, timeout time.Duration) {
	t.Helper()
	select {
	case <-d.done:
	case <-time.After(timeout):
		t.Fatalf("daemon (pid %d) still running after %s", d.cmd.Process.Pid, timeout)
	}
}

func (d *daemonProc) waitStatus() syscall.WaitStatus {
	return d.cmd.ProcessState.Sys().(syscall.WaitStatus)
}

func (d *daemonProc) waitListening(t *testing.T, addr string) {
	t.Helper()
	deadline := time.Now().Add(listenTimeout)
	for time.Now().Before(deadline) {
		if portOpen(addr) {
			return
		}
		if d.exited() {
			t.Fatalf("daemon exited before listening on %s (exit %d)\nstdout:\n%s\nstderr:\n%s",
				addr, d.cmd.ProcessState.ExitCode(), d.stdout.String(), d.stderr.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("daemon never listened on %s within %s", addr, listenTimeout)
}

func portOpen(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func freeAddr(t *testing.T) (addr, port string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserving a free port: %v", err)
	}
	addr = l.Addr().String()
	_ = l.Close()
	_, port, _ = net.SplitHostPort(addr)
	return addr, port
}

// portWatcher polls an address continuously and remembers whether a listener
// was ever observed. It is how "no gRPC listener is ever bound" is asserted
// over the whole life of a process rather than at one instant.
type portWatcher struct {
	everBound atomic.Bool
	stop      chan struct{}
	stopped   chan struct{}
}

func watchPort(addr string) *portWatcher {
	w := &portWatcher{stop: make(chan struct{}), stopped: make(chan struct{})}
	go func() {
		defer close(w.stopped)
		for {
			if portOpen(addr) {
				w.everBound.Store(true)
			}
			select {
			case <-w.stop:
				return
			case <-time.After(2 * time.Millisecond):
			}
		}
	}()
	return w
}

// finish stops polling after one last grace period and reports whether the
// port was ever seen open.
func (w *portWatcher) finish(grace time.Duration) bool {
	time.Sleep(grace)
	close(w.stop)
	<-w.stopped
	return w.everBound.Load()
}

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
	// WriteFile is subject to umask; make the mode exact.
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("chmod %s: %v", path, err)
	}
}

func perm(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	return info.Mode().Perm()
}

// devEnv is an initialised unsafe-mode working directory.
type devEnv struct {
	dir      string
	cfg      string
	passFile string
	addr     string
	port     string
	env      []string
}

// newDevEnv runs the non-interactive unsafe init (UAT 4, step 1).
func newDevEnv(t *testing.T) *devEnv {
	t.Helper()
	root := t.TempDir()
	e := &devEnv{
		dir:      filepath.Join(root, "dev"),
		passFile: filepath.Join(root, "passphrase"),
		env:      isolatedEnv(filepath.Join(root, "home")),
	}
	e.cfg = filepath.Join(e.dir, "gaia-config.yaml")
	e.addr, e.port = freeAddr(t)
	writeFile(t, e.passFile, devPassphrase+"\n", 0o600)

	res := run(t, e.env, "init", "--unsafe", "--dir", e.dir, "--passphrase-file", e.passFile, "--auto-certs")
	if res.code != 0 {
		t.Fatalf("unsafe init failed (exit %d)\nstdout:\n%s\nstderr:\n%s", res.code, res.stdout, res.stderr)
	}
	return e
}

// start launches the daemon with a passphrase-file self-unlock and waits for
// the listener.
func (e *devEnv) start(t *testing.T) *daemonProc {
	t.Helper()
	d := spawnDaemon(t, e.env, "start", "--unsafe", "--dir", e.dir, "--passphrase-file", e.passFile, "-p", e.addr)
	d.waitListening(t, e.addr)
	return d
}

// gaia runs an admin CLI command against this environment's daemon.
func (e *devEnv) gaia(t *testing.T, args ...string) result {
	t.Helper()
	return run(t, e.env, append([]string{"-c", e.cfg}, args...)...)
}

type doctorResult struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	Message     string `json:"message"`
	Remediation *struct {
		Command string `json:"command"`
		DocsURL string `json:"docs_url"`
	} `json:"remediation"`
}

func parseDoctor(t *testing.T, stdout string) []doctorResult {
	t.Helper()
	var out struct {
		Results []doctorResult `json:"results"`
	}
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("doctor --json stdout is not a single JSON document: %v\n%s", err, stdout)
	}
	return out.Results
}

var doctorCheckIDs = []string{"daemon.reachable", "database.unlocked", "cert.valid", "cert.permissions", "policy.access"}

// ---------------------------------------------------------------------------
// UAT 1 — the help surface maps each situation to exactly one command
// ---------------------------------------------------------------------------

// The "reads clearly to a first-time reader" half of UAT 1 is a human
// judgment. What is asserted here is the structure that judgment rests on:
// every entry point carries both signposting blocks, and the root table is a
// one-to-one map onto commands that really exist in the built binary.
func TestUAT01_HelpSurfaceSignposting(t *testing.T) {
	env := isolatedEnv(t.TempDir())

	entryPoints := [][]string{
		{},
		{"init"},
		{"setup"},
		{"start"},
		{"dev"},
		{"certs", "create-client"},
	}
	for _, ep := range entryPoints {
		name := strings.TrimSpace("gaia " + strings.Join(ep, " "))
		t.Run(name, func(t *testing.T) {
			res := run(t, env, append(append([]string{}, ep...), "--help")...)
			if res.code != 0 {
				t.Fatalf("%s --help exited %d: %s", name, res.code, res.stderr)
			}
			for _, marker := range []string{"Use this when:", "Use instead:"} {
				if !strings.Contains(res.stdout, marker) {
					t.Errorf("%s --help has no %q block", name, marker)
				}
			}
		})
	}

	t.Run("root table is one-to-one onto real commands", func(t *testing.T) {
		root := run(t, env, "--help")
		rows := parseSituationTable(t, root.stdout)
		if len(rows) < 5 {
			t.Fatalf("expected at least 5 situation rows in the root table, got %d: %v", len(rows), rows)
		}

		situations := map[string]bool{}
		commands := map[string]bool{}
		for _, row := range rows {
			situation, command := row[0], row[1]
			if situations[situation] {
				t.Errorf("situation %q appears more than once", situation)
			}
			if commands[command] {
				t.Errorf("command %q is offered for more than one situation", command)
			}
			situations[situation], commands[command] = true, true

			fields := strings.Fields(command)
			if len(fields) < 2 || fields[0] != "gaia" {
				t.Errorf("row %q: command %q is not a `gaia <subcommand>` invocation", situation, command)
				continue
			}
			var sub, flags []string
			for _, f := range fields[1:] {
				if strings.HasPrefix(f, "-") {
					flags = append(flags, f)
				} else {
					sub = append(sub, f)
				}
			}
			help := run(t, env, append(append([]string{}, sub...), "--help")...)
			usage := "gaia " + strings.Join(sub, " ")
			if help.code != 0 || !strings.Contains(help.stdout, "Usage:\n  "+usage) {
				t.Errorf("row %q points at %q, which is not a real command in this binary", situation, usage)
			}
			for _, flag := range flags {
				if !strings.Contains(help.stdout, flag) {
					t.Errorf("row %q names flag %s, which `%s --help` does not document", situation, flag, usage)
				}
			}
		}
	})
}

// parseSituationTable extracts the (situation, command) rows that follow the
// dashed header rule in `gaia --help`.
func parseSituationTable(t *testing.T, help string) [][2]string {
	t.Helper()
	gap := regexp.MustCompile(`\s{2,}`)
	var rows [][2]string
	inTable := false
	for _, line := range strings.Split(help, "\n") {
		trimmed := strings.TrimSpace(line)
		if !inTable {
			inTable = strings.HasPrefix(trimmed, "---")
			continue
		}
		if trimmed == "" {
			break
		}
		parts := gap.Split(trimmed, 2)
		if len(parts) != 2 {
			t.Fatalf("unparseable situation row %q", line)
		}
		rows = append(rows, [2]string{parts[0], parts[1]})
	}
	if !inTable {
		t.Fatalf("no situation table found in root help:\n%s", help)
	}
	return rows
}

// ---------------------------------------------------------------------------
// UAT 2 — passphrase content never appears in the process argv or environment
// ---------------------------------------------------------------------------

// processArgvAndEnv returns the argv and environment of a live process as the
// OS exposes them to an observer: /proc on Linux (the deployment target the
// UAT row asks for; CI runs this leg), `ps eww` elsewhere.
func processArgvAndEnv(t *testing.T, pid int) string {
	t.Helper()
	proc := filepath.Join("/proc", strconv.Itoa(pid))
	if environ, err := os.ReadFile(filepath.Join(proc, "environ")); err == nil {
		cmdline, err := os.ReadFile(filepath.Join(proc, "cmdline"))
		if err != nil {
			t.Fatalf("reading %s/cmdline: %v", proc, err)
		}
		return string(bytes.ReplaceAll(append(cmdline, environ...), []byte{0}, []byte{' '}))
	}
	out, err := exec.Command("ps", "eww", "-o", "command=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		t.Fatalf("ps eww -p %d: %v", pid, err)
	}
	return string(out)
}

func TestUAT02_PassphraseAbsentFromProcessArgvAndEnv(t *testing.T) {
	cases := []struct {
		name string
		// args/env select how the passphrase file is named to the daemon.
		viaEnv bool
		// witness must be visible in the inspected output; it proves the
		// inspection really saw this process's argv/env and is not vacuous.
		witness string
	}{
		{name: "via --passphrase-file flag", viaEnv: false, witness: "--passphrase-file"},
		{name: "via GAIA_PASSPHRASE_FILE", viaEnv: true, witness: "GAIA_PASSPHRASE_FILE="},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newDevEnv(t)

			var d *daemonProc
			if tc.viaEnv {
				env := append(append([]string{}, e.env...), "GAIA_PASSPHRASE_FILE="+e.passFile)
				d = spawnDaemon(t, env, "start", "--unsafe", "--dir", e.dir, "-p", e.addr)
			} else {
				d = spawnDaemon(t, e.env, "start", "--unsafe", "--dir", e.dir, "--passphrase-file", e.passFile, "-p", e.addr)
			}
			d.waitListening(t, e.addr)

			if status := e.gaia(t, "status"); !strings.Contains(status.stdout, "unlocked") {
				t.Fatalf("daemon did not self-unlock; status: %q %q", status.stdout, status.stderr)
			}

			visible := processArgvAndEnv(t, d.cmd.Process.Pid)
			if !strings.Contains(visible, tc.witness) {
				t.Fatalf("process inspection did not surface %q, so the absence check below would be vacuous:\n%s",
					tc.witness, visible)
			}
			if strings.Contains(visible, devPassphrase) {
				t.Errorf("passphrase content is visible in the daemon's argv/environment")
			}

			// The same must hold for everything the daemon wrote on the way up.
			if stop := e.gaia(t, "stop"); stop.code != 0 {
				t.Fatalf("gaia stop failed: %s", stop.combined())
			}
			d.waitExit(t, 10*time.Second)
			for label, content := range map[string]string{
				"daemon stdout": d.stdout.String(),
				"daemon stderr": d.stderr.String(),
			} {
				if strings.Contains(content, devPassphrase) {
					t.Errorf("passphrase content leaked into %s", label)
				}
			}
			for _, name := range []string{"gaia-config.yaml", "gaia.log", "audit.log"} {
				data, err := os.ReadFile(filepath.Join(e.dir, name))
				if err != nil {
					continue // not every artefact exists in every configuration
				}
				if bytes.Contains(data, []byte(devPassphrase)) {
					t.Errorf("passphrase content leaked into %s", name)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// UAT 3 — wrong passphrase: distinct exit code 3, no listener ever bound
// ---------------------------------------------------------------------------

func TestUAT03_WrongPassphraseFile_Exit3_NoListener(t *testing.T) {
	e := newDevEnv(t)

	t.Run("wrong passphrase in a 0600 file", func(t *testing.T) {
		bad := filepath.Join(t.TempDir(), "wrong")
		writeFile(t, bad, "not-the-passphrase\n", 0o600)

		w := watchPort(e.addr)
		d := spawnDaemon(t, e.env, "start", "--unsafe", "--dir", e.dir, "--passphrase-file", bad, "-p", e.addr)
		d.waitExit(t, listenTimeout)
		bound := w.finish(200 * time.Millisecond)

		if code := d.cmd.ProcessState.ExitCode(); code != 3 {
			t.Errorf("exit code = %d, want the distinct unlock-failure code 3\nstderr:\n%s", code, d.stderr.String())
		}
		if !strings.Contains(d.stderr.String(), "invalid passphrase") {
			t.Errorf("stderr does not name the cause:\n%s", d.stderr.String())
		}
		if bound {
			t.Errorf("a listener was bound on %s despite the failed unlock", e.addr)
		}
	})

	t.Run("group/world-readable passphrase file is refused", func(t *testing.T) {
		loose := filepath.Join(t.TempDir(), "loose")
		writeFile(t, loose, devPassphrase+"\n", 0o644)

		w := watchPort(e.addr)
		d := spawnDaemon(t, e.env, "start", "--unsafe", "--dir", e.dir, "--passphrase-file", loose, "-p", e.addr)
		d.waitExit(t, listenTimeout)
		bound := w.finish(200 * time.Millisecond)

		if d.cmd.ProcessState.Success() {
			t.Errorf("daemon accepted a 0644 passphrase file")
		}
		if !strings.Contains(d.stderr.String(), "0600") {
			t.Errorf("stderr does not state the required mode:\n%s", d.stderr.String())
		}
		if bound {
			t.Errorf("a listener was bound on %s despite the refused passphrase file", e.addr)
		}
	})
}

// ---------------------------------------------------------------------------
// UAT 4-7 — the unattended chain against one live daemon
// ---------------------------------------------------------------------------

// TestUAT04to07_UnattendedChain is the core-value tracer: passphrase file →
// unlocked daemon → placed credentials → machine-readable doctor verdict →
// remediation followed → all-pass. UAT 5, 6 and 7 are asserted at the points
// in the chain where their state exists. Steps are order-dependent by design.
func TestUAT04to07_UnattendedChain(t *testing.T) {
	e := newDevEnv(t) // UAT 4 step 1: init
	d := e.start(t)   // UAT 4 step 2: self-unlocking start
	creds := filepath.Join(t.TempDir(), "creds")

	t.Run("UAT04 daemon comes up unlocked with no operator", func(t *testing.T) {
		status := e.gaia(t, "status")
		if status.code != 0 || !strings.Contains(status.stdout, "unlocked") {
			t.Fatalf("status = exit %d %q %q, want unlocked", status.code, status.stdout, status.stderr)
		}
	})

	t.Run("UAT04 unsafe-mode config is written 0600 and reachable via -c", func(t *testing.T) {
		if mode := perm(t, e.cfg); mode != 0o600 {
			t.Errorf("%s mode = %04o, want 0600", e.cfg, mode)
		}
		data, err := os.ReadFile(e.cfg)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "listen_addr: "+e.addr) {
			t.Errorf("config does not carry the daemon's listen address %s:\n%s", e.addr, data)
		}
	})

	var reg struct {
		ClientName string `json:"client_name"`
		CAPath     string `json:"ca_path"`
		CertPath   string `json:"cert_path"`
		KeyPath    string `json:"key_path"`
	}
	var regOut result

	t.Run("UAT04 one command registers the client and emits JSON", func(t *testing.T) {
		regOut = e.gaia(t, "clients", "register", "my-app", "-o", creds, "--json")
		if regOut.code != 0 {
			t.Fatalf("clients register failed (exit %d): %s", regOut.code, regOut.combined())
		}
		// Tolerant parse: take the JSON object wherever it starts. Whether stdout
		// is *only* JSON is asserted separately below.
		start := strings.Index(regOut.stdout, "{")
		if start < 0 {
			t.Fatalf("no JSON object on stdout:\n%s", regOut.stdout)
		}
		if err := json.Unmarshal([]byte(regOut.stdout[start:]), &reg); err != nil {
			t.Fatalf("register JSON does not parse: %v\n%s", err, regOut.stdout)
		}
		if reg.ClientName != "my-app" {
			t.Errorf("client_name = %q, want my-app", reg.ClientName)
		}
	})

	t.Run("UAT05 register --json stdout is a single JSON document", func(t *testing.T) {
		var doc struct {
			ClientName string `json:"client_name"`
		}
		if err := json.Unmarshal([]byte(regOut.stdout), &doc); err != nil {
			t.Fatalf("register --json stdout is not a single JSON document: %v; first line: %q",
				err, strings.SplitN(regOut.stdout, "\n", 2)[0])
		}
		if doc.ClientName != "my-app" {
			t.Errorf("client_name = %q, want my-app", doc.ClientName)
		}
		if !strings.Contains(regOut.stderr, "Registering new client: my-app") {
			t.Errorf("stderr = %q, want the progress line", regOut.stderr)
		}
	})

	t.Run("UAT05 bundle is three correctly-permissioned files", func(t *testing.T) {
		want := map[string]os.FileMode{
			creds:                              0o700,
			filepath.Join(creds, "ca.crt"):     0o644,
			filepath.Join(creds, "my-app.crt"): 0o644,
			filepath.Join(creds, "my-app.key"): 0o600,
		}
		for path, mode := range want {
			if got := perm(t, path); got != mode {
				t.Errorf("%s mode = %04o, want %04o", path, got, mode)
			}
		}
		entries, err := os.ReadDir(creds)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 3 {
			t.Errorf("bundle directory holds %d entries, want exactly 3", len(entries))
		}

		for field, got := range map[string]string{"ca_path": reg.CAPath, "cert_path": reg.CertPath, "key_path": reg.KeyPath} {
			if !filepath.IsAbs(got) {
				t.Errorf("%s = %q, want an absolute path", field, got)
			}
			if _, err := os.Stat(got); err != nil {
				t.Errorf("%s points at a file that does not exist: %v", field, err)
			}
		}

		// The CA an application will trust must be the daemon's own.
		issued, err := os.ReadFile(filepath.Join(creds, "ca.crt"))
		if err != nil {
			t.Fatal(err)
		}
		daemonCA, err := os.ReadFile(filepath.Join(e.dir, "certs", "ca.crt"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(issued, daemonCA) {
			t.Errorf("bundled ca.crt differs from the daemon's CA certificate")
		}
	})

	t.Run("UAT05 JSON carries paths only, never certificate or key material", func(t *testing.T) {
		if strings.Contains(regOut.combined(), "-----BEGIN") {
			t.Errorf("register output contains PEM material:\n%s", regOut.combined())
		}
		var doc map[string]any
		start := strings.Index(regOut.stdout, "{")
		if err := json.Unmarshal([]byte(regOut.stdout[start:]), &doc); err != nil {
			t.Fatal(err)
		}
		var keys []string
		for k := range doc {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if got, want := strings.Join(keys, ","), "ca_path,cert_path,client_name,key_path"; got != want {
			t.Errorf("JSON keys = %s, want %s", got, want)
		}
	})

	t.Run("UAT05 a retried register fails and leaves the existing key untouched", func(t *testing.T) {
		keyBefore, err := os.ReadFile(filepath.Join(creds, "my-app.key"))
		if err != nil {
			t.Fatal(err)
		}
		res := e.gaia(t, "clients", "register", "my-app", "-o", creds, "--json")
		if res.code == 0 {
			t.Errorf("re-registering into a populated bundle directory succeeded without --force")
		}
		keyAfter, err := os.ReadFile(filepath.Join(creds, "my-app.key"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(keyBefore, keyAfter) {
			t.Errorf("a refused re-register still rewrote the running service's private key")
		}
	})

	var remediation string

	t.Run("UAT04 doctor --json reports the policy gap with a remediation", func(t *testing.T) {
		res := e.gaia(t, "doctor", "--json")
		if res.code != 1 {
			t.Errorf("doctor exit = %d with a failing check, want 1", res.code)
		}
		results := parseDoctor(t, res.stdout)
		var ids []string
		for _, r := range results {
			ids = append(ids, r.ID)
			switch {
			case r.ID == "policy.access":
				if r.Status != "fail" {
					t.Errorf("policy.access = %s before any policy is set, want fail", r.Status)
				}
			case r.Status != "pass":
				t.Errorf("%s = %s (%s), want pass", r.ID, r.Status, r.Message)
			}
			// UAT 6: the JSON contract.
			if r.Status != "pass" {
				if r.Remediation == nil || r.Remediation.Command == "" || r.Remediation.DocsURL == "" {
					t.Errorf("%s is %s but carries no remediation command + docs_url", r.ID, r.Status)
				} else if r.ID == "policy.access" {
					remediation = r.Remediation.Command
				}
			}
		}
		if got, want := strings.Join(ids, ","), strings.Join(doctorCheckIDs, ","); got != want {
			t.Errorf("doctor check ids = %s, want %s", got, want)
		}
	})

	t.Run("UAT06 doctor human table shows verdicts and an indented copy-paste command", func(t *testing.T) {
		res := e.gaia(t, "doctor")
		if res.code != 1 {
			t.Errorf("doctor exit = %d with a failing check, want 1", res.code)
		}
		lines := strings.Split(strings.TrimRight(res.stdout, "\n"), "\n")
		verdict := regexp.MustCompile(`^\[(pass|fail|skip[a-z]*)\]\s+(\S+)\s+\S`)
		var rowIDs []string
		for i, line := range lines {
			m := verdict.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			rowIDs = append(rowIDs, m[2])
			if m[1] != "fail" {
				continue
			}
			if i+1 >= len(lines) || !strings.HasPrefix(lines[i+1], "  ") ||
				!strings.HasPrefix(strings.TrimSpace(lines[i+1]), "gaia ") {
				t.Errorf("failing row %q is not followed by an indented `gaia ...` remediation line", line)
			}
		}
		if got, want := strings.Join(rowIDs, ","), strings.Join(doctorCheckIDs, ","); got != want {
			t.Errorf("table rows = %s, want %s (same order as --json)", got, want)
		}
	})

	t.Run("UAT06 hostile --client values are rejected at the CLI boundary", func(t *testing.T) {
		marker := filepath.Join(t.TempDir(), "pwned")
		for _, hostile := range []string{
			"not a name",
			"x; touch " + marker,
			"$(touch " + marker + ")",
			"../../etc/passwd",
		} {
			res := e.gaia(t, "doctor", "--client", hostile)
			if res.code == 0 {
				t.Errorf("doctor --client %q exited 0", hostile)
			}
			if !strings.Contains(res.stderr, "invalid --client flag") {
				t.Errorf("doctor --client %q: stderr is not the validation error:\n%s", hostile, res.stderr)
			}
			// Rejected before any check ran, so nothing can echo the value back
			// inside a "copy-paste this" remediation (T-04-02).
			if strings.Contains(res.stdout, "gaia ") {
				t.Errorf("doctor --client %q still emitted a remediation command:\n%s", hostile, res.stdout)
			}
		}
		if _, err := os.Stat(marker); err == nil {
			t.Errorf("a hostile --client value was executed")
		}
	})

	policyFile := filepath.Join(t.TempDir(), "policy.json")

	t.Run("UAT04 a policy file without client_name is reported as a missing field", func(t *testing.T) {
		writeFile(t, policyFile, `{"rules":[{"path":"common/*","capabilities":["read","list"]}]}`, 0o600)
		res := e.gaia(t, "policy", "set", "gaia_client", policyFile)
		if res.code == 0 {
			t.Fatalf("policy set accepted a file with no client_name")
		}
		if !strings.Contains(res.combined(), `missing required field "client_name"`) {
			t.Errorf("error does not name the missing field:\n%s", res.combined())
		}
		if strings.Contains(res.combined(), "mismatch") {
			t.Errorf("an absent field is still reported as a mismatch:\n%s", res.combined())
		}
	})

	t.Run("UAT04 following doctor's remediation as emitted resolves the gap", func(t *testing.T) {
		if remediation == "" {
			t.Fatal("no policy.access remediation was captured from doctor --json")
		}
		writeFile(t, policyFile,
			`{"client_name":"gaia_client","rules":[{"path":"common/*","capabilities":["read","list"]}]}`, 0o600)

		// Execute the remediation string itself, substituting only its one
		// documented placeholder — the way an agent would.
		argv := strings.Fields(strings.ReplaceAll(remediation, "<policy-file>", policyFile))
		if len(argv) < 2 || argv[0] != "gaia" {
			t.Fatalf("remediation %q is not a `gaia ...` command", remediation)
		}
		if res := e.gaia(t, argv[1:]...); res.code != 0 {
			t.Fatalf("remediation %q failed (exit %d): %s", remediation, res.code, res.combined())
		}

		res := e.gaia(t, "doctor", "--json")
		if res.code != 0 {
			t.Errorf("doctor exit = %d after remediation, want 0", res.code)
		}
		for _, r := range parseDoctor(t, res.stdout) {
			if r.Status != "pass" {
				t.Errorf("%s = %s after remediation: %s", r.ID, r.Status, r.Message)
			}
		}
		if human := e.gaia(t, "doctor"); human.code != 0 || strings.Contains(human.stdout, "[fail]") {
			t.Errorf("human doctor is not all-pass after remediation (exit %d):\n%s", human.code, human.stdout)
		}
	})

	t.Run("UAT07 config paths resolves every location under the dev dir with honest sources", func(t *testing.T) {
		type pathRow struct {
			ID     string `json:"id"`
			Path   string `json:"path"`
			Source string `json:"source"`
			Exists bool   `json:"exists"`
		}
		res := e.gaia(t, "config", "paths", "--json")
		if res.code != 0 {
			t.Fatalf("config paths --json failed: %s", res.combined())
		}
		var rows []pathRow
		if err := json.Unmarshal([]byte(res.stdout), &rows); err != nil {
			t.Fatalf("config paths --json is not a single JSON document: %v\n%s", err, res.stdout)
		}

		// t.TempDir may sit behind a symlink (/var → /private/var on macOS).
		devDir, err := filepath.EvalSymlinks(e.dir)
		if err != nil {
			t.Fatal(err)
		}
		wantSource := map[string]string{
			"database":        "config_file",
			"config_file":     "flag",
			"certs_directory": "config_file",
			"log_file":        "config_file",
			"audit_log":       "not_configured",
		}
		if len(rows) != len(wantSource) {
			t.Fatalf("got %d rows, want %d: %+v", len(rows), len(wantSource), rows)
		}
		human := e.gaia(t, "config", "paths")
		for _, row := range rows {
			want, known := wantSource[row.ID]
			if !known {
				t.Errorf("unexpected row id %q", row.ID)
				continue
			}
			if row.Source != want {
				t.Errorf("%s source = %q, want %q", row.ID, row.Source, want)
			}
			if row.ID == "audit_log" {
				// No audit file backend is configured: the honest answer is
				// "nowhere", not an invented per-OS default.
				if row.Path != "" || row.Exists {
					t.Errorf("audit_log = %+v, want an empty, non-existent, not_configured row", row)
				}
				continue
			}
			resolved, err := filepath.EvalSymlinks(row.Path)
			if err != nil {
				t.Errorf("%s path %q does not resolve: %v", row.ID, row.Path, err)
				continue
			}
			if !strings.HasPrefix(resolved, devDir) {
				t.Errorf("%s path %q is outside the dev dir %q", row.ID, row.Path, devDir)
			}
			if !row.Exists {
				t.Errorf("%s reported exists=false for a path that exists", row.ID)
			}
			if !strings.Contains(human.stdout, row.Path) {
				t.Errorf("human table omits the %s path that --json reports", row.ID)
			}
		}
	})

	t.Run("UAT04 gaia stop ends the daemon cleanly", func(t *testing.T) {
		if res := e.gaia(t, "stop"); res.code != 0 {
			t.Fatalf("gaia stop failed: %s", res.combined())
		}
		d.waitExit(t, 10*time.Second)
		if portOpen(e.addr) {
			t.Errorf("listener still bound on %s after stop", e.addr)
		}
	})
}

// ---------------------------------------------------------------------------
// UAT 7 / 8 — config paths before init; the GAIA_ env surface
// ---------------------------------------------------------------------------

type pathRow struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Source string `json:"source"`
	Exists bool   `json:"exists"`
}

func configPaths(t *testing.T, env []string, args ...string) map[string]pathRow {
	t.Helper()
	res := run(t, env, append(args, "config", "paths", "--json")...)
	if res.code != 0 {
		t.Fatalf("config paths failed (exit %d): %s", res.code, res.combined())
	}
	var rows []pathRow
	if err := json.Unmarshal([]byte(res.stdout), &rows); err != nil {
		t.Fatalf("config paths --json does not parse: %v\n%s", err, res.stdout)
	}
	byID := map[string]pathRow{}
	for _, r := range rows {
		byID[r.ID] = r
	}
	return byID
}

func TestUAT07_ConfigPathsWorksBeforeInit(t *testing.T) {
	home := t.TempDir()
	rows := configPaths(t, isolatedEnv(home))

	for _, id := range []string{"database", "config_file", "certs_directory", "log_file", "audit_log"} {
		if _, ok := rows[id]; !ok {
			t.Errorf("row %q missing on a machine with nothing initialised", id)
		}
	}
	if got := rows["audit_log"]; got.Source != "not_configured" || got.Path != "" {
		t.Errorf("audit_log = %+v, want not_configured with no invented path", got)
	}
	for id, row := range rows {
		if row.Source == "env" || row.Source == "flag" {
			t.Errorf("%s claims source %q with no GAIA_ variable and no flag set", id, row.Source)
		}
	}
}

// TestUAT08_EnvSurface pins the GAIA_ configuration env surface to the seven
// variables the phase documented, and checks that `config paths` attributes a
// row to the environment only when a variable was really set.
func TestUAT08_EnvSurface(t *testing.T) {
	t.Run("config.go reads exactly the seven documented GAIA_ variables", func(t *testing.T) {
		src, err := os.ReadFile(filepath.Join("..", "config", "config.go"))
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, m := range regexp.MustCompile(`os\.(?:Getenv|LookupEnv)\("(GAIA_[A-Z0-9_]+)"\)`).FindAllStringSubmatch(string(src), -1) {
			seen[m[1]] = true
		}
		var got []string
		for name := range seen {
			got = append(got, name)
		}
		sort.Strings(got)
		want := []string{
			"GAIA_CERTS_DIR", "GAIA_CLIENT_TIMEOUT", "GAIA_DAEMON_TIMEOUT", "GAIA_DB_FILE",
			"GAIA_LISTEN_ADDR", "GAIA_LOG_FILE", "GAIA_LOG_LEVEL",
		}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("config env surface changed:\n got  %v\n want %v\n"+
				"If this is intentional, update this list AND the documented env surface together.", got, want)
		}
	})

	t.Run("a row is attributed to the environment only when its variable is set", func(t *testing.T) {
		home := t.TempDir()
		overrides := map[string]struct{ variable, value string }{
			"database":        {"GAIA_DB_FILE", filepath.Join(home, "env.db")},
			"certs_directory": {"GAIA_CERTS_DIR", filepath.Join(home, "env-certs")},
			"log_file":        {"GAIA_LOG_FILE", filepath.Join(home, "env.log")},
		}
		for id, o := range overrides {
			rows := configPaths(t, isolatedEnv(home, o.variable+"="+o.value))
			if got := rows[id]; got.Path != o.value {
				t.Errorf("%s=%s: %s path = %q, want the env value", o.variable, o.value, id, got.Path)
			}
			envSource := rows[id].Source
			if envSource == "default" || envSource == "config_file" || envSource == "not_configured" {
				t.Errorf("%s set, but %s is attributed to %q", o.variable, id, envSource)
			}
			for other, row := range rows {
				if other != id && row.Source == envSource {
					t.Errorf("only %s was set, but %s also claims source %q", o.variable, other, envSource)
				}
			}
		}
	})
}

// ---------------------------------------------------------------------------
// UAT 9 / 10 — mechanical source checks
// ---------------------------------------------------------------------------

func nonTestGoFiles(t *testing.T, dir string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, m := range matches {
		if !strings.HasSuffix(m, "_test.go") {
			out = append(out, m)
		}
	}
	if len(out) == 0 {
		t.Fatalf("no Go sources found in %s", dir)
	}
	return out
}

func TestUAT09_EntryPointsUnchangedAndMatrixGated(t *testing.T) {
	// UAT 9's D8 ("no production file changed in commit 2523d65") is a fact
	// about history, not about the tree, and is deliberately not re-asserted.

	t.Run("no CLI command is hidden", func(t *testing.T) {
		for _, file := range nonTestGoFiles(t, filepath.Join("..", "cmd")) {
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if regexp.MustCompile(`\bHidden:\s*true`).Match(src) {
				t.Errorf("%s hides a command; phase 01 promised no entry point is narrowed or hidden", file)
			}
		}
	})

	t.Run("every root-table entry point is still listed", func(t *testing.T) {
		root := run(t, isolatedEnv(t.TempDir()), "--help")
		_, commands, found := strings.Cut(root.stdout, "Available Commands:")
		if !found {
			t.Fatalf("no command list in root help")
		}
		for _, name := range []string{"init", "setup", "start", "dev", "doctor", "config", "certs", "clients"} {
			if !regexp.MustCompile(`(?m)^\s+` + name + `\s`).MatchString(commands) {
				t.Errorf("command %q is missing from `gaia --help`", name)
			}
		}
	})

	t.Run("the consolidated safe/unsafe matrix test exists and its predecessors are gone", func(t *testing.T) {
		var all []byte
		tests, _ := filepath.Glob(filepath.Join("..", "daemon", "*_test.go"))
		for _, file := range tests {
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, src...)
		}
		if !bytes.Contains(all, []byte("func TestUnsafeModeStartMatrix(")) {
			t.Errorf("TestUnsafeModeStartMatrix no longer exists in the daemon package")
		}
		for _, gone := range []string{"TestStart_SafeDB_RefusesUnsafeFlag", "TestStart_UnsafeDB_RefusesSafeStart"} {
			if bytes.Contains(all, []byte(gone)) {
				t.Errorf("superseded test %s has reappeared", gone)
			}
		}
	})

	t.Run("CI runs the whole Go test tree on every push", func(t *testing.T) {
		repo := filepath.Join("..", "..", "..")
		ci, err := os.ReadFile(filepath.Join(repo, ".github", "workflows", "ci.yml"))
		if err != nil {
			t.Skipf("CI workflow not readable from this checkout: %v", err)
		}
		if !bytes.Contains(ci, []byte("make test")) {
			t.Errorf("ci.yml no longer runs `make test`")
		}
		makefile, err := os.ReadFile(filepath.Join(repo, "Makefile"))
		if err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`(?m)^test:[^\n]*\n(?:\t[^\n]*\n)*?\t[^\n]*go test \./\.\.\.`).Match(makefile) {
			t.Errorf("`make test` no longer runs `go test ./...`, so the matrix (and this suite) may not be gated")
		}
	})
}

// TestUAT10_DoctorRegistryShape asserts the design shape 01-04 D7 committed
// to: checks implement a small Checker interface, live in one closed
// package-level registry, and cannot be registered from outside the package.
//
// 01-06 D10 ("the safe/unsafe decision has no numeric threshold") is a
// property of two boolean cases and is covered behaviourally by
// TestUnsafeModeStartMatrix, whose presence UAT 9 asserts above.
func TestUAT10_DoctorRegistryShape(t *testing.T) {
	fset := token.NewFileSet()
	var (
		checkerMethods []string
		registrySize   = -1
		appended       int
		exportedAdders []string
	)
	adder := regexp.MustCompile(`(?i)^(register|add)[a-z]*check`)

	for _, file := range nonTestGoFiles(t, filepath.Join("..", "daemon")) {
		parsed, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parsing %s: %v", file, err)
		}
		for _, decl := range parsed.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Name.IsExported() && adder.MatchString(d.Name.Name) {
					exportedAdders = append(exportedAdders, d.Name.Name)
				}
				// The registry literal is extended in-package by
				// `checks = append(checks, ...)` (policy.access, from an init()).
				// Any such append must live in an unexported function.
				if d.Body == nil {
					continue
				}
				ast.Inspect(d.Body, func(n ast.Node) bool {
					assign, ok := n.(*ast.AssignStmt)
					if !ok || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
						return true
					}
					target, ok := assign.Lhs[0].(*ast.Ident)
					call, isCall := assign.Rhs[0].(*ast.CallExpr)
					if !ok || !isCall || target.Name != "checks" || len(call.Args) < 2 {
						return true
					}
					if fn, ok := call.Fun.(*ast.Ident); !ok || fn.Name != "append" {
						return true
					}
					appended += len(call.Args) - 1
					if d.Name.IsExported() {
						exportedAdders = append(exportedAdders, d.Name.Name)
					}
					return true
				})
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						iface, ok := s.Type.(*ast.InterfaceType)
						if s.Name.Name != "Checker" || !ok {
							continue
						}
						for _, m := range iface.Methods.List {
							for _, n := range m.Names {
								checkerMethods = append(checkerMethods, n.Name)
							}
						}
					case *ast.ValueSpec:
						for i, name := range s.Names {
							if name.Name != "checks" || i >= len(s.Values) {
								continue
							}
							lit, ok := s.Values[i].(*ast.CompositeLit)
							if !ok {
								t.Errorf("`checks` is not a composite literal; the registry is no longer closed")
								continue
							}
							registrySize = len(lit.Elts)
						}
					}
				}
			}
		}
	}

	sort.Strings(checkerMethods)
	if got := strings.Join(checkerMethods, ","); got != "ID,Run" {
		t.Errorf("Checker interface methods = %q, want exactly ID and Run", got)
	}
	if registrySize < 0 {
		t.Fatalf("no package-level `checks` registry literal found in the daemon package")
	}
	if total := registrySize + appended; total != len(doctorCheckIDs) {
		t.Errorf("the `checks` registry holds %d entries (%d in the literal + %d appended in-package), want %d (one per doctor check id)",
			total, registrySize, appended, len(doctorCheckIDs))
	}
	if len(exportedAdders) > 0 {
		t.Errorf("the daemon package exports check-registration functions %v; the registry must stay closed", exportedAdders)
	}
}

// ---------------------------------------------------------------------------
// UAT 11 — start interrupted between passphrase read and unlock completion
// ---------------------------------------------------------------------------

// safeEnv is an initialised production-mode (safe) installation. Safe mode is
// used for UAT 11 on purpose: its scrypt cost (N=2^17) makes the unlock window
// long enough to land a signal inside it.
type safeEnv struct {
	root string
	cfg  string
	addr string
	env  []string
}

func newSafeEnv(t *testing.T) *safeEnv {
	t.Helper()
	root := t.TempDir()
	e := &safeEnv{
		root: root,
		cfg:  filepath.Join(root, "gaia-config.yaml"),
		env:  isolatedEnv(filepath.Join(root, "home")),
	}
	e.addr, _ = freeAddr(t)
	certs := filepath.Join(root, "certs")
	if err := os.MkdirAll(certs, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, e.cfg, fmt.Sprintf(
		"daemon:\n    listen_addr: %s\n    db_file: %s\nlog:\n    file_path: %s\ntls:\n    certs_directory: %s\n",
		e.addr, filepath.Join(root, "gaia.db"), filepath.Join(root, "gaia.log"), certs), 0o600)

	passFile := filepath.Join(root, "passphrase")
	writeFile(t, passFile, safePassphrase+"\n", 0o600)
	res := run(t, e.env, "-c", e.cfg, "init", "--passphrase-file", passFile, "--auto-certs")
	if res.code != 0 {
		t.Fatalf("safe init failed (exit %d)\nstdout:\n%s\nstderr:\n%s", res.code, res.stdout, res.stderr)
	}
	return e
}

// startBlockedOnPassphrase starts the daemon with its passphrase "file" set to
// a FIFO. The daemon blocks reading it, which gives the test an exact handle
// on the moment the passphrase read completes: the instant the returned
// writer is written and closed. The watcher has been polling since before the
// process existed.
func (e *safeEnv) startBlockedOnPassphrase(t *testing.T) (d *daemonProc, fifo *os.File, w *portWatcher) {
	t.Helper()
	fifoPath := filepath.Join(t.TempDir(), "passphrase.fifo")
	if err := syscall.Mkfifo(fifoPath, 0o600); err != nil {
		t.Fatalf("mkfifo: %v", err)
	}

	w = watchPort(e.addr)
	d = spawnDaemon(t, e.env, "-c", e.cfg, "start", "--passphrase-file", fifoPath)

	// A non-blocking write-open fails with ENXIO until the daemon has the FIFO
	// open for reading, i.e. until it is inside ReadPassphraseFile.
	deadline := time.Now().Add(listenTimeout)
	for {
		f, err := os.OpenFile(fifoPath, os.O_WRONLY|syscall.O_NONBLOCK, 0)
		if err == nil {
			fifo = f
			break
		}
		if d.exited() {
			t.Fatalf("daemon exited before reading the passphrase file (exit %d)\nstderr:\n%s",
				d.cmd.ProcessState.ExitCode(), d.stderr.String())
		}
		if time.Now().After(deadline) {
			t.Fatalf("daemon never opened the passphrase file for reading: %v", err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	return d, fifo, w
}

func deliverPassphrase(t *testing.T, fifo *os.File) {
	t.Helper()
	if _, err := fifo.WriteString(safePassphrase + "\n"); err != nil {
		t.Fatalf("writing passphrase to FIFO: %v", err)
	}
	if err := fifo.Close(); err != nil {
		t.Fatalf("closing FIFO: %v", err)
	}
}

// TestUAT11_InterruptBetweenPassphraseReadAndUnlock automates the externally
// observable half of UAT 11: a start interrupted after the passphrase has been
// read but before unlock completes exits non-zero and never binds a listener.
//
// NOT automatable, and still a human/code-review judgment: "the passphrase
// buffer is wiped on that path". Nothing outside the process can observe its
// heap. SIGKILL cannot be handled, so for those cases the claim reduces to "the
// kernel reclaimed the address space". SIGTERM and SIGINT are different: `gaia
// start` installs a handler that routes them to Daemon.RequestStop, Start stops
// at its pre-listen check, the deferred `secutil.WipeBytes` in
// selfUnlockFromPassphraseFile runs on the way out, and the process exits
// 128+signal (143 / 130) instead of dying from the signal.
func TestUAT11_InterruptBetweenPassphraseReadAndUnlock(t *testing.T) {
	e := newSafeEnv(t)

	// Control run: no interrupt. Establishes (a) that nothing listens while the
	// daemon is still waiting for the passphrase, (b) that the FIFO harness
	// really does lead to a bound, unlocked daemon, and (c) how long the
	// read→listen window is on this machine.
	var window time.Duration
	t.Run("control: listener binds only after the passphrase is read and unlock completes", func(t *testing.T) {
		d, fifo, w := e.startBlockedOnPassphrase(t)

		time.Sleep(150 * time.Millisecond) // give a premature listener every chance to appear
		if w.everBound.Load() {
			t.Fatalf("a listener was bound before the passphrase file had been read")
		}

		delivered := time.Now()
		deliverPassphrase(t, fifo)
		d.waitListening(t, e.addr)
		window = time.Since(delivered)
		t.Logf("passphrase-read → listener-bound window: %s", window)

		if status := run(t, e.env, "-c", e.cfg, "status"); !strings.Contains(status.stdout, "unlocked") {
			t.Errorf("daemon is not unlocked after the control run: %q %q", status.stdout, status.stderr)
		}
		w.finish(0)
		if err := d.cmd.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		d.waitExit(t, 10*time.Second)
		if code := d.cmd.ProcessState.ExitCode(); code != 0 {
			t.Errorf("SIGTERM on a running daemon exited %d, want 0 (graceful stop)\nstderr:\n%s", code, d.stderr.String())
		}
	})
	if window == 0 {
		t.Fatal("control run did not complete; interrupt cases would be meaningless")
	}

	// Each case delivers the passphrase and then signals the daemon at a
	// fraction of the measured window, so the signal lands after the read and
	// before the listener would have been bound.
	cases := []struct {
		name     string
		sig      syscall.Signal
		fraction float64
		// wantExit is the exit code a handled signal must produce (128+signal).
		// Zero means the signal cannot be handled (SIGKILL) and the process must
		// die from it.
		wantExit int
	}{
		{"SIGKILL immediately after the read", syscall.SIGKILL, 0, 0},
		{"SIGKILL a third of the way into unlock", syscall.SIGKILL, 1.0 / 3, 0},
		{"SIGTERM immediately after the read", syscall.SIGTERM, 0, 143},
		{"SIGTERM a third of the way into unlock", syscall.SIGTERM, 1.0 / 3, 143},
		{"SIGINT (Ctrl+C) immediately after the read", syscall.SIGINT, 0, 130},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, fifo, w := e.startBlockedOnPassphrase(t)
			deliverPassphrase(t, fifo)

			time.Sleep(time.Duration(float64(window) * tc.fraction))
			if err := d.cmd.Process.Signal(tc.sig); err != nil {
				t.Fatalf("signalling the daemon: %v", err)
			}
			d.waitExit(t, 10*time.Second)

			// Keep watching for a full window afterwards: a listener that
			// outlived its process would show up here.
			bound := w.finish(window + 200*time.Millisecond)

			if d.cmd.ProcessState.Success() {
				t.Errorf("interrupted start exited 0")
			}
			if tc.wantExit == 0 {
				if ws := d.waitStatus(); !ws.Signaled() || ws.Signal() != tc.sig {
					t.Errorf("daemon did not die from %v (signaled=%v, exit=%d) — did the unlock finish before the signal landed?\nstderr:\n%s",
						tc.sig, ws.Signaled(), d.cmd.ProcessState.ExitCode(), d.stderr.String())
				}
			} else if code := d.cmd.ProcessState.ExitCode(); code != tc.wantExit {
				t.Errorf("daemon exited %d after %v, want %d — did the unlock finish before the signal landed?\nstderr:\n%s",
					code, tc.sig, tc.wantExit, d.stderr.String())
			}
			if bound {
				t.Errorf("a gRPC listener was bound on %s during an interrupted start", e.addr)
			}
			if strings.Contains(d.stdout.String()+d.stderr.String(), safePassphrase) {
				t.Errorf("passphrase content appeared in the interrupted daemon's output")
			}
		})
	}

	t.Run("the database is intact after the interrupted starts", func(t *testing.T) {
		passFile := filepath.Join(e.root, "passphrase")
		d := spawnDaemon(t, e.env, "-c", e.cfg, "start", "--passphrase-file", passFile)
		d.waitListening(t, e.addr)
		if status := run(t, e.env, "-c", e.cfg, "status"); !strings.Contains(status.stdout, "unlocked") {
			t.Errorf("daemon no longer unlocks after interrupted starts: %q %q", status.stdout, status.stderr)
		}
	})
}

// ---------------------------------------------------------------------------
// UAT 12 — the two user-facing strings 01-08 changed
// ---------------------------------------------------------------------------

// As with UAT 1, "reads as unambiguous to a first-time reader" stays a human
// call. These assertions pin the content that reading depends on, so the
// wording cannot silently regress to the pre-01-08 behaviour.
func TestUAT12_PortHelpAndNonInteractiveGuard(t *testing.T) {
	t.Run("--port help documents both the bare-port and host:port forms", func(t *testing.T) {
		help := run(t, isolatedEnv(t.TempDir()), "start", "--help")
		var portLine string
		for _, line := range strings.Split(help.stdout, "\n") {
			if strings.Contains(line, "--port") {
				portLine = line
			}
		}
		if portLine == "" {
			t.Fatalf("no --port flag in `gaia start --help`")
		}
		for _, want := range []string{"bare port", "host:port", "ALL interfaces"} {
			if !strings.Contains(portLine, want) {
				t.Errorf("--port help does not mention %q: %s", want, strings.TrimSpace(portLine))
			}
		}
	})

	t.Run("-p PORT and -p :PORT resolve identically", func(t *testing.T) {
		resolved := map[string]string{}
		for _, form := range []string{"%s", ":%s"} {
			e := newDevEnv(t)
			value := fmt.Sprintf(form, e.port)
			d := spawnDaemon(t, e.env, "start", "--unsafe", "--dir", e.dir, "--passphrase-file", e.passFile, "-p", value)
			d.waitListening(t, e.addr)

			cfg, err := os.ReadFile(e.cfg)
			if err != nil {
				t.Fatal(err)
			}
			m := regexp.MustCompile(`(?m)^\s*listen_addr:\s*"?([^"\n]+)"?\s*$`).FindSubmatch(cfg)
			if m == nil {
				t.Fatalf("no listen_addr in the generated config:\n%s", cfg)
			}
			// Normalise the per-run port away so the two forms are comparable.
			resolved[form] = strings.ReplaceAll(string(m[1]), e.port, "PORT")

			// Ended by signal rather than `gaia stop`: with a wildcard
			// listen_addr the CLI dials ":PORT" verbatim, which is outside what
			// this case asserts and was seen to time out once under load.
			_ = d.cmd.Process.Kill()
			d.waitExit(t, 10*time.Second)
		}
		if resolved["%s"] != resolved[":%s"] {
			t.Errorf("-p PORT resolved to %q but -p :PORT resolved to %q", resolved["%s"], resolved[":%s"])
		}
		if resolved["%s"] != ":PORT" {
			t.Errorf("bare port resolved to %q, want :PORT", resolved["%s"])
		}
	})

	t.Run("a malformed --port is refused before anything is bound", func(t *testing.T) {
		e := newDevEnv(t)
		for _, bad := range []string{"notaport", "127.0.0.1", "70000", "host:port:extra"} {
			w := watchPort(e.addr)
			d := spawnDaemon(t, e.env, "start", "--unsafe", "--dir", e.dir, "--passphrase-file", e.passFile, "-p", bad)
			d.waitExit(t, listenTimeout)
			bound := w.finish(100 * time.Millisecond)

			if d.cmd.ProcessState.Success() {
				t.Errorf("-p %q was accepted", bad)
			}
			stderr := d.stderr.String()
			if !strings.Contains(stderr, "invalid --port value") ||
				!strings.Contains(stderr, "bare port") || !strings.Contains(stderr, "host:port") {
				t.Errorf("-p %q: error does not explain the two accepted forms:\n%s", bad, stderr)
			}
			if bound {
				t.Errorf("-p %q: a listener was bound anyway", bad)
			}
		}
	})

	t.Run("init without a terminal names both escape hatches and no TUI internals", func(t *testing.T) {
		root := t.TempDir()
		passFile := filepath.Join(root, "passphrase")
		writeFile(t, passFile, devPassphrase+"\n", 0o600)

		res := run(t, isolatedEnv(filepath.Join(root, "home")),
			"init", "--unsafe", "--dir", filepath.Join(root, "dev"), "--passphrase-file", passFile)
		if res.code == 0 {
			t.Fatalf("init with no terminal and no certificate flag exited 0")
		}
		out := res.combined()
		for _, want := range []string{"--auto-certs", "--skip-certs", "terminal"} {
			if !strings.Contains(out, want) {
				t.Errorf("guard message does not mention %q:\n%s", want, out)
			}
		}
		for _, leak := range []string{"huh", "/dev/tty", "bubbletea", "could not open a new TTY"} {
			if strings.Contains(out, leak) {
				t.Errorf("guard message leaks TUI-library detail %q:\n%s", leak, out)
			}
		}
	})

	t.Run("init without a terminal and without a passphrase source fails usefully", func(t *testing.T) {
		root := t.TempDir()
		res := run(t, isolatedEnv(filepath.Join(root, "home")),
			"init", "--unsafe", "--dir", filepath.Join(root, "dev"), "--auto-certs")
		if res.code == 0 {
			t.Fatalf("init with no terminal and no passphrase source exited 0")
		}
		out := res.combined()
		if !strings.Contains(out, "--passphrase-file") {
			t.Errorf("error does not point at --passphrase-file:\n%s", out)
		}
		for _, leak := range []string{"huh", "/dev/tty", "could not open a new TTY"} {
			if strings.Contains(out, leak) {
				t.Errorf("error leaks TUI-library detail %q:\n%s", leak, out)
			}
		}
	})
}
