package daemon

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	"github.com/stain-win/gaia/apps/gaia/audit"
	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/internal/grpcclient"
	"github.com/stain-win/gaia/apps/gaia/internal/validation"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// reasonDaemonUnreachable is the fixed skip reason every daemon-dependent
// check uses when the shared dial fails (see runContext below), so an agent
// parsing doctor's output sees exactly one string regardless of which check
// reports it.
const reasonDaemonUnreachable = "daemon unreachable"

// runContextDialTimeout bounds both the shared GetStatus round trip and each
// daemon-dependent check's own RPC, so a check "returns within the
// DoctorOptions timeout and does not hang" (Task 1 behavior block) even when
// called directly in a test with a bare context.Background() that carries no
// deadline of its own. context.WithTimeout takes the earlier of this value
// and any deadline already on the incoming ctx, so a shorter caller-supplied
// deadline (e.g. cmd/doctor.go's 10s) is never lengthened by this constant.
const runContextDialTimeout = 5 * time.Second

// runContext is the scratch state RunChecks resolves once per invocation —
// a single dial and a single GetStatus round trip — and hands to every
// Checker.Run call via DoctorOptions' unexported runCtx field, so daemon.
// reachable, database.unlocked, and policy.access share one connection
// instead of each opening its own (Task 1's per-run connection sharing
// requirement).
type runContext struct {
	conn    *grpc.ClientConn
	address string
	// status is the daemon's own GetStatus() string ("locked" or
	// "unlocked" when running); empty when dialErr is set.
	status  string
	dialErr error
}

// newRunContext dials the daemon exactly once using the shared
// internal/grpcclient helper — never an ad-hoc grpc.NewClient — so this
// exercises the same mTLS path a real client would, and immediately issues
// one GetStatus call to learn reachability and lock state together. A nil
// opts.Config falls back to config.NewDefaultConfig(), matching every other
// doctor check's D-22 "must work with no config file on disk" contract.
func newRunContext(ctx context.Context, opts DoctorOptions) *runContext {
	cfg := opts.Config
	if cfg == nil {
		cfg = config.NewDefaultConfig()
	}
	rc := &runContext{address: cfg.Daemon.ListenAddr}

	// grpcclient.NewAdminConnection is used unconditionally: NewConnection
	// is a pure convenience alias for NewAdminConnection(cfg, nil) in this
	// codebase today (internal/grpcclient/client.go), so there is no actual
	// behavioral fallback to distinguish between the two. Doctor's own
	// connecting certificate is whatever the caller has configured — the
	// same certificate cert.valid/cert.permissions inspect — admin-marked
	// or not; NewAdminConnection works uniformly either way.
	conn, err := grpcclient.NewAdminConnection(cfg, nil)
	if err != nil {
		rc.dialErr = err
		return rc
	}

	dialCtx, cancel := context.WithTimeout(ctx, runContextDialTimeout)
	defer cancel()

	resp, err := pb.NewGaiaAdminClient(conn).GetStatus(dialCtx, &pb.GetStatusRequest{})
	if err != nil {
		rc.dialErr = err
		_ = conn.Close()
		return rc
	}

	rc.conn = conn
	rc.status = resp.GetStatus()
	return rc
}

// resolveRunContext returns opts.runCtx when RunChecks already populated it
// (the normal path), or resolves a fresh, single-use runContext otherwise —
// e.g. a test that calls a Checker's Run method directly without going
// through RunChecks. The returned cleanup func closes any connection this
// call opened; it is a no-op when reusing a shared runCtx, since RunChecks
// owns that connection's lifetime.
func resolveRunContext(ctx context.Context, opts DoctorOptions) (*runContext, func()) {
	if opts.runCtx != nil {
		return opts.runCtx, func() {}
	}
	rc := newRunContext(ctx, opts)
	cleanup := func() {}
	if rc.conn != nil {
		cleanup = func() { _ = rc.conn.Close() }
	}
	return rc, cleanup
}

