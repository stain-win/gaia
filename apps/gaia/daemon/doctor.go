package daemon

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
)

// CheckStatus is the verdict a single doctor check reports. There are
// exactly three verdicts (D-19): a check must never report anything else,
// and in particular must never report CheckPass for something it could not
// actually verify — that is this command's single most dangerous possible
// output (T-04-04).
type CheckStatus string

const (
	CheckPass    CheckStatus = "pass"
	CheckFail    CheckStatus = "fail"
	CheckSkipped CheckStatus = "skipped"
)

// Check ids are an immutable, published contract the moment `gaia doctor
// --json` ships (D-21) — selected at the 01-04-PLAN.md Task 1 checkpoint and
// recorded verbatim in 01-04-SUMMARY.md. Do not rename; add a new dotted id
// instead (e.g. a future cert.expiry) if a check needs to split.
const (
	CheckIDDaemonReachable  = "daemon.reachable"
	CheckIDDatabaseUnlocked = "database.unlocked"
	CheckIDCertValid        = "cert.valid"
	CheckIDCertPermissions  = "cert.permissions"
)

// DefaultDocsHost is the single source of the default docs host (D-03). The
// docs generator serializes it into apps/docs/generated/site.json so the
// docs site and `remediation.docs_url` can never disagree about the default.
const DefaultDocsHost = "https://stain-win.github.io"

// docsURLHost is the base host `remediation.docs_url` is built against. It
// starts at DefaultDocsHost, the one place the default is spelled out.
// Overridable at build time via ldflags exactly like cmd.version / cmd.
// gitCommit / cmd.buildDate (see the Makefile's -X flags for the established
// pattern — e.g. -X 'github.com/stain-win/gaia/apps/gaia/daemon.docsURLHost=
// https://docs.example.test'). The build paths (make build / cross-build,
// release workflow) validate the value against docsHostPattern before they
// inject it; docsURLFor validates it again at runtime, so a binary built by
// hand with a bad -X value never prints a URL built from it. Per the Task 1
// checkpoint decision recorded in 01-04-SUMMARY.md, only the HOST may change
// here — the path shape "/troubleshooting/<check-id>" built by docsURL below
// is locked.
var docsURLHost = DefaultDocsHost

// docsHostPattern is the shape of a docs host: a bare https origin, that is
// "https://" plus a host name (letters, digits, dots, hyphens) and an
// optional :port, with no path, query, fragment, userinfo, whitespace or
// quote. The Makefile and the release workflow carry the same expression
// (TestDocsHostPatternMatchesBuildScripts keeps them equal).
const docsHostPattern = `^https://[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?(:[0-9]{1,5})?$`

var docsHostRE = regexp.MustCompile(docsHostPattern)

// docsURL builds the immutable-shape remediation URL for a check id. See
// docsURLHost's comment for what may and may not change.
func docsURL(checkID string) string {
	return docsURLFor(docsURLHost, checkID)
}

// docsURLFor builds the remediation URL against host. A host that is not a
// bare https origin is never used: the compiled default stands in, so
// `gaia doctor` cannot print a URL whose host came from unvalidated input.
func docsURLFor(host, checkID string) string {
	return docsHostOrDefault(host) + "/troubleshooting/" + checkID
}

// DocsHost is the docs site this build points at: the host of
// `remediation.docs_url`, for text that names the site itself.
func DocsHost() string {
	return docsHostOrDefault(docsURLHost)
}

// docsHostOrDefault keeps host when it is a bare https origin.
func docsHostOrDefault(host string) string {
	if !docsHostRE.MatchString(host) {
		return DefaultDocsHost
	}
	return host
}

// Remediation is the copy-exact fix for a non-passing check: a command a
// caller can paste without editing, plus a docs URL for more context (D-21).
// Per T-04-02, Command may be built from a config-derived path or a
// caller-influenced identity (certificate Subject CN, --client), but never
// unquoted or unvalidated: every path interpolation goes through quotePath,
// and every identity interpolation goes through safeIdentity — the two
// choke points this package's remediation-building functions are required
// to use, closing the injected-command path an agent executing doctor's
// output would otherwise be exposed to.
type Remediation struct {
	Command string `json:"command"`
	DocsURL string `json:"docs_url"`
}

