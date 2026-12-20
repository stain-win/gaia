---
quick: 2026-12-20-tui-polish
status: complete
subsystem: tui
tags: [tui, polish, components, animation, demo-gif]
plan_head_before: 5357fedeb2dfc2e95f1d808fd11f128841ab4b6a
plan_head_after: f62a108c241d9a207d9a0f0f7592bc695fc1b114  # the last work commit; the summary commit follows it
commits: 6
key-files:
  created:
    - apps/gaia/tui/components.go
    - apps/gaia/tui/components_test.go
    - apps/gaia/tui/listitem.go
    - apps/gaia/tui/anim.go
    - apps/gaia/tui/anim_test.go
    - apps/gaia/tui/main_test.go
  modified:
    - apps/gaia/tui/theme.go
    - apps/gaia/tui/styles.go
    - apps/gaia/tui/frame.go
    - apps/gaia/tui/screens.go
    - apps/gaia/tui/view.go
    - apps/gaia/tui/model.go
    - apps/gaia/tui/update.go
    - apps/gaia/tui/update_main.go
    - apps/gaia/tui/update_data.go
    - apps/gaia/tui/update_access.go
    - apps/gaia/tui/update_policy.go
    - apps/gaia/tui/list_records.go
    - apps/gaia/tui/policy.go
    - apps/gaia/tui/add_record_form.go
    - apps/gaia/tui/unlock_form.go
    - apps/gaia/tui/register_client_form.go
    - apps/gaia/tui/frame_test.go
    - apps/gaia/tui/update_test.go
    - README.md
    - demo/gaia-demo.tape
    - demo/gaia-demo.gif
decisions:
  - Every screen is built from one set of primitives (heading, item list, form theme, table, dialog, empty state, loading state, pills, glyph set); no screen styles itself
  - The message bar grows with its message up to half the frame, so the existing-CA refusal is shown whole
  - One 30 fps tick drives all animations and is scheduled only while something moves; every animation ends on the frame a still TUI draws
  - The off-switch is NO_MOTION / REDUCE_MOTION. GAIA_TUI_NO_ANIMATION is not shipped, because a GAIA_* variable must be declared in apps/gaia/config/schema.go, which is outside this task's files
  - The globe splash (globe.go, splash.go) is untouched
metrics:
  duration: about 2 hours 15 minutes
  completed: 2026-12-20
actuals:
  tokens: 31691   # chars/4 over the added lines of the diff 5357fed..f62a108 (126,763 chars); the GIF is binary and not counted
  tasks: 6
  commits: 6      # measured: git rev-list --count 5357fed..f62a108
---

# Quick Task 2026-12-20-tui-polish: Polish the Whole TUI Summary

Every TUI screen now draws from one set of shared primitives (heading, list,
form, table, dialog, empty and loading state, pills, glyphs), the message bar
shows long safety messages whole, and five small tick-driven animations were
added with a switch that turns them off.

## Audit (from the 57 "before" screenshots)

1. Emoji in menu descriptions and policy messages broke column alignment;
   policy messages were drawn as plain info banners whatever their outcome;
   banners repeated themselves ("ERROR Error unlocking...").
2. Menu titles repeated the breadcrumb and were indented differently from
   their entries; long menus sat against the breadcrumb, short ones were
   centred.
3. Five title styles: orange list title, indigo "Gaia Secret Viewer" banner,
   plain "Clients (3)", "Policy for:", the export box title.
4. Three selection styles: a thin bar, colour only, and huh's grey thick bar.
5. Forms were centred line by line, so help and error lines floated; huh's
   own low-contrast help duplicated the frame's help bar; prompts, titles and
   widths (40/50/60) differed per form.
6. The help bar did not follow the mode: dialogs showed list keys, the policy
   view offered a filter it does not have, the policy editor said "esc cancel"
   where esc saves.
7. The message bar was capped at 3 rows: the existing-CA refusal was cut
   before either command, and the register-client result lost its key path.
8. The client table header collapsed (colour codes were counted as width), its
   rule had a fixed width, and timestamps were raw RFC 3339.
9. The record inspector had wrapping "-" separators, a duplicate "Ready" badge
   and "N keys found" bar, an unthemed filter prompt and page dots, and rows
   that did not name the namespace.
10. The policy list carried four redundant status lines, and filtering shifted
    the whole list.
11. Empty states and loading states were all different (red "No ... found",
    "No items.", bare "Loading..."); "Loading clients..." stayed on screen
    after the clients had arrived.