// daemonReachableChecker implements the daemon.reachable check: can this
// caller establish and use a real mTLS connection to the configured daemon
// address at all.
type daemonReachableChecker struct{}

func (daemonReachableChecker) ID() string { return CheckIDDaemonReachable }

func (daemonReachableChecker) Summary() string {
	return "Verifies that this machine can open an mTLS connection to the daemon at the configured listen address."
}

func (daemonReachableChecker) RemediationTemplates() []string {
	return []string{"gaia start"}
}

func (daemonReachableChecker) Run(ctx context.Context, opts DoctorOptions) CheckResult {
	rc, cleanup := resolveRunContext(ctx, opts)
	defer cleanup()

	if rc.dialErr != nil {
		return CheckResult{
			ID:      CheckIDDaemonReachable,
			Status:  CheckFail,
			Message: fmt.Sprintf("could not reach the daemon at %s: %v", rc.address, rc.dialErr),
			Remediation: &Remediation{
				Command: "gaia start",
				DocsURL: docsURL(CheckIDDaemonReachable),
			},
		}
	}

	return CheckResult{
		ID:      CheckIDDaemonReachable,
		Status:  CheckPass,
		Message: fmt.Sprintf("daemon reachable at %s", rc.address),
	}
}

// databaseUnlockedChecker implements the database.unlocked check: is the
// daemon's database unlocked and ready to serve secrets. It never reports
// pass or fail when the daemon could not be reached at all — an unreachable
// daemon's lock state is unknown, not failing (D-19).
type databaseUnlockedChecker struct{}

func (databaseUnlockedChecker) ID() string { return CheckIDDatabaseUnlocked }

// databaseLockedRemediation is the one command database.unlocked emits. Both
// halves are compile-time constant text, so it doubles as the template the
// troubleshooting page shows.
const databaseLockedRemediation = "GAIA_PASSPHRASE_FILE=<0600-file> gaia start   # non-interactive; or: gaia unlock"

func (databaseUnlockedChecker) Summary() string {
	return "Verifies that the daemon's database is unlocked and ready to serve secrets."
}

func (databaseUnlockedChecker) RemediationTemplates() []string {
	return []string{databaseLockedRemediation}
}

func (databaseUnlockedChecker) Run(ctx context.Context, opts DoctorOptions) CheckResult {
	rc, cleanup := resolveRunContext(ctx, opts)
	defer cleanup()

	if rc.dialErr != nil {
		return CheckResult{
			ID:      CheckIDDatabaseUnlocked,
			Status:  CheckSkipped,
			Message: reasonDaemonUnreachable,
		}
	}

	switch rc.status {
	case "unlocked":
		return CheckResult{
			ID:      CheckIDDatabaseUnlocked,
			Status:  CheckPass,
			Message: "database is unlocked",
		}
	case "locked":
		return CheckResult{
			ID:      CheckIDDatabaseUnlocked,
			Status:  CheckFail,
			Message: "database is locked",
			Remediation: &Remediation{
				// Both paths are named per plan text: the non-interactive
				// mechanism an unattended caller needs, and the interactive
				// one a human at a terminal needs. Both halves are
				// compile-time constant strings — no config value or
				// argument is interpolated into this command.
				Command: databaseLockedRemediation,
				DocsURL: docsURL(CheckIDDatabaseUnlocked),
			},
		}
	default:
		return CheckResult{
			ID:      CheckIDDatabaseUnlocked,
			Status:  CheckFail,
			Message: fmt.Sprintf("unexpected daemon status %q", rc.status),
		}
	}
}

// identityPlaceholder is substituted into a Remediation.Command wherever a
// caller-influenced identity fails validation.ValidateName — see
// safeIdentity's doc comment.
const identityPlaceholder = "<name>"