// CheckResult is the immutable-shape, machine-readable outcome of one check
// (D-21). Agents branch on ID, never on Message — wording may improve freely
// without breaking a consumer.
type CheckResult struct {
	ID          string       `json:"id"`
	Status      CheckStatus  `json:"status"`
	Message     string       `json:"message"`
	Remediation *Remediation `json:"remediation,omitempty"`
}

// DoctorOptions carries what a check needs to run: the loaded config (may be
// nil — checks must handle that honestly and still report a result, D-22),
// an optional client name for the --client diagnostic mode (D-18), and a
// context for checks that talk to the daemon (added in plan 05).
type DoctorOptions struct {
	Config     *config.Config
	ClientName string
	Ctx        context.Context
	// BundleDir, when set, is a service's certificate folder, as
	// `gaia clients register -o` writes it. The two certificate checks then
	// read that folder, and the checks that ask the daemon are skipped.
	BundleDir string

	// runCtx carries the shared daemon dial and GetStatus result for the
	// three daemon-dependent checks (daemon.reachable, database.unlocked,
	// policy.access), so RunChecks dials the daemon once per invocation
	// instead of once per check. Unexported: only RunChecks (same package)
	// populates it; a check that receives a nil runCtx (e.g. a direct,
	// non-RunChecks unit test call) resolves its own single-use connection
	// instead — see resolveRunContext in doctor_daemon_checks.go.
	runCtx *runContext
}

// Checker is the small internal interface every doctor check implements,
// mirroring the "-er" action-oriented, small-surface convention of
// audit.Backend. There is deliberately no exported registration function:
// the check set is extensible in code but closed as a contract (D-24) — no
// third-party plugin API.
type Checker interface {
	ID() string
	Run(ctx context.Context, opts DoctorOptions) CheckResult
}

// documentedChecker is a Checker that also documents itself (D-07): the
// troubleshooting pages `remediation.docs_url` points at are generated from
// these two methods, so the registry and its pages cannot diverge. The
// registry is typed by this interface, so a check added without a Summary and
// RemediationTemplates does not compile. Checker itself stays the small
// two-method interface the registry-shape UAT pins (ID and Run).
type documentedChecker interface {
	Checker

	// Summary is one sentence saying what the check verifies.
	Summary() string

	// RemediationTemplates lists every command shape the check can put in
	// Remediation.Command, with a <placeholder> in place of each runtime
	// value. The literal text before a template's first "<" must begin the
	// command the check actually emits (TestRemediationTemplatePrefixes), so
	// a page can never show a fix the binary would not print. Templates are
	// published on a public page: placeholders only, never a real path.
	RemediationTemplates() []string
}

// ProcedureStep is one step of a Procedure: a sentence and, where the step is a
// command, the command with a <placeholder> in place of each runtime value.
type ProcedureStep struct {
	Text    string
	Command string
}

// Procedure is a titled part of a check's troubleshooting page: a fix that takes
// several steps, or, with no steps, a case that needs text only. It is
// documentation only: doctor never prints it, so its commands are not
// remediation templates. In Title, When and a step's Text, a `backtick span` is
// rendered as code.
type Procedure struct {
	Title string
	// When is the sentence or sentences saying when the procedure applies.
	When  string
	Steps []ProcedureStep
}

// proceduralChecker is the optional interface of a check that also documents a
// procedure on its troubleshooting page.
type proceduralChecker interface {
	Procedures() []Procedure
}

// CheckInfo is the published documentation of one doctor check.
type CheckInfo struct {
	ID                   string
	Summary              string
	RemediationTemplates []string
	Procedures           []Procedure
}

