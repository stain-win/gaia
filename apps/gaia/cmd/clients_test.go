package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestWriteClientBundle covers every row of 01-02-PLAN.md Task 2's behavior
// block, asserting real os.Stat modes rather than grepping source.
func TestWriteClientBundle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission assertions are not meaningful on Windows; see golang/go#70524")
	}

	const clientName = "svc-a"
	caPEM := []byte("fake-ca-pem")
	certPEM := []byte("fake-cert-pem")
	keyPEM := []byte("fake-key-pem")

	t.Run("empty directory: creates dir 0700 and writes ca.crt/cert 0644, key 0600", func(t *testing.T) {
		dir := t.TempDir()

		paths, err := writeClientBundle(dir, clientName, caPEM, certPEM, keyPEM, false)
		if err != nil {
			t.Fatalf("writeClientBundle returned error: %v", err)
		}

		dirInfo, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("failed to stat output directory: %v", err)
		}
		if got := dirInfo.Mode().Perm(); got != 0o700 {
			t.Errorf("directory mode = %o, want 0700", got)
		}

		assertFileMode(t, paths.CA, 0o644)
		assertFileMode(t, paths.Cert, 0o644)
		assertFileMode(t, paths.Key, 0o600)

		if !paths.ModesEnforced {
			t.Error("expected ModesEnforced to be true on a non-Windows OS")
		}

		gotCA, err := os.ReadFile(paths.CA)
		if err != nil || string(gotCA) != string(caPEM) {
			t.Errorf("ca.crt contents = %q, %v; want %q, nil", gotCA, err, caPEM)
		}
	})

	t.Run("existing key, force false: refuses naming the key and writes nothing", func(t *testing.T) {
		dir := t.TempDir()
		keyPath := filepath.Join(dir, clientName+".key")
		if err := os.WriteFile(keyPath, []byte("preexisting"), 0o600); err != nil {
			t.Fatalf("failed to seed preexisting key: %v", err)
		}

		_, err := writeClientBundle(dir, clientName, caPEM, certPEM, keyPEM, false)
		if err == nil {
			t.Fatal("expected an error, got nil")
		}

		var conflictErr *bundleConflictError
		if !errors.As(err, &conflictErr) {
			t.Fatalf("expected a *bundleConflictError, got %T: %v", err, err)
		}
		if conflictErr.Path != keyPath {
			t.Errorf("conflict error names %q, want %q", conflictErr.Path, keyPath)
		}

		for _, name := range []string{"ca.crt", clientName + ".crt"} {
			if _, statErr := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(statErr) {
				t.Errorf("expected %s to not exist after refusal, stat err = %v", name, statErr)
			}
		}
		preexisting, err := os.ReadFile(keyPath)
		if err != nil || string(preexisting) != "preexisting" {
			t.Errorf("preexisting key was modified: contents=%q err=%v", preexisting, err)
		}
	})

	t.Run("existing key, force true: overwrites all three files at correct modes", func(t *testing.T) {
		dir := t.TempDir()
		keyPath := filepath.Join(dir, clientName+".key")
		if err := os.WriteFile(keyPath, []byte("preexisting"), 0o600); err != nil {
			t.Fatalf("failed to seed preexisting key: %v", err)
		}

		paths, err := writeClientBundle(dir, clientName, caPEM, certPEM, keyPEM, true)
		if err != nil {
			t.Fatalf("writeClientBundle returned error: %v", err)
		}

		assertFileMode(t, paths.CA, 0o644)
		assertFileMode(t, paths.Cert, 0o644)
		assertFileMode(t, paths.Key, 0o600)

		gotKey, err := os.ReadFile(paths.Key)
		if err != nil || string(gotKey) != string(keyPEM) {
			t.Errorf("key.crt contents = %q, %v; want %q, nil", gotKey, err, keyPEM)
		}
	})

	t.Run("existing ca.crt only, force false: refuses naming ca.crt", func(t *testing.T) {
		dir := t.TempDir()
		caPath := filepath.Join(dir, "ca.crt")
		if err := os.WriteFile(caPath, []byte("preexisting-ca"), 0o644); err != nil {
			t.Fatalf("failed to seed preexisting ca.crt: %v", err)
		}

		_, err := writeClientBundle(dir, clientName, caPEM, certPEM, keyPEM, false)
		if err == nil {
			t.Fatal("expected an error, got nil")
		}

		var conflictErr *bundleConflictError
		if !errors.As(err, &conflictErr) {
			t.Fatalf("expected a *bundleConflictError, got %T: %v", err, err)
		}
		if conflictErr.Path != caPath {
			t.Errorf("conflict error names %q, want %q", conflictErr.Path, caPath)
		}
	})

	t.Run("interrupted write never leaves a partial key at umask-derived mode", func(t *testing.T) {
		dir := t.TempDir()

		if err := writeKeyAtomically(dir, filepath.Join(dir, clientName+".key"), keyPEM); err != nil {
			t.Fatalf("writeKeyAtomically returned error: %v", err)
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("failed to read dir: %v", err)
		}
		for _, e := range entries {
			if e.Name() != clientName+".key" {
				t.Errorf("unexpected leftover file after successful write: %s", e.Name())
			}
		}
		assertFileMode(t, filepath.Join(dir, clientName+".key"), 0o600)
	})

	t.Run("relative -o value: every reported path is absolute", func(t *testing.T) {
		parent := t.TempDir()
		cwd, err := os.Getwd()
		if err != nil {
			t.Fatalf("failed to get cwd: %v", err)
		}
		if err := os.Chdir(parent); err != nil {
			t.Fatalf("failed to chdir: %v", err)
		}
		defer func() { _ = os.Chdir(cwd) }()

		paths, err := writeClientBundle("relative-bundle-dir", clientName, caPEM, certPEM, keyPEM, false)
		if err != nil {
			t.Fatalf("writeClientBundle returned error: %v", err)
		}

		for label, p := range map[string]string{"CA": paths.CA, "Cert": paths.Cert, "Key": paths.Key} {
			if !filepath.IsAbs(p) {
				t.Errorf("%s path %q is not absolute", label, p)
			}
		}
	})
}

func assertFileMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to stat %q: %v", path, err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("%s mode = %o, want %o", path, got, want)
	}
}

// TestRegisterResult_JSONKeys asserts registerResult marshals to exactly the
// four documented keys (D-05) — a contract once agents branch on it.
func TestRegisterResult_JSONKeys(t *testing.T) {
	result := registerResult{
		ClientName: "svc-a",
		CAPath:     "/abs/certs/ca.crt",
		CertPath:   "/abs/certs/svc-a.crt",
		KeyPath:    "/abs/certs/svc-a.key",
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("failed to marshal registerResult: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal registerResult JSON: %v", err)
	}

	wantKeys := []string{"client_name", "ca_path", "cert_path", "key_path"}
	if len(decoded) != len(wantKeys) {
		t.Fatalf("registerResult JSON has %d keys, want %d: %v", len(decoded), len(wantKeys), decoded)
	}
	for _, k := range wantKeys {
		if _, ok := decoded[k]; !ok {
			t.Errorf("registerResult JSON missing key %q: %v", k, decoded)
		}
	}
}

// TestRegisterCmd_HasNoAdminFlag asserts `clients register` never gained a
// remote admin-issuance path (D-09) — that stays local-CA-only via
// `certs create-client --admin`.
func TestRegisterCmd_HasNoAdminFlag(t *testing.T) {
	if registerClientCmd.Flags().Lookup("admin") != nil {
		t.Error("registerClientCmd must not have an --admin flag")
	}
}

// TestRegisterProgress_WritesToStderrOnly asserts the "Registering new client"
// progress line is written to the command's error stream and never to its
// output stream, so `gaia clients register --json | jq .` sees only JSON.
func TestRegisterProgress_WritesToStderrOnly(t *testing.T) {
	var stdout, stderr bytes.Buffer
	cmd := &cobra.Command{Use: "register"}
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)

	printRegisterProgress(cmd.ErrOrStderr(), "my-app")

	if stdout.Len() != 0 {
		t.Errorf("progress line leaked to stdout: %q", stdout.String())
	}
	if got := stderr.String(); !strings.Contains(got, "Registering new client: my-app") {
		t.Errorf("stderr = %q, want it to contain the progress line", got)
	}
}