// safeIdentity returns name unchanged when it validates as a legitimate
// Gaia client name (validation.ValidateName), and identityPlaceholder
// otherwise (T-04-02). Identities come from a closed, validated namespace:
// every Gaia-issued client name satisfies validation.ValidateName by
// construction, so a value that fails it is, by definition, not a
// Gaia-issued identity — substitution therefore costs no legitimate input
// (Decision 2, 01-07-PLAN.md). This is deliberately asymmetric with
// Message: the real identity, hostile or not, still belongs in the
// human-readable prose, which is never executed — only Command is a string
// a caller is invited to paste and run.
func safeIdentity(name string) string {
	if validation.ValidateName(name) != nil {
		return identityPlaceholder
	}
	return name
}

// policySetRemediation builds the "gaia policy set" fix-it Remediation
// shared by policyAccessChecker's "no policy found" and "no list
// capability" branches. Factored out as a standalone function (mirroring
// checkCertValid/checkCertPermissions' convention in doctor.go) so the
// safeIdentity choke point is directly unit-testable against a hostile
// identity without a live daemon round trip.
func policySetRemediation(identity string) *Remediation {
	return &Remediation{
		Command: fmt.Sprintf("gaia policy set %s <policy-file>", safeIdentity(identity)),
		DocsURL: docsURL(CheckIDPolicyAccess),
	}
}

// CheckIDPolicyAccess is the fifth and final id in the locked five-check
// registry order (01-04-SUMMARY.md's Task 1 checkpoint decision).
const CheckIDPolicyAccess = "policy.access"

// init appends policyAccessChecker to the fixed registry declared in
// doctor.go. This lives here (plan 05 Task 2's file scope) rather than
// editing doctor.go's checks slice literal a second time; Go runs every
// package-level var initializer — including doctor.go's `var checks =
// []Checker{...}` — before any init() func runs, so this append is always
// applied after the base four-element slice exists, preserving the locked
// registry order (daemon.reachable, database.unlocked, cert.valid,
// cert.permissions, policy.access).
func init() {
	checks = append(checks, policyAccessChecker{})
}

// policyAccessChecker implements the policy.access check: does the
// diagnosed identity's policy grant it the "list" capability.
//
// RESEARCH Open Question 1 (dedicated check-access RPC vs. reusing an
// existing one) resolves here in favor of reuse, but not literally via
// GaiaClient.ListSecrets as the plan's action text first suggests: neither
// GaiaClient.ListSecrets nor GaiaAdmin.ListSecrets performs any
// capability-based authorization check today (verified by reading
// grpc_service.go and daemon_secrets.go — only GetSecret calls
// policyStore.CheckPermission). Making ListSecrets capability-aware would be
// a behavior change to a production, already-shipped RPC affecting every
// consuming application, not just this diagnostic tool — squarely a Rule 4
// architectural change this plan's own threat model (T-05-04) does not
// authorize. mTLS identity-binding compounds this: doctor cannot literally
// re-authenticate as a --client-named identity without that identity's
// private key, so a single mechanism had to work for both the default
// (caller's own identity) and --client cases regardless.
//
// GetPolicy is used instead: it is an existing, unmodified, admin-scoped RPC
// (no new RPC, no new proto field — satisfying the unchanged-RPC-count
// acceptance criterion) that already exists for exactly this purpose —
// reading a client's policy document — and, per T-05-03's own
// no-secret-value constraint, it discloses strictly less than a
// ListSecrets-based probe would (only capability grants, never namespace or
// secret names). The probe is still attributed via the diagnostic origin
// marker exactly as D-23 requires; the marker mechanism is RPC-agnostic. See
// the plan SUMMARY for the full resolution and the honest boundary of what
// the marker proves.
type policyAccessChecker struct{}

func (policyAccessChecker) ID() string { return CheckIDPolicyAccess }

func (policyAccessChecker) Summary() string {
	return "Verifies that the diagnosed client has a policy that grants the list capability."
}

func (policyAccessChecker) RemediationTemplates() []string {
	return []string{
		"gaia policy set <client-name> <policy-file>",
		"gaia clients register <name> -o <certs-dir>",
	}
}