// CheckCatalog returns the documentation of every registered check in
// registry order. It is built from the live registry at call time, so the
// policy.access check appended by init() is included. The returned slices are
// copies; changing them does not change the registry.
func CheckCatalog() []CheckInfo {
	catalog := make([]CheckInfo, 0, len(checks))
	for _, c := range checks {
		info := CheckInfo{
			ID:                   c.ID(),
			Summary:              c.Summary(),
			RemediationTemplates: append([]string(nil), c.RemediationTemplates()...),
		}
		if pc, ok := c.(proceduralChecker); ok {
			for _, p := range pc.Procedures() {
				p.Steps = slices.Clone(p.Steps)
				info.Procedures = append(info.Procedures, p)
			}
		}
		catalog = append(catalog, info)
	}
	return catalog
}

// checks is the fixed, ordered registry of every check `gaia doctor` runs.
// This is a slice, never a map, specifically so iteration order can never
// vary — the order here is the order RunChecks returns results in, on every
// call (must_haves.truths: "a fixed, documented order that does not vary").
// Order matches the full five-check sequence locked at the 01-04-PLAN.md
// Task 1 checkpoint: daemon.reachable, database.unlocked, cert.valid,
// cert.permissions, policy.access. The first two are appended here by plan
// 05's Task 1; policy.access is appended by an init() in
// doctor_daemon_checks.go (plan 05's Task 2), since that task's file scope
// does not include this file — see that init()'s comment.
var checks = []documentedChecker{
	daemonReachableChecker{},
	databaseUnlockedChecker{},
	certValidChecker{},
	certPermissionsChecker{},
}

// reasonNotCheckedWithBundle is the skip reason of every check that does not
// concern the folder given as DoctorOptions.BundleDir.
const reasonNotCheckedWithBundle = "not checked with --bundle"

// RunChecks runs every registered check in registry order and returns one
// CheckResult per check. It never leaves a check out and never returns a
// shorter slice than len(checks), even against a bare machine with no config,
// database, or certificates at all (D-22).
//
// With opts.BundleDir set, only the two certificate checks run. The others are
// reported as skipped and no connection is opened, so a host with no admin
// identity gets a verdict on the folder alone.
//
// It also establishes the single, shared daemon dial + GetStatus round trip
// that daemon.reachable, database.unlocked, and policy.access all need, so a
// RunChecks call dials the daemon at most once rather than once per check —
// see runContext in doctor_daemon_checks.go. The connection is closed before
// RunChecks returns; no check may retain it past its own Run call.
func RunChecks(ctx context.Context, opts DoctorOptions) []CheckResult {
	bundle := opts.BundleDir != ""
	if !bundle {
		rc := newRunContext(ctx, opts)
		if rc.conn != nil {
			defer func() { _ = rc.conn.Close() }()
		}
		opts.runCtx = rc
	}

	results := make([]CheckResult, 0, len(checks))
	for _, c := range checks {
		if bundle && c.ID() != CheckIDCertValid && c.ID() != CheckIDCertPermissions {
			results = append(results, CheckResult{ID: c.ID(), Status: CheckSkipped, Message: reasonNotCheckedWithBundle})
			continue
		}
		results = append(results, c.Run(ctx, opts))
	}
	return results
}

// certPaths resolves the caller's own configured client certificate and key
// paths, falling back to config.NewDefaultConfig()'s platform defaults when
// cfg is nil or leaves a field empty — doctor must work with no config file
// on disk at all (D-22). Both paths are returned absolute, since every
// check message must name the absolute path it inspected (assumption_delta_
// note, 01-04-PLAN.md).
func certPaths(cfg *config.Config) (certPath, keyPath string) {
	defaults := config.NewDefaultConfig()
	if cfg == nil {
		cfg = defaults
	}

	certFile := cfg.GaiaClientCertFile
	if certFile == "" {
		certFile = defaults.GaiaClientCertFile
	}
	keyFile := cfg.GaiaClientKeyFile
	if keyFile == "" {
		keyFile = defaults.GaiaClientKeyFile
	}
	certsDir := cfg.TLS.CertsDirectory
	if certsDir == "" {
		certsDir = defaults.TLS.CertsDirectory
	}

	return absPath(filepath.Join(certsDir, certFile)), absPath(filepath.Join(certsDir, keyFile))
}

// absPath resolves p to an absolute path, falling back to p unchanged if
// resolution fails (e.g. an unreadable working directory) — a relative
// message beats no message at all.
func absPath(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return abs
}