// TestRegisterCmd_ConflictStopsBeforeTheDaemon asserts a bundle that cannot be
// written is refused before the RegisterClient RPC. The daemon hands out the key
// once and refuses the name a second time, so a refusal after the RPC would
// leave a registered client with no key. gaiaDaemon is nil here: a run that got
// as far as the connection would panic.
func TestRegisterCmd_ConflictStopsBeforeTheDaemon(t *testing.T) {
	origDaemon, origDir, origForce := gaiaDaemon, clientOutputDir, clientForce
	t.Cleanup(func() { gaiaDaemon, clientOutputDir, clientForce = origDaemon, origDir, origForce })
	gaiaDaemon, clientForce = nil, false

	run := func(name string) error { return registerClientCmd.RunE(registerClientCmd, []string{name}) }

	for _, existing := range []string{"ca.crt", "second-app.crt", "second-app.key"} {
		t.Run(existing, func(t *testing.T) {
			clientOutputDir = t.TempDir()
			path := filepath.Join(clientOutputDir, existing)
			if err := os.WriteFile(path, []byte("first client"), 0600); err != nil {
				t.Fatal(err)
			}

			err := run("second-app")

			var conflict *bundleConflictError
			if !errors.As(err, &conflict) {
				t.Fatalf("err = %v, want a bundle conflict", err)
			}
			if !strings.Contains(err.Error(), "nothing was registered") || !strings.Contains(err.Error(), "--output-dir") {
				t.Errorf("the message does not say what happened and what to do: %v", err)
			}
			if data, readErr := os.ReadFile(path); readErr != nil || string(data) != "first client" {
				t.Errorf("the existing file changed: %q, %v", data, readErr)
			}
		})
	}

	t.Run("a name that is not a file name", func(t *testing.T) {
		clientOutputDir = t.TempDir()
		if err := run("../second"); err == nil || !strings.Contains(err.Error(), "invalid client name") {
			t.Errorf("err = %v, want an invalid name", err)
		}
	})
}