12. The policy template description was garbled and changed order between
    runs (map iteration).
13. The policy delete confirmation was an empty screen: its form was never
    initialised.
14. On a 60x18 terminal the add-record form was clipped at the top and bottom.
15. A wrong passphrase showed the raw gRPC wrapper text.

## What changed, per primitive

- **Heading** (`heading`, `renderHeading`): title, a right-aligned fact (count,
  client, state) and a rule with an accented part. Same column and row on every
  screen; replaces the five title styles.
- **Item list** (`itemDelegate`, `fitItemList`, `fitMenu`, `menuView`): one
  delegate and one selection bar for the five menus, both inspector lists and
  the policy list. Menus drop the blank row, then the description, before they
  would page. Filter prompt and page dots are themed.
- **Form** (`formTheme`, `newForm`, `fitForm`): one huh theme with an accent
  focus bar, one prompt, an inline error marked with a cross, one width (64,
  less on a narrow terminal). The frame sizes the form, so it scrolls to the
  focused field instead of being clipped.
- **Dialog** (`dialog`, `newDialogForm`): one bordered box, plain or danger,
  for record edit, record delete, policy delete and policy export.
- **Table** (`renderTable`): cells are measured by printed width. The client
  table shows the status column only when the daemon reports a status
  (ListClients leaves it empty today), and the time as "2006-01-02 15:04" UTC.
- **Empty and loading state** (`emptyState`, `loadingState`): one of each.
- **Pills** (`pill`, `solidPill`, `statusBadge`): daemon status, capabilities
  and client status share one set.
- **Message bar** (`renderMessageRows`): a coloured edge, a glyph, wrapped
  text; grows to as many rows as needed up to half the frame; lines that begin
  with two spaces (commands) are bold; a message that is still cut says how
  many lines are missing.
- **Help bar**: `screenSpec.helpFn` lets a screen name the keys of its current
  mode.
- **Layout** (`layoutFor`): one content column, 76 cells at most and centred,
  with the same top margin on every screen; the record inspector fills the
  width.
- **Glyphs**: one single-cell set in `components.go`; a test fails on any
  emoji or wide rune in non-test source.
- **Theme**: `colorInfo` and `colorInfoSurface` are new, for info banners.
  Existing tokens keep their values and meaning.

## Animations

All in `anim.go`, driven by `uiTickMsg` at 30 fps. `ensureTick` schedules the
tick only while `animating()` is true; `advance` stops it.