// pathSafeCharset matches a filesystem path that is already inert in a
// POSIX shell: it never needs quoting to appear literally in a
// Remediation.Command. The first character is deliberately drawn from a
// narrower set than the rest — excluding '-' — because a path segment that
// begins with '-' would otherwise be parsed as a flag by the command it is
// interpolated into (e.g. "chmod 600 -rf/x" reads -rf/x as an option
// argument, not a path). This regex is the sole definition of "inert"; a
// value that fails to match it is treated as untrusted and quoted below.
var pathSafeCharset = regexp.MustCompile(`^[A-Za-z0-9._/@:+][A-Za-z0-9._/@:+-]*$`)

// quotePath is the only route by which a filesystem path may enter a
// Remediation.Command (T-04-02). Paths are drawn from an open namespace —
// unlike a client identity (see safeIdentity in doctor_daemon_checks.go),
// any byte sequence is a legitimate filesystem path, so quoting rather than
// rejecting is the treatment that keeps the command copy-exact and
// executable on a real, if unusual, filesystem layout (see Decision 2,
// 01-07-PLAN.md).
//
// A path that already matches pathSafeCharset is returned unchanged — this
// is what keeps every legitimate, ordinary path byte-identical to the
// pre-fix output. Anything else is POSIX single-quoted, with each embedded
// single quote replaced by the standard close-quote/escaped-quote/re-open
// sequence so the value round-trips through a shell exactly as written.
//
// Adding a new Remediation that interpolates a path without calling
// quotePath reopens T-04-02 — this is the single edge whose bypass does so.
func quotePath(p string) string {
	if p != "" && pathSafeCharset.MatchString(p) {
		return p
	}
	escaped := strings.ReplaceAll(p, `'`, `'\''`)
	return "'" + escaped + "'"
}

// certValidChecker implements the cert.valid check: the caller's client
// certificate must be present, parse as a valid X.509 certificate, and sit
// inside its validity window. Presence, parse, and validity are reported
// under this single id per the Task 1 checkpoint decision — "missing"
// versus "expired" versus "unparseable" are distinguished by Message and by
// distinct Remediation.Command values, not by separate ids.
type certValidChecker struct{}

func (certValidChecker) ID() string { return CheckIDCertValid }

func (certValidChecker) Summary() string {
	return "Verifies that the client certificate exists, parses as an X.509 certificate and is inside its validity period."
}

func (certValidChecker) RemediationTemplates() []string {
	return []string{
		"gaia clients register <name> -o <certs-dir>",
		"gaia clients register <name> -o <certs-dir> --force",
	}
}

// Procedures documents the fix the templates cannot carry: `clients register`
// refuses a registered name, so a certificate or key that is lost for good
// needs a new name (D-26). It never offers the offline certificate command,
// which would leave the lost key valid. Revoking cannot be undone, so the
// reader asks the operator first, also about a client that is already revoked
// (D-22). That case points at steps of the first procedure by number.
func (certValidChecker) Procedures() []Procedure {
	return []Procedure{{
		Title: "The client is registered and its certificate or key is lost",
		When: "Ask the operator before you start: revoking cannot be undone, and a revoked name cannot be registered again. " +
			"`gaia clients register` refuses a registered name, with or without `--force`, and a revoked name " +
			"still counts as registered, so the commands above work only for a name that was never used. " +
			"Follow these steps when the certificate or key of a registered client is lost for good. " +
			"They need a working admin certificate; if the lost one is the administrator's own, " +
			"`gaia policy list` on the daemon's host prints the fix for the files that are left there.",
		Steps: []ProcedureStep{
			{
				Text: "Revoke the old client. The client API then refuses anyone who has the lost key. " +
					"If the name is also in `tls.admin_common_names`, it keeps admin access until you take " +
					"it out of that list and restart the daemon.",
				Command: "gaia clients revoke <client-name>",
			},
			{
				Text: "Register a new name with its own policy file. The paths in that policy now start " +
					"with `<new-name>/`.",
				Command: "gaia clients register <new-name> -o <certs-dir> --policy <policy-file>",
			},
			{
				Text: "Import the secrets again under the new name, because secrets belong to a client name. " +
					"The top-level key of the file is the new name.",
				Command: "gaia secrets import <secrets-file>",
			},
			{
				Text: "Point the service's mount and its certificate and key variables at the new bundle, " +
					"then restart the service.",
			},
		},
	}, {
		Title: "The client has been revoked",
		When: "The daemon answers `client has been revoked`. The revocation may be deliberate, " +
			"so ask the operator before you do anything else. If the operator wants the service back, " +
			"follow steps 2 to 4 above with a new name.",
	}, bundleNote(CheckIDCertPermissions)}
}

