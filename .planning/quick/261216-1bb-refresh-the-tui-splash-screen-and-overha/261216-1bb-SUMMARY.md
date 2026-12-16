---
phase: quick-261216-1bb
plan: 261216-1bb
subsystem: tui
tags: [tui, bubbletea, lipgloss, theme, refactor, splash]
status: complete
requires: []
provides:
  - "Semantic AdaptiveColor palette (theme.go) with a test-enforced ban on colour literals elsewhere in package tui"
  - "One shared screen frame (frame.go) and screen registry (screens.go) used by every non-splash screen"
  - "Refreshed splash with large/compact/minimal layouts"
  - "update.go split into per-screen handler files behind a thin dispatcher"
affects: [apps/gaia/tui]
tech-stack:
  added: []
  patterns:
    - "screenSpecs registry: crumbs, help, body renderer, fill flag, update handler per screen"
    - "Frame = header, breadcrumb, body, message bar, help bar, clamped to exactly the terminal size"
    - "AST test (go/parser) gating colour construction to theme.go"
key-files:
  created:
    - apps/gaia/tui/theme.go
    - apps/gaia/tui/theme_test.go
    - apps/gaia/tui/frame.go
    - apps/gaia/tui/frame_test.go
    - apps/gaia/tui/screens.go
    - apps/gaia/tui/version.go
    - apps/gaia/tui/version_test.go
    - apps/gaia/tui/update_main.go
    - apps/gaia/tui/update_data.go
    - apps/gaia/tui/update_access.go
    - apps/gaia/tui/update_policy.go
    - apps/gaia/tui/update_test.go
  modified:
    - apps/gaia/tui/styles.go
    - apps/gaia/tui/view.go
    - apps/gaia/tui/model.go
    - apps/gaia/tui/splash.go
    - apps/gaia/tui/splash_test.go
    - apps/gaia/tui/policy.go
    - apps/gaia/tui/add_record_form.go
    - apps/gaia/tui/register_client_form.go
    - apps/gaia/tui/unlock_form.go
    - apps/gaia/tui/list_records.go
    - apps/gaia/tui/update.go
decisions:
  - "Followed D-01..D-05 and P-1..P-9 as written; deviations listed below"
metrics:
  duration: "about 1 hour"
  completed: 2026-12-16
actuals:
  tokens: 24400
  tasks: 3
  commits: 6
plan_head_before: 45c97a5519ff63d63b9db136791ca2f7e04b7142
plan_head_after: e6823ba75e45c4709a615d50cf96223eb9261069
---

# Phase quick-261216-1bb Plan 261216-1bb: Refresh TUI splash and overhaul TUI Summary

Gaia's TUI now has one light/dark palette, one shared frame for every screen, a splash that fits 80x24 and degrades on small terminals, and an `update.go` reduced to a 106-line dispatcher, all inside `apps/gaia/tui` with no feature, key-binding or dependency change.

## What was built

- **Palette (D-02).** `theme.go` holds the only colour construction in the package: semantic `lipgloss.AdaptiveColor` tokens plus `gradientColor` / `fadeColor` helpers. `styles.go` is rebased on the tokens, menus use a themed list delegate (`newMenuList`), and every huh form shares `formTheme()`. The stray pink is gone. `TestNoColourLiteralsOutsideTheme` parses the package with `go/parser` and fails on any lipgloss colour constructor or `#hex` string literal outside `theme.go`.
- **Frame (D-03).** `frame.go` renders header (mark, wordmark, version, status badge), breadcrumb, body, 1-3 reserved message rows and help bar. Output is exactly the terminal height with no row wider than the terminal at 120x40, 80x24, 60x20 and 40x12. Below 30x8 a one-line "too small" notice is shown, with no panic down to 1x1. `screens.go` is the registry (`screenSpecs`) that replaced four parallel switch statements; `View()` is now 25 lines.
- **Version (P-1).** `version.go` reads the ldflags-stamped `cmd.version` back from the binary's build info (fallback: module version, then `dev`). Only the value token is returned. The TUI previously always showed "vdev".
- **Splash (D-01).** New block-letter GAIA wordmark with a shaded horizon, tagline "Self-hosted Secret Manager", running version. Three layouts chosen by `splashLayoutFor`: large (needs 45x12), compact (needs 28x6), minimal (one line). Gradient reveal spring, then tagline/version fade, then a 500 ms hold. Any key still skips; `q`/ctrl+c still quits.
- **Structure (D-04).** `update.go` holds `Init`, `Update` and `handleGlobal`; handlers live in `update_main.go`, `update_data.go`, `update_access.go`, `update_policy.go` with bodies verbatim (checked against the characterisation commit). `keys.go` is untouched.

