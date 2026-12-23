---
quick: 2026-12-23-tui-settings
status: complete
subsystem: tui
tags: [tui, settings, config]
key-files:
  created:
    - apps/gaia/config/edit.go
    - apps/gaia/config/edit_test.go
    - apps/gaia/tui/settings.go
    - apps/gaia/tui/settings_test.go
  modified:
    - apps/gaia/config/config.go
    - apps/gaia/cmd/root.go
    - apps/gaia/tui/{model,screens,frame,update,update_main,tui}.go
    - README.md
key-decisions:
  - "Five settings are editable: refresh interval, request timeout, log level, certificate validity, CA validity. TestSettingsEditableSet pins the set"
  - "Network exposure, file locations, extra admin names and auditing are read-only, each with its reason on screen"
  - "A save changes one line of the config file in place; config.Save would drop comments and write environment overrides into the file"
  - "The screen never creates a config file: one owned by the editing user could stop a daemon that runs as another user from starting"
  - "No proto, daemon or config-format change; the screen shows the configuration of its own terminal, not the running daemon's"
---

# Quick task: a Settings screen in the TUI

**Main Menu › Settings lists 15 settings with their value and source (default, file, env) and edits the five that are safe to change from a terminal.**

It was made without the GSD commands, which were not available in the session.

## How a save is kept safe

`config.SetFileValue` splices the new value into the file's text, then reads the edited text back. Unless it means exactly the old configuration with that one key changed, nothing is written. The write is in place, so owner, mode, symlinks and bind mounts survive, and a failed write puts the old content back.

`TestSettingsCoverTheSchema` fails when a config key is neither on the screen nor in `settingsLeftOut`.

## Left out

`daemon.timeout`, `log.max_size_mb`, `log.max_backups`, `log.max_age_days`, `tls.key_algorithm` and `tls.key_size`, because nothing reads them, and the five certificate file names inside the certificates directory.

## Observations (not changed)

- The code has no debug-level log calls, so `debug` writes the same as `info` today.
- The demo GIF was recorded before the menu had a Settings entry.