// bundleNote says on a certificate check's page how to run it, and the other
// certificate check, on a service's folder (D-21).
func bundleNote(otherCheckID string) Procedure {
	return Procedure{
		Title: "Check a service's certificate folder",
		When: "`gaia doctor --bundle <certs-dir>` runs this check and `" + otherCheckID + "` on the folder that " +
			"`gaia clients register -o` wrote for a service, without contacting the daemon. " +
			"It also checks that the `ca.crt` in that folder signed the certificate. " +
			"Releases up to 0.0.2 do not have the `--bundle` option.",
	}
}

func (certValidChecker) Run(_ context.Context, opts DoctorOptions) CheckResult {
	if opts.BundleDir != "" {
		return checkBundleCert(opts.BundleDir)
	}
	certPath, _ := certPaths(opts.Config)
	return checkCertValid(certPath)
}

// withRegisteredNote appends to message the warning that goes with the
// register command (D-33): doctor cannot tell a lost certificate from a client
// that was never registered, and the command works only for the second. An
// administrator name is reserved, so it cannot be registered either. The page is
// cert.valid's for both certificate checks, because the procedure is there. The
// result stays on one line: the table prints the command directly below it.
func withRegisteredNote(message string) string {
	return fmt.Sprintf("%s; a client that is already registered, or an administrator, cannot be registered again: see %s",
		message, docsURL(CheckIDCertValid))
}

// checkCertValid contains certValidChecker's logic as a standalone function
// so it is directly unit-testable against an arbitrary path.
func checkCertValid(certPath string) CheckResult {
	registerRemediation := &Remediation{
		Command: fmt.Sprintf("gaia clients register <name> -o %s", quotePath(filepath.Dir(certPath))),
		DocsURL: docsURL(CheckIDCertValid),
	}
	reRegisterRemediation := &Remediation{
		Command: fmt.Sprintf("gaia clients register <name> -o %s --force", quotePath(filepath.Dir(certPath))),
		DocsURL: docsURL(CheckIDCertValid),
	}

	info, err := certs.InspectCertificate(certPath)

	if !info.Exists {
		return CheckResult{
			ID:          CheckIDCertValid,
			Status:      CheckFail,
			Message:     withRegisteredNote(fmt.Sprintf("no certificate at %s", certPath)),
			Remediation: registerRemediation,
		}
	}
	if !info.Parsed {
		msg := fmt.Sprintf("certificate at %s could not be parsed", certPath)
		if err != nil {
			msg = fmt.Sprintf("%s: %v", msg, err)
		}
		return CheckResult{
			ID:          CheckIDCertValid,
			Status:      CheckFail,
			Message:     withRegisteredNote(msg),
			Remediation: reRegisterRemediation,
		}
	}
	if info.Expired {
		return CheckResult{
			ID:          CheckIDCertValid,
			Status:      CheckFail,
			Message:     withRegisteredNote(fmt.Sprintf("certificate at %s expired on %s", certPath, info.NotAfter.Format("2006-01-02"))),
			Remediation: reRegisterRemediation,
		}
	}
	if info.ExpiringSoon {
		// Still valid, so still a pass — this is a report, not a renewal
		// path (PRODV2-04 is out of this phase's scope per CONTEXT.md
		// Claude's Discretion).
		return CheckResult{
			ID:      CheckIDCertValid,
			Status:  CheckPass,
			Message: fmt.Sprintf("certificate at %s is valid but expires soon (%s)", certPath, info.NotAfter.Format("2006-01-02")),
		}
	}

	return CheckResult{
		ID:      CheckIDCertValid,
		Status:  CheckPass,
		Message: fmt.Sprintf("certificate at %s is valid until %s", certPath, info.NotAfter.Format("2006-01-02")),
	}
}

