package daemon

import (
	"context"
	"fmt"
	"time"

	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/internal/grpcclient"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"google.golang.org/grpc"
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
				Command: "GAIA_PASSPHRASE_FILE=<0600-file> gaia start   # non-interactive; or: gaia unlock",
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
