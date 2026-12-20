---
quick: 2026-12-20-splash-rework
status: complete
subsystem: tui
tags: [tui, splash, braille, demo-gif]
plan_head_before: 23971962eaa15f9dfcd1c18a5b1a6bea653c4cba
plan_head_after: f6c502efd6a38bceb8b8008fbd7a06f4edfef02a  # the last work commit; the summary commit follows it
commits: 3
key-files:
  created:
    - apps/gaia/tui/globe.go
    - apps/gaia/tui/globe_test.go
  modified:
    - apps/gaia/tui/splash.go
    - apps/gaia/tui/splash_test.go
    - apps/gaia/tui/theme.go
    - apps/gaia/tui/theme_test.go
    - apps/gaia/tui/frame.go
    - demo/gaia-demo.tape
    - demo/gaia-demo.gif
decisions:
  - The splash is a braille-dot globe above a letter-spaced lowercase name; the block letters are gone
  - harmonica stays as the easing source so go.mod, which is outside this task's files, does not change
  - One new colour token, colorSea, lives in theme.go with the others
metrics:
  duration: about 27 minutes
  completed: 2026-12-20
actuals:
  tokens: 17244   # chars/4 over the changed source files and the tape (68,976 chars); the GIF is binary and not counted
  tasks: 2
  commits: 3      # measured: git rev-list --count 2397196..f6c502e
---

# Quick task: globe splash for the TUI and a re-recorded README demo GIF

The interactive mode now opens on a small Earth drawn in braille dots that turns slowly above the
name `g a i a`, the tagline `self-hosted secret manager` and the version. It runs for 1.8 seconds
and moves on to the main menu by itself. The README demo GIF was re-recorded with it.

## What was built

### Splash (commit 3389308)

- `apps/gaia/tui/globe.go` draws the globe one braille dot at a time (2x4 dots per cell) from an
  embedded 72x36 land mask, resampled once to a one-degree grid. Land is drawn dense and sea as a
  sparse fixed lattice, so the continents read with no colour at all. Light comes from the upper
  left and fades to a dim night side. Each cell gets one colour: brand green for land, a blue for
  sea, both blended toward the background by the light.
- `apps/gaia/tui/splash.go` runs the sequence at 30 frames per second, 54 frames in all:

  | When | What |
  |------|------|
  | 0 to about 0.45 s | the globe dithers in, sweeping from the upper left |
  | from 0.45 s | the four letters of the name appear one after another |
  | from 0.85 s | the tagline fades in, then the version, settled by about 1.3 s |
  | 1.8 s | the main menu takes over |

  The globe turns 30 degrees a second the whole time and ends facing Africa and Europe. Any key
  still skips the splash and `q` still quits.
- Five layouts, chosen by terminal size: 26x13 globe (needs 28x20), 22x11 globe, a 10x5 globe
  above the text, a 10x5 globe beside the text for wide short terminals, and a single line
  `● gaia <version>` cut to the width when nothing else fits.
- `apps/gaia/tui/theme.go`: new token `colorSea`, helpers `globeColor` and `fadeInColor`, and the
  alias `paletteColor`. The unused `gradientColor` and `fadeColor` were removed. Colour literals
  still exist only in `theme.go`; the AST test that enforces it is unchanged and passes.

### Comment fix (commit b02dbeb)

`apps/gaia/tui/frame.go`: the `markGlyph` comment named the compact splash, which no longer uses it.

### Demo GIF (commit f6c502e)

- `demo/gaia-demo.tape`: the two comments that described the old spring-animated splash now
  describe the globe, and the sleep after `gaia` went from 5 s to 3.6 s (1.8 s of splash, about
  1.8 s of main menu). Flow, theme and size are unchanged.
- `demo/gaia-demo.gif`: recorded with vhs 0.11.0 from a build of 3389308, so the version shown is
  `v0.0.1-rc.16-522-g3389308`. 823,233 bytes, down from 1,034,190; 20.5 s at 25 fps, 1200x720.
- `README.md` was not changed. The alt text and the regeneration notes say nothing about the old
  splash and are still correct. No splash description exists in `apps/docs/content` or
  `documentation/`.

## Verification

| Check | Result |
|-------|--------|
| `GOWORK=off make build` | passed |
| `GOWORK=off go vet ./...` (apps/gaia) | passed |
| `GOWORK=off go test ./tui/... ./cmd/... -count=1` | passed |
| `GOWORK=off go test -race ./tui/` | passed |
| `golangci-lint run ./tui/...` | 0 issues |
| `GOWORK=off make docs-check-drift` | passed |
| `bash harness/core-value/run.sh --verify-freeze` | `freeze ok (frozen)` |

Frames were also checked by eye. Plain-text frames were dumped at 80x24, 120x36 and 40x12, and
every section of the recorded GIF (help, dev quickstart, splash, menu) was extracted to PNG and
viewed. The help output and the `gaia dev --seed` output both fit the recording and show no error.
The splash was also viewed on a light theme and at 60x18, 50x8 and 20x6.

Tests added cover: layout selection, every frame filling the terminal exactly at ten sizes,
degenerate sizes, the entrance order, a steady turn with no flicker, the block never changing size,
known land and sea points on the mask, a round disc, land reading denser than sea without colour,
and the lit side. A test also holds the splash to no longer than the one it replaced (1.83 s).

## Deviations from Plan

**1. [Rule 1 - Bug] A stale comment in a file the task did not name**
- **Found during:** the final read-through
- **Issue:** the `markGlyph` comment in `apps/gaia/tui/frame.go` said the mark is shown in the
  compact splash, which is no longer true
- **Fix:** the comment now says it is the header mark
- **Commit:** b02dbeb

Otherwise the task ran as dispatched.

## Deferred Issues

Found, not caused by this task, and not fixed:

- `golangci-lint run ./...` over the whole module reports five findings in `apps/gaia/cmd`
  (`errors.go:319,321,324` errcheck, `init.go:155` ineffassign, `certs_test.go:759` ST1008).
- `gofmt -l` lists `apps/gaia/cmd/policy_test.go`.

## Things to look at

- The globe is round at a cell shape of 1:2. In the vhs recording, where cells are about 1:1.9,
  it comes out about 6% wider than tall; in a terminal with taller cells it would be slightly tall.
- The 10x5 globe in the two small layouts is too coarse to show recognisable continents. It reads
  as a planet, not as a map.
- A version longer than 26 cells, such as a `-dirty` development build, is cut with `…`.
- The header mark is `◆` and the one-line splash uses `●`.

## Self-Check: PASSED

- FOUND: apps/gaia/tui/globe.go, apps/gaia/tui/globe_test.go, apps/gaia/tui/splash.go,
  apps/gaia/tui/splash_test.go, demo/gaia-demo.tape, demo/gaia-demo.gif
- FOUND commits: 3389308, b02dbeb, f6c502e
- Worktree clean; the throwaway frame dumper and `bin/` were removed and never committed