// certPermissionsChecker implements the cert.permissions check: the
// caller's client private key must be owner-only (no group/other bits).
type certPermissionsChecker struct{}

func (certPermissionsChecker) ID() string { return CheckIDCertPermissions }

func (certPermissionsChecker) Summary() string {
	return "Verifies that the client private key can be read by its owner only, with no group or other permission bits set."
}

func (certPermissionsChecker) RemediationTemplates() []string {
	return []string{
		"gaia clients register <name> -o <certs-dir>",
		"chmod 600 <key-file>",
	}
}

func (certPermissionsChecker) Procedures() []Procedure {
	return []Procedure{bundleNote(CheckIDCertValid)}
}

func (certPermissionsChecker) Run(_ context.Context, opts DoctorOptions) CheckResult {
	if opts.BundleDir != "" {
		return checkBundleKey(opts.BundleDir, runtime.GOOS)
	}
	_, keyPath := certPaths(opts.Config)
	return checkCertPermissions(keyPath, runtime.GOOS)
}

// checkCertPermissions contains certPermissionsChecker's logic as a
// standalone function taking goos explicitly, so the Windows-skip path is
// unit-testable without depending on the platform the test actually runs on.
func checkCertPermissions(keyPath, goos string) CheckResult {
	if goos == "windows" {
		// golang/go#70524: os.Chmod cannot express owner-only permissions on
		// Windows. Reporting pass here would be a false "everything is
		// fine" — the single most dangerous verdict this command can give
		// (T-04-04, must_haves.prohibitions, D-10 precedent).
		return CheckResult{
			ID:      CheckIDCertPermissions,
			Status:  CheckSkipped,
			Message: fmt.Sprintf("permission check skipped for %s: this operating system does not enforce owner-only file modes (golang/go#70524)", keyPath),
		}
	}

	// InspectFileMetadata performs an os.Stat only — no os.ReadFile, no PEM
	// decode, no X.509 parse — so no private key buffer is ever allocated
	// on this path (T-04-01). Do not replace this with InspectCertificate:
	// that reopens T-04-01, since it reads the file it is given.
	info, err := certs.InspectFileMetadata(keyPath)
	if err != nil {
		return CheckResult{
			ID:      CheckIDCertPermissions,
			Status:  CheckFail,
			Message: withRegisteredNote(fmt.Sprintf("could not inspect key file %s: %v", keyPath, err)),
			Remediation: &Remediation{
				Command: fmt.Sprintf("gaia clients register <name> -o %s", quotePath(filepath.Dir(keyPath))),
				DocsURL: docsURL(CheckIDCertPermissions),
			},
		}
	}

	if !info.Exists {
		return CheckResult{
			ID:      CheckIDCertPermissions,
			Status:  CheckFail,
			Message: withRegisteredNote(fmt.Sprintf("no key file at %s", keyPath)),
			Remediation: &Remediation{
				Command: fmt.Sprintf("gaia clients register <name> -o %s", quotePath(filepath.Dir(keyPath))),
				DocsURL: docsURL(CheckIDCertPermissions),
			},
		}
	}

	if info.Mode&0077 != 0 {
		return CheckResult{
			ID:      CheckIDCertPermissions,
			Status:  CheckFail,
			Message: fmt.Sprintf("key file %s has mode %#o; expected owner-only (0600)", keyPath, info.Mode),
			Remediation: &Remediation{
				Command: fmt.Sprintf("chmod 600 %s", quotePath(keyPath)),
				DocsURL: docsURL(CheckIDCertPermissions),
			},
		}
	}

	return CheckResult{
		ID:      CheckIDCertPermissions,
		Status:  CheckPass,
		Message: fmt.Sprintf("key file %s has mode %#o", keyPath, info.Mode),
	}
}