| Animation | Trigger | Length | How it stops |
|-----------|---------|--------|--------------|
| Busy globe (2 cells in the message bar; 6x3 in the record list's loading state) | a `setBusy` message, or the inspector loading | until the reply | the reply replaces the message; leaving the waiting screen also stops it |
| Status pill turn, with a spark beside it | locked to unlocked | 30 frames, 1 s | settles on the plain `UNLOCKED` pill |
| Status pill pulse | reachable to offline | 24 frames, 800 ms | settles on the plain `OFFLINE` pill |
| Selection bar glide | moving between entries of a menu | 5 frames, about 170 ms | the bar closes on the new entry |
| Message banner settle | a new message or message type | 8 frames, about 270 ms | the banner reaches its tint |
| Head shake of the unlock screen | a wrong passphrase | 8 frames, about 270 ms | offset 0; also stopped by leaving the screen |

The pill turn and the pill pulse are one animation (the status pill) with two
transitions, which makes five.

**Off-switch:** `NO_MOTION=1` or `REDUCE_MOTION=1` (any value other than
empty, `0`, `false`, `no`, `off`). No clip starts, no tick is scheduled, the
globes stand still and the splash is skipped. Documented in the README's TUI
section. `TestMain` clears both variables so the suite runs with animations
on; `TestAnimationsSettleToStillFrame` compares each settled frame with the
frame of a still TUI at four terminal sizes.

## Tests changed, and why

- `update_test.go`: the rows "policy saved after create" and "policy deleted"
  pinned `"✓ Policy created for 'svc'"` and `"✓ Policy deleted for 'svc'"`.
  The check mark is no longer part of the text; the outcome is the message
  type, and both rows now assert `msgSuccess` as well.
- `frame_test.go`: `TestFrameMessageCappedAtThreeRows` became
  `TestFrameMessageBarIsBounded`. The three-row cap was lifted on purpose. The
  new test checks more: frame size, header and help bar intact, bar at its
  cap, body keeps at least half the frame, and the "more lines" note.
- No other existing test was modified. `update_access_test.go` and
  `cmd/hints_tui_test.go` are untouched, and
  `TestFrameShowsWholeExistingCAMessage` adds a check that the frame shows the
  whole refusal, both commands included, at 100x30 and 140x40.

## Deviations from Plan

**1. [Rule 3 - Blocking] `GAIA_TUI_NO_ANIMATION` is not shipped**
- **Found during:** the full test gate
- **Issue:** `config.TestNoUndeclaredGaiaEnv` fails for any `GAIA_*` variable
  that non-test code reads and that is not declared in `config.RuntimeEnv`
  (`apps/gaia/config/schema.go`), and for any `os.Getenv` whose name is not a
  literal. That file, and the generated reference that follows from it, are
  outside this task's allowed files.
- **Fix:** the switch is `NO_MOTION` / `REDUCE_MOTION`, read by literal name.
  Nothing was done to get around the audit.
- **To add the Gaia-named switch later:** one `EnvVar` entry in
  `config.RuntimeEnv`, one more literal `os.Getenv("GAIA_TUI_NO_ANIMATION")`
  in `motionEnabled` plus the name in `noMotionEnvVars`, `make docs-generate`,
  and the README sentence.
- **Commit:** f9e569d

**2. Commit split.** The plan listed "shared primitives" and "screens" as two
commits. They are one (92475da): the new styles replace the old ones that the
old screens used, so the primitives do not build without the screens. To keep
the animations a commit of their own, 92475da carries an `anim.go` whose hooks
all return their resting value, and f9e569d replaces it. Every commit builds
and passes the tui tests.

**3. Things that were invisible and now show** (presentation fixes, no flow
change): the policy delete confirmation is drawn (its form is now
initialised); "Loading clients..." is cleared when the selector appears; gRPC
errors are shown without the "rpc error: code = ... desc =" wrapper.

**4. `bin/` is not ignored in this repository** (only `bin/guide/` is). The
binary built for the gates was removed at the end so the worktree is clean.

## Follow-ups (found, not fixed: behaviour, or outside the allowed files)

- Deleting a policy in the TUI never deletes: `newPolicyDeleteModel` copies
  `confirmed` by value, so "Yes, delete" ends in "Deletion cancelled".
- `certForm` is built once; after one run its state stays completed, so
  opening "Create New Certificates" again re-runs with the old values.
- The policy editor overwrites its validation warning with "Saving policy..."
  at once.
- The inspector's own `statusMessage` (record updated, deleted, errors) is
  never rendered.
- The add-record "submitted" view appears before the daemon has answered.
- The daemon lists clients in database key order, which differs per database;
  the policy list is sorted by name. The TUI does not re-sort.
- README, "List All Records": says secret values are "masked by default". The
  inspector shows the selected value in clear, before and after this task.
  Not changed here; the masking code was not touched.
- README, "Main Menu": still names "Manage Certificates"; the entry is
  "Manage Access".
- While "Unlocking Gaia..." is pending the unlock screen's body is blank (the
  completed form draws nothing); only the message bar shows progress.
- `apps/gaia/cmd/policy_test.go` is not gofmt-clean (already so at the base).

## Gates

- `GOWORK=off make build`: ok
- `GOWORK=off go vet ./...`: ok
- `GOWORK=off go test ./... -count=1`: 15 packages ok
- `GOWORK=off go test -race ./tui/ -count=1`: ok
- `golangci-lint run ./tui/...`: 0 issues
- `GOWORK=off make docs-check-drift`: exit 0
- `bash harness/core-value/run.sh --verify-freeze`: `freeze ok (frozen)`
- Demo GIF: 1,057,525 bytes; frames from the help, dev, splash and menu
  sections were opened and checked.

## Commits

- 92475da feat: one set of TUI primitives, and every screen on it
- 899004a fix: the record list offers only "back" while it loads
- f9e569d feat: five small animations and a switch to turn them off
- cf81994 docs: the README describes the TUI as it now looks
- e309eb1 docs: doc comments for the four policy and client views
- f62a108 docs: re-record the README demo GIF with the polished TUI

## Self-Check: PASSED

- Created files exist: components.go, components_test.go, listitem.go,
  anim.go, anim_test.go, main_test.go.
- All six commits are ancestors of HEAD.
- Only `apps/gaia/tui/**`, `README.md`, `demo/gaia-demo.tape` and
  `demo/gaia-demo.gif` differ from the base.