func (policyAccessChecker) Run(ctx context.Context, opts DoctorOptions) CheckResult {
	rc, cleanup := resolveRunContext(ctx, opts)
	defer cleanup()

	if rc.dialErr != nil {
		return CheckResult{
			ID:      CheckIDPolicyAccess,
			Status:  CheckSkipped,
			Message: reasonDaemonUnreachable,
		}
	}
	if rc.status != "unlocked" {
		return CheckResult{
			ID:      CheckIDPolicyAccess,
			Status:  CheckSkipped,
			Message: fmt.Sprintf("policy access cannot be evaluated: database is %s", rc.status),
		}
	}

	identity := opts.ClientName
	diagnosingCaller := identity == ""
	if diagnosingCaller {
		id, err := callerIdentity(opts.Config)
		if err != nil {
			return CheckResult{
				ID:      CheckIDPolicyAccess,
				Status:  CheckFail,
				Message: fmt.Sprintf("could not determine the caller's own identity: %v", err),
				Remediation: &Remediation{
					Command: "gaia clients register <name> -o <dir>",
					DocsURL: docsURL(CheckIDPolicyAccess),
				},
			}
		}
		identity = id
	}

	probeCtx, cancel := context.WithTimeout(ctx, runContextDialTimeout)
	defer cancel()
	// The diagnostic origin marker is attribution metadata ONLY (D-23). It
	// is client-supplied and therefore attacker-controllable; the audit
	// interceptor that reads it (apps/gaia/audit/interceptor.go) never lets
	// it influence any authorization decision — see audit.OriginDiagnostic's
	// doc comment for the exact, honest boundary of what this proves.
	// audit.OriginMetadataKey is the exact "gaia-origin" gRPC metadata key
	// (see apps/gaia/audit/entry.go) the interceptor reads on the way in.
	probeCtx = metadata.AppendToOutgoingContext(probeCtx, audit.OriginMetadataKey, audit.OriginDiagnostic)

	resp, err := pb.NewGaiaAdminClient(rc.conn).GetPolicy(probeCtx, &pb.GetPolicyRequest{ClientName: identity})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return CheckResult{
				ID:          CheckIDPolicyAccess,
				Status:      CheckFail,
				Message:     fmt.Sprintf("no policy found for %s", identity),
				Remediation: policySetRemediation(identity),
			}
		}
		return CheckResult{
			ID:      CheckIDPolicyAccess,
			Status:  CheckFail,
			Message: fmt.Sprintf("policy access for %s could not be verified: %v", identity, err),
		}
	}

	hasList := false
	for _, rule := range resp.GetPolicy().GetRules() {
		for _, capability := range rule.GetCapabilities() {
			if capability == "list" {
				hasList = true
			}
		}
	}
	if !hasList {
		return CheckResult{
			ID:          CheckIDPolicyAccess,
			Status:      CheckFail,
			Message:     fmt.Sprintf("%s has a policy but no rule grants the 'list' capability", identity),
			Remediation: policySetRemediation(identity),
		}
	}

	label := identity
	if diagnosingCaller {
		label = identity + " (the caller's own configured identity)"
	}
	return CheckResult{
		ID:      CheckIDPolicyAccess,
		Status:  CheckPass,
		Message: fmt.Sprintf("%s is permitted to list secrets", label),
	}
}

// callerIdentity reads the Subject Common Name from the caller's own
// configured client certificate — the same file cert.valid/cert.permissions
// already inspect via certPaths — so the default (no --client) policy.access
// diagnosis targets exactly the identity D-18 and the assumption_delta_note
// specify: resolved from tls.certs_directory plus gaia_client_cert_file /
// gaia_client_key_file, never from a --client name and never from a
// register -o bundle destination.
func callerIdentity(cfg *config.Config) (string, error) {
	certPath, _ := certPaths(cfg)

	pemBytes, err := os.ReadFile(certPath)
	if err != nil {
		return "", fmt.Errorf("failed to read %s: %w", certPath, err)
	}
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return "", fmt.Errorf("failed to decode PEM block in %s", certPath)
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("failed to parse certificate %s: %w", certPath, err)
	}
	return cert.Subject.CommonName, nil
}
