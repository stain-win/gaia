---
quick: 2026-12-20-tui-policy-delete
status: complete
subsystem: tui
tags: [tui, policy, huh, bugfix]
plan_head_before: e311d55051ce346b5c419c7663fa73c35ce11d53
plan_head_after: 476d41cf9ba8b222cbf99150ab0dff4bd72b66b1  # the work commit; the summary commit follows it
commits: 1
actuals:
  tokens: 4110   # chars/4 over the realized diff (16439 chars)
  tasks: 4
  commits: 1
key-files:
  created:
    - apps/gaia/tui/policy_delete_test.go
  modified:
    - apps/gaia/tui/policy.go
    - apps/gaia/tui/update_policy.go
key-decisions:
  - "The delete handler forwards every message to the confirmation form and reads the answer with GetBool(\"confirm\"), the way the record delete dialog does"
  - "A completed confirmation form is not updated again, so a key pressed while the daemon call is in flight cannot send the delete twice"
  - "Esc keeps its behaviour (back to the Policies menu, message bar cleared); it does not print \"Deletion cancelled\""
coverage:
  - id: D1
    description: "Answering Yes (y, or moving to Yes and pressing enter) in the policy delete dialog sends DeletePolicy once and ends in \"Policy deleted for '<client>'\" (success)"
    verification:
      - kind: integration
        ref: "apps/gaia/tui/policy_delete_test.go#TestPolicyDeleteDialog"
        status: pass
      - kind: integration
        ref: "apps/gaia/tui/policy_delete_test.go#TestPolicyDeleteDialogSendsDeleteOnce"
        status: pass
      - kind: e2e
        ref: "vhs after-yes.tape against a throwaway unsafe dev daemon, then gaia policy list / get (scratchpad, see End to end)"
        status: pass
    human_judgment: false
  - id: D2
    description: "Answering No (n, or enter on the default), or esc, sends no delete; No ends in \"Deletion cancelled\"; the dialog opens on \"No, cancel\""
    verification:
      - kind: integration
        ref: "apps/gaia/tui/policy_delete_test.go#TestPolicyDeleteDialog"
        status: pass
      - kind: e2e
        ref: "vhs after-no.tape, then gaia policy get (scratchpad, see End to end)"
        status: pass
    human_judgment: false
  - id: D3
    description: "A confirmed delete that cannot reach the daemon closes the dialog with an error message"
    verification:
      - kind: integration
        ref: "apps/gaia/tui/policy_delete_test.go#TestPolicyDeleteDialogReportsDaemonError"
        status: pass
    human_judgment: false
duration: 25min
completed: 2026-12-20
---

# Quick task: deleting a policy in the TUI never deletes

**The policy delete dialog now deletes on Yes: its handler feeds the huh form every message (not only keys) and reads the answer from the form instead of a by-value copy.**

## Cause, confirmed

The report named one cause. There were two, stacked, and the first one hid the second:

1. **The form was fed key presses only.** `updateDeletePolicy` called `form.Update` inside `case tea.KeyMsg`. huh completes a form with its own follow-up messages (`nextFieldMsg`, then `nextGroupMsg`), which arrive after the key press. They were dropped, so the form never reached `StateCompleted`. In the real TUI the dialog simply stayed open on `y` and on enter; only esc left it. It did not print "Deletion cancelled".
2. **The reported cause.** `newPolicyDeleteModel` bound the confirm field to a local `confirmed` and copied it by value into the struct (`confirmed: confirmed`); the handler read the struct field, which stayed false. With defect 1 fixed alone, Yes ended in "Deletion cancelled" and no delete was sent.

Evidence for each step is in the RED outputs below and in the pre-fix recording.

## Why the old test missed it

`TestUpdatePolicyFlow` has no daemon fake. Its row "policy deleted" puts the model on the delete screen and sends `policyDeletedMsg{clientName: "svc"}` by hand, so it only tests how the result message is displayed. It never builds the dialog, never sends a key to the form and never runs a command. The row still passes and is unchanged.

## RED

Recorded before any production change (`/private/tmp/claude-501/s/105929323421/scratchpad/poldel/red.txt`), for the case "y deletes":