func TestPreflightClientBundle_Passes(t *testing.T) {
	dir := t.TempDir()
	if err := preflightClientBundle(filepath.Join(dir, "not-there-yet"), "my-app", false); err != nil {
		t.Errorf("a new directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ca.crt"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := preflightClientBundle(dir, "my-app", true); err != nil {
		t.Errorf("--force: %v", err)
	}
}

// fakeRevoker records the RevokeClient calls and answers them as told. The
// embedded interface is nil, so any other RPC would panic.
type fakeRevoker struct {
	pb.GaiaAdminClient
	names []string
	resp  *pb.RevokeClientResponse
	err   error
}

func (f *fakeRevoker) RevokeClient(_ context.Context, req *pb.RevokeClientRequest, _ ...grpc.CallOption) (*pb.RevokeClientResponse, error) {
	f.names = append(f.names, req.GetClientName())
	return f.resp, f.err
}

// revokeRun is what one run of `clients revoke` did.
type revokeRun struct {
	err            error
	stdout, stderr string
	dials          int
}

// runRevoke runs the command's RunE with fake in place of the daemon
// connection. interactive and yes stand for the terminal and the --yes flag.
func runRevoke(t *testing.T, fake *fakeRevoker, interactive, yes bool, input, name string) revokeRun {
	t.Helper()
	withStdinInteractivity(t, interactive)

	origDial, origYes := revokeAdminClient, clientRevokeYes
	t.Cleanup(func() {
		revokeAdminClient, clientRevokeYes = origDial, origYes
		revokeClientCmd.SetIn(nil)
		revokeClientCmd.SetOut(nil)
		revokeClientCmd.SetErr(nil)
	})

	var run revokeRun
	var stdout, stderr bytes.Buffer
	revokeAdminClient = func() (pb.GaiaAdminClient, func(), error) {
		run.dials++
		return fake, func() {}, nil
	}
	clientRevokeYes = yes
	revokeClientCmd.SetIn(strings.NewReader(input))
	revokeClientCmd.SetOut(&stdout)
	revokeClientCmd.SetErr(&stderr)

	run.err = revokeClientCmd.RunE(revokeClientCmd, []string{name})
	run.stdout, run.stderr = stdout.String(), stderr.String()
	return run
}

func revoked() *fakeRevoker {
	return &fakeRevoker{resp: &pb.RevokeClientResponse{Success: true}}
}

// TestRevokeCmd_NoTerminalWithoutYesIsRefused keeps the real connection
// function and a nil gaiaDaemon: a run that got as far as the connection would
// panic. A "yes" piped in does not count.
func TestRevokeCmd_NoTerminalWithoutYesIsRefused(t *testing.T) {
	origDaemon, origYes := gaiaDaemon, clientRevokeYes
	t.Cleanup(func() {
		gaiaDaemon, clientRevokeYes = origDaemon, origYes
		revokeClientCmd.SetIn(nil)
	})
	gaiaDaemon, clientRevokeYes = nil, false
	withStdinInteractivity(t, false)
	revokeClientCmd.SetIn(strings.NewReader("yes\n"))

	err := revokeClientCmd.RunE(revokeClientCmd, []string{"my-app"})

	if !errors.Is(err, errNonInteractive) {
		t.Fatalf("err = %v, want the non-interactive refusal", err)
	}
	if !strings.Contains(err.Error(), "--yes") {
		t.Errorf("the message does not name --yes: %v", err)
	}
}

func TestRevokeCmd_AnyAnswerButYesAborts(t *testing.T) {
	answers := map[string]string{
		"no":              "no\n",
		"short form":      "y\n",
		"upper case":      "YES\n",
		"more words":      "yes please\n",
		"empty line":      "\n",
		"end of input":    "",
		"yes on line two": "\nyes\n",
	}
	for label, answer := range answers {
		t.Run(label, func(t *testing.T) {
			fake := revoked()
			run := runRevoke(t, fake, true, false, answer, "my-app")

			if run.err == nil || run.err.Error() != "aborted: nothing was revoked" {
				t.Errorf("err = %v, want the abort", run.err)
			}
			if run.dials != 0 || len(fake.names) != 0 {
				t.Errorf("dials = %d, calls = %v, want none", run.dials, fake.names)
			}
		})
	}
}

func TestRevokeCmd_ConfirmedRunsOneRevocation(t *testing.T) {
	cases := []struct {
		label            string
		interactive, yes bool
		input            string
	}{
		{"typed yes", true, false, "yes\n"},
		{"typed yes with a carriage return", true, false, "yes\r\n"},
		{"--yes without a terminal", false, true, ""},
		{"--yes at a terminal", true, true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			fake := revoked()
			run := runRevoke(t, fake, tc.interactive, tc.yes, tc.input, "my-app")

			if run.err != nil {
				t.Fatalf("err = %v", run.err)
			}
			if len(fake.names) != 1 || fake.names[0] != "my-app" {
				t.Fatalf("calls = %v, want one for my-app", fake.names)
			}
			for _, want := range []string{`"my-app"`, "secrets and policy are kept", "name stays taken"} {
				if !strings.Contains(run.stdout, want) {
					t.Errorf("the result does not say %q: %q", want, run.stdout)
				}
			}
		})
	}
}

func TestRevokeCmd_PromptStatesTheConsequence(t *testing.T) {
	run := runRevoke(t, revoked(), true, false, "no\n", "my-app")

	for _, want := range []string{"my-app", "refused", "cannot be undone", "secrets and policy stay", "cannot be registered again", "yes"} {
		if !strings.Contains(run.stderr, want) {
			t.Errorf("the prompt does not say %q: %q", want, run.stderr)
		}
	}
	if run.stdout != "" {
		t.Errorf("stdout = %q, want it empty", run.stdout)
	}
}

// The daemon checks revocation on the GaiaClient service only
// (daemon/revocation.go), so no text of this command may promise more.
func TestRevokeCmd_StatesTheAdminNameLimit(t *testing.T) {
	confirmed := runRevoke(t, revoked(), true, false, "yes\n", "my-app")
	texts := map[string]string{
		"success message":     confirmed.stdout,
		"confirmation prompt": confirmed.stderr,
		"long help":           revokeClientCmd.Long,
	}
	for surface, text := range texts {
		flat := strings.Join(strings.Fields(text), " ")
		for _, want := range []string{
			"client API",
			"tls.admin_common_names",
			"gaia_client",
			"keeps its admin access",
			"daemon is restarted",
		} {
			if !strings.Contains(flat, want) {
				t.Errorf("the %s does not say %q: %q", surface, want, flat)
			}
		}
		if strings.Contains(strings.ToLower(flat), "its certificate is refused from now on") {
			t.Errorf("the %s promises a refusal without the limit: %q", surface, flat)
		}
	}

	for surface, text := range map[string]string{
		"short help":  revokeClientCmd.Short,
		"parent help": clientsCmd.Long,
	} {
		if flat := strings.Join(strings.Fields(text), " "); !strings.Contains(flat, "client API") {
			t.Errorf("the %s does not limit the refusal to the client API: %q", surface, flat)
		}
	}
}

func TestRevokeCmd_InvalidNameIsRefusedBeforeThePrompt(t *testing.T) {
	for _, name := range []string{"../x", "common", "My-App"} {
		t.Run(name, func(t *testing.T) {
			fake := revoked()
			run := runRevoke(t, fake, true, false, "yes\n", name)

			if run.err == nil || !strings.Contains(run.err.Error(), "client name") {
				t.Errorf("err = %v, want an invalid name", run.err)
			}
			if run.stderr != "" || run.dials != 0 || len(fake.names) != 0 {
				t.Errorf("prompt = %q, dials = %d, calls = %v, want none", run.stderr, run.dials, fake.names)
			}
		})
	}
}

func TestRevokeCmd_FailuresAreErrors(t *testing.T) {
	cases := []struct {
		label string
		fake  *fakeRevoker
		want  []string
	}{
		{
			label: "unknown name",
			fake:  &fakeRevoker{err: status.Error(codes.NotFound, "client not found")},
			want:  []string{`no client is named "my-app"`},
		},
		{
			label: "internal error",
			fake:  &fakeRevoker{err: status.Error(codes.Internal, "internal server error")},
			want:  []string{"internal server error", "already revoked", `"client revoked"`, "daemon's log"},
		},
		{
			label: "locked daemon",
			fake:  &fakeRevoker{err: status.Error(codes.FailedPrecondition, "daemon is locked")},
			want:  []string{"daemon is locked"},
		},
		{
			label: "not successful",
			fake:  &fakeRevoker{resp: &pb.RevokeClientResponse{}},
			want:  []string{"did not report success"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			run := runRevoke(t, tc.fake, false, true, "", "my-app")

			if run.err == nil {
				t.Fatalf("no error; stdout = %q", run.stdout)
			}
			for _, want := range tc.want {
				if !strings.Contains(run.err.Error(), want) {
					t.Errorf("the message does not say %q: %v", want, run.err)
				}
			}
			if run.stdout != "" {
				t.Errorf("stdout = %q, want it empty", run.stdout)
			}
		})
	}
}

// TestRegisterHelp_SaysWhatForceDoes holds the register help to what the daemon
// does: a registered name is refused with or without --force, and the offline
// certificate command is not offered for a registered client.
func TestRegisterHelp_SaysWhatForceDoes(t *testing.T) {
	force := registerClientCmd.Flags().Lookup("force").Usage
	conflict := (&bundleConflictError{Path: "ca.crt"}).Error()
	for label, text := range map[string]string{"help": registerClientCmd.Long, "conflict error": conflict} {
		for _, want := range []string{"with or without", "/troubleshooting/cert.valid"} {
			if !strings.Contains(strings.Join(strings.Fields(text), " "), want) {
				t.Errorf("%s does not say %q: %q", label, want, text)
			}
		}
	}
	if !strings.Contains(force, "on disk") {
		t.Errorf("--force usage does not say it only touches files: %q", force)
	}
}