## Measurements

- **Splash frame count:** 110 frames at 60 fps (about 1.83 s) at both 80x24 and 40x12, against 184 (about 3.07 s) before. The test ceiling is 184.
- **Colour literals outside theme.go:** 49 lines before, 0 now.
- **update.go:** 982 lines before, 106 now.
- **Final palette (Dark / Light):**

| Token | Dark | Light |
|-------|------|-------|
| colorBrand | #10B981 | #047857 |
| colorBrandAlt | #14B8A6 | #0F766E |
| colorAccent | #FF8C00 | #C2410C |
| colorAccentMuted | #CC7000 | #9A3412 |
| colorKey | #818CF8 | #4F46E5 |
| colorSuccess | #10B981 | #047857 |
| colorWarning | #F59E0B | #B45309 |
| colorDanger | #EF4444 | #B91C1C |
| colorText | #E5E7EB | #1F2937 |
| colorTextMuted | #9CA3AF | #4B5563 |
| colorBorder | #4B5563 | #D1D5DB |
| colorSurface | #1F2937 | #F3F4F6 |
| colorSurfaceAlt | #111827 | #E5E7EB |
| colorOnFill | #111827 | #FFFFFF |
| colorOnDanger | #FFFFFF | #FFFFFF |
| colorSuccessSurface | #064E3B | #D1FAE5 |
| colorWarningSurface | #78350F | #FEF3C7 |
| colorDangerSurface | #7F1D1D | #FEE2E2 |

All values are the plan's starting values; none were adjusted.

## Commits

| Hash | Message |
|------|---------|
| 4a3ee52 | feat(261216-1bb): semantic palette and shared frame for every TUI screen |
| d6855b7 | test(261216-1bb): splash layout, frame budget and colour-literal gate (red) |
| 9ef2a11 | feat(261216-1bb): refresh splash and theme menus and forms from one palette |
| 4a7b720 | test(261216-1bb): characterise TUI screen transitions before update.go split |
| 780f79c | refactor(261216-1bb): dispatch screen updates through screenSpecs |
| e6823ba | refactor(261216-1bb): split update.go into per-screen handler files |

## Verification run

- `GOWORK=off make test`: all packages pass (exit 0).
- `go vet ./...`: clean. `golangci-lint run ./...`: 0 issues. `gofmt -l apps/gaia/tui`: empty.
- Scope: `git diff --name-only <merge-base> -- . ':!apps/gaia/tui' ':!.planning'` is empty; `go.mod`, `go.sum` and `keys.go` unchanged.
- Task 1 and Task 2 greps: 0 colour constructors outside `theme.go`, 0 pink hex values, `EchoMode(huh.EchoModePassword)` count is still 1, `harmonica` still used, tagline present.
- Verbatim-move check against the characterisation commit: no drift in any of the 19 moved handlers.
- Characterisation suite (44 subtests) passed before the split (4a7b720) and after it.
- Tracer gate (Task 1): `<verify>` re-run end to end after the commit, passed, so expansion went ahead.
- **Not done:** the Task 2 human check (run `bin/gaia` at 80x24 on a dark and a light terminal, shrink below about 60x18, confirm no pink or magenta). It is an end-of-phase human item. All layouts were checked as text dumps only; actual colour rendering was not seen.

## Deviations from Plan

### Auto-fixed / adjusted

**1. [Rule 1 - Layout bug] Policy list and detail views were sized too small for the new frame**
- **Found during:** Task 1 (rendered the viewPolicy screen at 80x24)
- **Issue:** The plan's sizing (`max(bodyH, 11)` into helpers that subtract 10 rows) left the policy detail viewport at 10 rows, which cut off everything after "Rule 1:". The helpers' 10-row reserve was calibrated for the old chrome.
- **Fix:** `policyViewSize()` returns `(max(bodyW,5), max(bodyH-1,1) + policySubModelReserve)` with the reserve constant (10) documented, so the view fills the body and leaves one row for the policy count. `resizeSubModels` sizes the policy list to `bodyH-1`. Sub-model internals untouched; the non-negative floors still hold.
- **Files modified:** apps/gaia/tui/frame.go
- **Commit:** 4a3ee52