```
policy_delete_test.go:293: DeletePolicy calls = [], want ["svc"]
policy_delete_test.go:296: screen = 14, want the Policies menu (6)
policy_delete_test.go:299: message = "Confirm deletion for 'svc'", want "Policy deleted for 'svc'"
```

The "No" cases failed the same way (screen 14, message still "Confirm deletion for 'svc'"): the dialog never closed.

With only the message forwarding fixed (`/private/tmp/claude-501/s/105929323421/scratchpad/poldel/red-step2-forwarding-only.txt`):

```
policy_delete_test.go:293: DeletePolicy calls = [], want ["svc"]
policy_delete_test.go:299: message = "Deletion cancelled", want "Policy deleted for 'svc'"
```

## Fix

- `apps/gaia/tui/update_policy.go` — `updateDeletePolicy`: the form block moved out of `case tea.KeyMsg`, so every message that is not esc, `policyLoadedMsg` or `policyDeletedMsg` reaches the form. The answer is read with `f.GetBool("confirm")`. A form that is no longer in `StateNormal` is not updated again.
- `apps/gaia/tui/policy.go` — the `confirmed` struct field and its by-value copy are gone. The local bound variable stays, as in the record delete dialog; it gives the dialog its starting answer, "No, cancel".

No wording, layout or other flow changed.

## Tests added (`apps/gaia/tui/policy_delete_test.go`)

The tests drive the dialog the way the Bubble Tea runtime does: each key goes through `model.Update`, every returned command is run and its message fed back (batches and sequences unpacked, animation ticks dropped). The daemon is an in-process `GaiaAdmin` gRPC server over mTLS with throwaway ECDSA certificates in `t.TempDir()`; it records `DeletePolicy` calls. The dialog is opened by the production path (`policyLoadedMsg` while "delete" is pending).

- `TestPolicyDeleteDialog` (7 cases): `y`; left then enter; enter on the default; `n`; left, right, enter; esc; left then esc.
- `TestPolicyDeleteDialogSendsDeleteOnce`: keys pressed between the answer and the daemon's reply send nothing; exactly one `DeletePolicy` call. Checked against a mutation: without the guard the test fails with two calls.
- `TestPolicyDeleteDialogReportsDaemonError`: a confirmed delete with no usable admin certificate closes the dialog with an error.

## Same pattern elsewhere: checked, none found

Both defect classes were checked for every huh form in the package.

| Form | Bound value | Answer read by | Messages forwarded | Verdict |
|------|-------------|----------------|--------------------|---------|
| record delete (`list_records.go`) | local `confirmed` | `GetBool("confirm")` | all | fine |
| record edit (`list_records.go`) | `&m.editValue` on a pointer model | `GetString("value")` | all | fine |
| add record (`add_record_form.go`) | locals | `GetString` | all | fine |
| register client (`register_client_form.go`) | local | `GetString` | all | fine |
| unlock (`unlock_form.go`) | local | `GetString` | all | fine |
| create certificates (`model.go`, `update_access.go`) | `&m.caName` and three more | `GetString` | all | fine; the bound fields are never read |
| policy client selector (`policy.go`, `update_policy.go`) | local `selected` | `GetString("client")` | all | fine |
| policy template (`policy.go`) | `&m.selectedTemplate` on `*policyEditorModel` | the field, through the same pointer | all | fine: a real pointer binding |
| policy rule (`policy.go`) | `&rule.Path`, `&rule.Description`, `selectedCaps`, all pointers held by the editor | the same pointers | all | fine |
| policy export | no huh form (keys `j` / `y`) | - | - | not applicable |

The policy delete dialog was the only form with either defect.

## End to end

Everything is under `/private/tmp/claude-501/s/105929323421/scratchpad/poldel/`. A throwaway unsafe dev daemon (`gaia init --unsafe` then `gaia start --unsafe`, `dev/` in that folder, 127.0.0.1:57431, checked free first) held one throwaway client, `poldel-app`, whose policy (2 rules) was created by registration. vhs 0.11.0 downloaded nothing.

