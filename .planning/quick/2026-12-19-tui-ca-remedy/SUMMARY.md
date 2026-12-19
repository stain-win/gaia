---
quick: 2026-12-19-tui-ca-remedy
status: complete
plan_head_before: 1ba48bfc3b3cd75d637572db00622a48b3405e7f
plan_head_after: a485889  # the code commit; the summary commit follows it
commits: 2
---

# Quick task: RO-02, the TUI CA remedy acts on the inspected directory

Source: `.planning/phases/03-hero-deployment-core-value-proof/03-REVIEW-GAPS-2.md` (RO-02; RO-07 for the TUI message only).

## Defect

The access form inspected its "Output Directory" but the refusal over an existing CA told the user to run
`gaia certs generate --force` and `gaia certs create-server <hostname>` with no directory. Both commands act on
the config's certificates directory, and `--force` skips every inspection, so the pasted command could replace
the live CA in `/etc/gaia/certs`. A blank field gave `CertsDirectory == ""`: the guard inspected the working
directory, printed an empty directory in the message, and on a clean working directory generated into it.

## Fix (commit a485889)

- `ExistingCAMessage` (was `existingCAMessage`, exported so a cmd test can render it) names the absolute
  directory and gives both remedies with `--output-dir <dir>`, the path quoted for the shell
  (`quoteShellArg`: unquoted when only safe characters, single quotes with `'\''` on POSIX, double quotes on
  Windows). The flag is always given, also when the inspected directory is the configured one: it is correct in
  both cases and the message never has to guess which one it is.
- `--output-dir` (`-o`) is a persistent flag of `certs`, so `gaia certs generate --force --output-dir <dir>` and
  `gaia certs create-server <hostname> --output-dir <dir>` parse (verified against the real Cobra tree).
- The message states plainly: "--force replaces the CA and invalidates every certificate issued from it".
- Blank path: refused, not defaulted. The other forms of this TUI refuse a blank required field with
  "<field> is required" (`add_record_form.go`, `policy.go`); the field now has the same `Validate`
  (`validateOutputDir`) and `generateCerts` refuses too ("Enter an output directory ..."), because the form
  is only one caller. Defaulting to the configured directory was rejected: it is `/etc/gaia/certs` for most
  installs, so an empty Enter would aim the form at the live CA directory. The placeholder `./certs` stays a hint.
- `generateCerts` resolves the typed path to an absolute directory once; the directory inspected, written and
  named in the message are the same.

New message (the directory is `/srv/staging/certs`, files `ca.crt, ca.key`):

```
A CA already exists in /srv/staging/certs (ca.crt, ca.key), so no certificates were generated. Choose another output directory, or issue certificates from that CA with:
  gaia certs create-server <hostname> --output-dir /srv/staging/certs
To replace the CA deliberately (--force replaces the CA and invalidates every certificate issued from it):
  gaia certs generate --force --output-dir /srv/staging/certs
```

## Tests

- `tui/update_access_test.go`: refusal over an existing CA (five directory spellings, including a space and an
  apostrophe), resolved-directory naming for a relative path, blank and whitespace paths (nothing inspected or
  written), `validateOutputDir`, `quoteShellArg` (POSIX and Windows).
- `cmd/hints_tui_test.go` (RO-07 for this message): renders the message, splits each command line like a shell,
  resolves it in the real `rootCmd`, parses its flags with the command's own flag set, validates its positional
  arguments and requires `--output-dir` to equal the inspected directory and `--force` on `generate` only.
  `parseHint` clears and restores the shared flag `Changed` bits so other tests are not affected
  (`-shuffle=on` clean). A mutation check (dropping `--output-dir` from the generate line) makes it fail.
- RED on the old code: all five `TestGenerateCertsRefusesExistingCA` cases, `TestGenerateCertsRefusalNamesResolvedDirectory`,
  all four `TestGenerateCertsRefusesBlankOutputDirectory` cases (the empty-working-directory ones show the old code
  generating certificates into the working directory), `TestValidateOutputDir`, `TestQuoteShellArg`, and in cmd
  `TestTUIExistingCARemedyResolves` (`unknown flag: --force` on the old one-line message).

## Other callers (checked, not changed)

- `cmd/setup.go`: names no `gaia certs` command. No instance.
- `cmd/init.go`: `certsStateCAOnly` advises `gaia certs create-server localhost` (hint and summary lines). For a
  plain `gaia init` the inspected directory is the config's, which `gaia certs` uses: correct. Under
  `gaia init --unsafe --dir X` the inspected directory is `X/certs`, so the advice would act on a different one. Not
  destructive (no `--force`), unsafe mode only, and fixing it touches three strings plus the hint tests: left.
- `cmd/certs.go` `refuseExistingCA`: the "CA and database exist" message names `gaia certs create-server <hostname>`
  without `--output-dir`; when the user ran the refused command with `-o X`, the suggestion acts on the config
  directory instead of X. Not destructive; left. The "no database" message says "re-run this command with --force", which keeps the
  user's own flags: correct.
- `internal/grpcclient/client.go:65` (`gaia certs generate --force`, only ca.key present): the directory is the config's
  certificates directory and the command reads the same config; it differs only when the user passed `-c`, a general
  property of every hint. Left.

## Found, not changed

- The TUI message bar renders at most `maxMessageLines` (3) rows (`tui/frame.go`). Both the old message and the new
  one are longer than three rows on a narrow terminal, so the end of the message (the `--force` remedy) can be cut
  off. The order was chosen so the destructive remedy is the part cut first. A fix is a presentation change (a taller bar or a detail view), outside this task.

## Gates

`GOWORK=off go vet ./...` clean; `GOWORK=off go test ./... -count=1` all packages ok (cmd also with `-shuffle=on`);
`GOWORK=off make docs-check-drift` exit 0 (no help string changed, nothing regenerated); `apps/docs` `npm test`
317 pass, 0 fail.

## Deviations from the request

None. `gofmt -l` also lists `cmd/policy_test.go`, which this task did not touch.
