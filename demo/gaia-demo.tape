# Gaia demo tape — generate with: vhs demo/gaia-demo.tape  (run from repo root)
# Requires: charmbracelet/vhs and a built binary at ./bin/gaia (run `make build`).
#
# Showcases: the CLI command palette, the unsafe local dev quickstart
# (auto init + unlock + seeded secrets), and the TUI: its splash (a braille
# globe turning above the name) followed by the main menu, with the selection
# bar gliding between two entries.

Output "demo/gaia-demo.gif"

Set Shell "bash"
Set FontSize 16
Set Width 1200
# Tall enough for the whole of `gaia --help` together with the typed command.
Set Height 1060
Set Theme "Catppuccin Mocha"
Set TypingSpeed 50ms
Set Padding 20

# --- Hidden setup: put gaia on PATH, work in a throwaway dir, seed file ---
Hide
Type "export PATH=$PWD/bin:$PATH" Enter
Type "export GAIA_PASSPHRASE=devpass" Enter
Type "rm -rf /tmp/gaia-demo && mkdir -p /tmp/gaia-demo && cd /tmp/gaia-demo" Enter
Type "printf 'common:\n  app_env: production\nstripe:\n  api_key: sk_test_demo_1234\ndatabase:\n  password: s3cr3t-pw\n' > seed.yaml" Enter
Type "clear" Enter
Show

# --- 1. The command palette ---
Type "gaia --help" Enter
Sleep 3s
Type "clear" Enter
Sleep 400ms

# --- 2. Local dev quickstart: auto init + unlock + seeded secrets ---
Type "# One command to spin up a local dev daemon with seeded secrets" Enter
Sleep 300ms
Type "gaia dev --seed seed.yaml" Enter
Sleep 4s
Ctrl+C
Sleep 800ms
Type "clear" Enter
Sleep 400ms

# --- 3. TUI peek: the globe splash, then the main menu (bare `gaia` launches the TUI) ---
Type "# Launch the interactive TUI" Enter
Sleep 300ms
Type "gaia" Enter
# The splash runs for 1.8s and moves on to the main menu by itself; the rest
# of this sleep shows the menu.
Sleep 3.2s
Down
Sleep 800ms
Up
Sleep 800ms
Type "q"
Sleep 1.2s