| Step | Recording | Result |
|------|-----------|--------|
| Pre-fix binary (built from e311d55): `y`, then left and enter | `before.tape`, `before-01-confirm.png` … `before-04-after-enter-on-yes.png` | dialog stays open every time; `cli-01-after-before-tape.txt`: policy still listed |
| Fixed binary, enter on the default (No) | `after-no.tape`, `after-no-01-confirm.png`, `after-no-02-result.png` | "Deletion cancelled"; `cli-02-after-no.txt`: `policy list` and `policy get` still show 2 rules |
| Fixed binary, left then enter (Yes) | `after-yes.tape`, `after-yes-01-confirm.png`, `after-yes-02-yes-selected.png`, `after-yes-03-result.png` | "Policy deleted for 'poldel-app'" (success); `cli-03-after-yes.txt`: `policy list` prints "No policies configured.", `policy get poldel-app` fails with NotFound |

The daemon (pid 17296, started by this task) was stopped by pid; port 57431 is free. No `gaia secrets delete`, no `gaia clients revoke`, no Docker.

## Gates

| Gate | Result |
|------|--------|
| `GOWORK=off make build` | exit 0 |
| `GOWORK=off go vet ./...` | exit 0 |
| `GOWORK=off go test ./... -count=1` | exit 0, 15 packages ok |
| `GOWORK=off go test -race ./tui/ -count=1` | exit 0 |
| `golangci-lint run ./tui/...` (2.11.1) | 0 issues |
| `GOWORK=off make docs-check-drift` | exit 0 |
| `bash harness/core-value/run.sh --verify-freeze` | `freeze ok (frozen)` |

## Task Commits

1. **Test and fix** - `476d41c` (fix)

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] The form never completed: a second cause in front of the reported one**
- **Found during:** the RED run
- **Issue:** the handler gave the form key presses only, so it could not complete; the reported by-value copy was unreachable until this was fixed.
- **Fix:** forward every message to the form.
- **Files modified:** `apps/gaia/tui/update_policy.go`
- **Commit:** 476d41c

**2. [Rule 2 - Missing critical] Guard against sending the delete twice**
- **Found during:** the fix
- **Issue:** once every message reaches the handler, a key pressed while the delete is in flight would find the form completed and send `DeletePolicy` again.
- **Fix:** a form that is not in `StateNormal` is not updated again; the daemon's reply closes the dialog.
- **Files modified:** `apps/gaia/tui/update_policy.go`
- **Commit:** 476d41c

### Departure from the task text

The task asked the test to assert that esc ends in "Deletion cancelled". Esc on this screen clears the message bar and returns to the Policies menu, like esc on the other policy screens, and the task also says not to change other flows. The test pins the existing esc behaviour (no delete call, Policies menu, empty message). Changing esc to print "Deletion cancelled" is a one-line change if wanted.

**Total deviations:** 2 auto-fixed (1 bug, 1 missing critical), 1 departure from the task text.

## Issues Encountered

- Two CLI calls during the end-to-end setup (`clients register poldel-app`, `policy list`) were sent with a mis-quoted `-c` value (zsh does not split an unquoted variable). The CLI silently fell back to the platform default configuration and dialled 127.0.0.1:50051, where nothing was listening; both failed with "connection refused". The default Gaia database, certificates and log on this machine are unmodified (their timestamps are from August, February and 11 December). The calls were repeated correctly against the throwaway daemon.
- `gaia start --unsafe` on an empty directory did not initialise it ("initial setup not complete, run 'gaia init' first"); `gaia init --unsafe --auto-certs --passphrase-file` was run first. CLAUDE.md describes auto-initialisation for `gaia start --unsafe`; `gaia dev` is the command that does it.

## Open observations (not changed)

- While a confirmed delete waits for the daemon, the dialog box is drawn empty (huh draws nothing for a completed form) above the busy message "Deleting policy for '<client>'...". Against a local daemon this lasts milliseconds; against a slow one it would be visible.
- If esc is pressed during that wait, the reply arrives on the Policies menu, which does not handle `policyDeletedMsg`, so neither the success nor an error is shown. The delete itself still happens.
- `gaia -c <path that does not exist>` falls back to the default configuration without an error.
- The Select Client step lists `common` beside real clients.

## Self-Check: PASSED

- `apps/gaia/tui/policy_delete_test.go` exists; `476d41c` is an ancestor of HEAD.
- Worktree clean after the summary commit; `bin/` removed.