**2. [Rule 3 - Blocking] `colorBrandAlt` unused at the Task 1 commit**
- **Issue:** golangci-lint `unused` failed because the token's first user (splash gradient) lands in Task 2.
- **Fix:** switched `policyPathStyle` to `colorBrandAlt` in Task 1 (planned for Task 2 anyway).
- **Commit:** 4a3ee52

**3. [Design call within P-7] Menu lists hide their own help line**
- The list's built-in help ("up / down / q quit / ? more") duplicated the frame's help bar. `newMenuList` calls `SetShowHelp(false)`; filtering stays disabled as before. The policy list keeps its help because its filter mode is interactive. No key binding changed.
- **Commit:** 9ef2a11

**4. [Design call] Re-fit the menus when the daemon status arrives**
- `handleGlobal`'s `statusUpdatedMsg` branch calls `resizeSubModels()` (when a size is known), because the main menu's item count changes with the daemon state and its height is derived from the item count.
- **Commit:** 780f79c

**5. [Minor additions]**
- Form theme dims the blurred field title (`Blurred.Title` uses `colorTextMuted`) so the focused field stands out.
- The splash keeps the block size constant during the fade by drawing blank caption rows until the fade starts (the old splash grew when the tagline appeared).
- Splash finishes in 110 frames rather than the roughly 120 targeted; the test ceiling of 184 is what the plan requires.
- `update_test.go` was committed once unformatted (780f79c) and fixed in e6823ba.

**6. [Process] The plan's verbatim-move verify command breaks under zsh**
- `git show "$P:apps/..."` is read by zsh as the `:a` modifier. I ran the identical command under `bash -c`; it reports no drift. The plan text itself is unchanged.

## Deferred / pre-existing defects (P-10, deliberately not fixed)

1. Global `q` / ctrl+c quit fires even while typing in a form field (so a secret or passphrase containing `q` quits the TUI mid-entry).
2. `updateCreateCerts` generates RSA keys synchronously inside `Update`, blocking the UI.
3. `updatePolicyExport` writes files synchronously inside `Update`.
4. Policy flows write `statusMessage` directly without a message type, so they always render as info banners; their text also carries its own emoji prefixes (`❌`, `⚠️`, `✓`).
5. The unused `apps/gaia/tui/table` subpackage still holds an ANSI colour (separate package, untouched).

Further observations from this pass, also not fixed:

6. `updateViewPolicy` has a `tea.WindowSizeMsg` branch that is dead code, because `handleGlobal` consumes that message first.
7. The huh forms use fixed widths (40/50/60) and are not resized with the terminal. On narrow terminals the frame clamps them, which truncates the right edge.
8. A register-client success message with long Cert/Key paths is capped at 3 message rows, so a very long Key path can be cut off. It was shown in full at the top before.
9. The plan's Task 2 human check (visual look on dark and light terminals) is still outstanding.

## Known Stubs

None.

## Threat Flags

None. No new endpoints, auth paths, file access or schema; no gRPC or daemon change. Threat mitigations covered by tests: T-1bb-01 (`TestFrameNeverRendersSecretValue`), T-1bb-02 (echo-mode guard count is 1), T-1bb-03 (`TestVersionFromBuildInfo` asserts no ldflags leakage), T-1bb-04 (`TestHeaderStatusBadge`), T-1bb-05 (`TestFrameTooSmall`, splash fit tests down to 10x3), T-1bb-07 (characterisation suite plus verbatim check).

## Self-Check: PASSED

- Created files exist: theme.go, theme_test.go, frame.go, frame_test.go, screens.go, version.go, version_test.go, update_main.go, update_data.go, update_access.go, update_policy.go, update_test.go (all under apps/gaia/tui).
- All six commits are ancestors of HEAD (`git rev-list --count 45c97a5..HEAD` is 6).