// bundleReissueCommand registers into a folder other than the service's own.
// Its folder holds a certificate, so `clients register` refuses it, and --force
// with a new name would leave two client certificates there.
const bundleReissueCommand = "gaia clients register <name> -o <new-certs-dir>"

// bundleListLimit caps the file names a message lists.
const bundleListLimit = 10

// bundleProblem says why a folder does not name one client certificate.
type bundleProblem struct {
	message string
	// command registers a service into the folder. It is empty where
	// registering cannot help.
	command string
}

func (p *bundleProblem) result(checkID string) CheckResult {
	result := CheckResult{ID: checkID, Status: CheckFail, Message: p.message}
	if p.command != "" {
		result.Message = fmt.Sprintf("%s; a name that is already registered cannot be registered again, so ask the operator first: see %s",
			p.message, docsURL(CheckIDCertValid))
		result.Remediation = &Remediation{Command: p.command, DocsURL: docsURL(checkID)}
	}
	return result
}

// printable reports whether s can go into a report as it is: valid UTF-8 with
// no control or other non-printable character. quotePath makes a path safe for
// a shell, not for the terminal that shows the command.
func printable(s string) bool {
	return utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool { return !strconv.IsPrint(r) }) < 0
}

// resolveBundle finds the certificate and key of a service's folder, as `gaia
// clients register -o` writes it: the one <name>.crt that is not ca.crt, and
// <name>.key beside it. It reads the folder's listing only. The key path is
// returned whether or not the file is there.
//
// Both paths, and the folder in every message, are printed as they are, so a
// folder or certificate name that is not printable is refused and shown quoted.
// The errors of the os calls repeat the same paths.
func resolveBundle(bundleDir string) (certPath, keyPath string, problem *bundleProblem) {
	dir := absPath(bundleDir)
	if !printable(dir) {
		return "", "", &bundleProblem{message: fmt.Sprintf("the folder path %s holds a control or non-printable character; rename the folder", strconv.Quote(dir))}
	}
	register := "gaia clients register <name> -o " + quotePath(dir)

	info, err := os.Stat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", "", &bundleProblem{message: "no folder at " + dir, command: register}
	case err != nil:
		return "", "", &bundleProblem{message: fmt.Sprintf("could not inspect %s: %v", dir, err)}
	case !info.IsDir():
		return "", "", &bundleProblem{message: dir + " is not a folder; --bundle takes the folder that holds the certificate and the key"}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "", &bundleProblem{message: fmt.Sprintf("could not read the folder %s: %v", dir, err)}
	}

	var all, clientCerts []string
	for _, entry := range entries {
		name := entry.Name()
		all = append(all, name)
		if !entry.IsDir() && name != "ca.crt" && strings.HasSuffix(name, ".crt") {
			clientCerts = append(clientCerts, name)
		}
	}
	switch len(clientCerts) {
	case 1:
		if !printable(clientCerts[0]) {
			return "", "", &bundleProblem{message: fmt.Sprintf("the certificate %s in %s has a control or non-printable character in its name; rename it and its key",
				strconv.Quote(clientCerts[0]), dir)}
		}
		certPath = filepath.Join(dir, clientCerts[0])
		return certPath, strings.TrimSuffix(certPath, ".crt") + ".key", nil
	case 0:
		holds := "the folder is empty"
		if len(all) > 0 {
			holds = "it holds " + listNames(all)
		}
		return "", "", &bundleProblem{message: fmt.Sprintf("no client certificate in %s: %s", dir, holds), command: register}
	default:
		return "", "", &bundleProblem{message: fmt.Sprintf("%d client certificates in %s (%s); --bundle checks one service, so give it that service's own folder",
			len(clientCerts), dir, listNames(clientCerts))}
	}
}

// listNames quotes file names for a message. They come from the folder, so a
// name with a line break must not add a line to the report.
func listNames(names []string) string {
	quoted := make([]string, 0, bundleListLimit)
	for _, name := range names[:min(len(names), bundleListLimit)] {
		quoted = append(quoted, strconv.Quote(name))
	}
	list := strings.Join(quoted, ", ")
	if more := len(names) - len(quoted); more > 0 {
		list += fmt.Sprintf(" and %d more", more)
	}
	return list
}

// checkBundleCert is cert.valid on a service's folder.
func checkBundleCert(bundleDir string) CheckResult {
	certPath, _, problem := resolveBundle(bundleDir)
	if problem != nil {
		return problem.result(CheckIDCertValid)
	}
	// A certificate of another user is not a bad certificate: no new one
	// would help.
	if f, err := os.Open(certPath); errors.Is(err, fs.ErrPermission) {
		return CheckResult{ID: CheckIDCertValid, Status: CheckFail, Message: fmt.Sprintf("could not read the certificate: %v", err)}
	} else if err == nil {
		_ = f.Close()
	}

	result := checkCertValid(certPath)
	// A failure carries the note written for the caller's own certificate.
	// The folder holds a certificate, so its name is in use.
	if message, failed := strings.CutSuffix(result.Message, withRegisteredNote("")); failed {
		result.Message = fmt.Sprintf("%s; this name cannot be registered again, so ask the operator, then register a new name into a new folder: see %s",
			message, docsURL(CheckIDCertValid))
		result.Remediation.Command = bundleReissueCommand
	}
	if result.Status == CheckPass {
		if problem := bundleCAProblem(certPath); problem != nil {
			return problem.result(CheckIDCertValid)
		}
	}
	return result
}

// bundleCAProblem says why the service cannot connect with the ca.crt beside
// certPath, or returns nil. No command helps: the file to copy is where the
// bundle was written.
func bundleCAProblem(certPath string) *bundleProblem {
	caPath := filepath.Join(filepath.Dir(certPath), "ca.crt")
	caPEM, err := os.ReadFile(caPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return &bundleProblem{message: fmt.Sprintf("no CA certificate at %s; copy the whole folder that 'gaia clients register -o' wrote again", caPath)}
	case err != nil:
		return &bundleProblem{message: fmt.Sprintf("could not read the CA certificate: %v", err)}
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		return &bundleProblem{message: fmt.Sprintf("the CA file %s holds no certificate; copy the whole folder that 'gaia clients register -o' wrote again", caPath)}
	}
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return &bundleProblem{message: fmt.Sprintf("could not read the certificate: %v", err)}
	}
	// checkCertValid has parsed this file, so a failure here means that it
	// changed since. Verify refuses the empty certificate.
	cert := &x509.Certificate{}
	if block, _ := pem.Decode(certPEM); block != nil {
		if parsed, err := x509.ParseCertificate(block.Bytes); err == nil {
			cert = parsed
		}
	}
	if _, err := cert.Verify(x509.VerifyOptions{Roots: roots, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		return &bundleProblem{message: fmt.Sprintf("the certificate %s does not verify against the CA in %s: %v; copy the whole folder that 'gaia clients register -o' wrote again", certPath, caPath, err)}
	}
	return nil
}

// checkBundleKey is cert.permissions on a service's folder. Like
// checkCertPermissions it looks at the key's metadata only (T-04-01).
func checkBundleKey(bundleDir, goos string) CheckResult {
	_, keyPath, problem := resolveBundle(bundleDir)
	if problem != nil {
		return problem.result(CheckIDCertPermissions)
	}
	// A missing key is known on every platform, so it is reported before the
	// Windows skip.
	info, err := certs.InspectFileMetadata(keyPath)
	if err != nil {
		return CheckResult{ID: CheckIDCertPermissions, Status: CheckFail, Message: fmt.Sprintf("could not inspect key file %s: %v", keyPath, err)}
	}
	if !info.Exists {
		return CheckResult{
			ID:     CheckIDCertPermissions,
			Status: CheckFail,
			Message: fmt.Sprintf("no key file at %s; the key is handed out once, at registration, so copy it from where the bundle was written, "+
				"or ask the operator and register a new name: see %s", keyPath, docsURL(CheckIDCertValid)),
			Remediation: &Remediation{Command: bundleReissueCommand, DocsURL: docsURL(CheckIDCertPermissions)},
		}
	}
	return checkCertPermissions(keyPath, goos)
}
