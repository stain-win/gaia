package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stain-win/gaia/apps/gaia/config"
)

// The Settings screen, driven through model.Update against a real config file
// (see drive in policy_delete_test.go).

const settingsFixture = `# kept
daemon:
  listen_addr: "127.0.0.1:50051"
log:
  level: info # kept too
audit:
  enabled: true
  hmac_key: very-secret-key
  backends:
    - type: file
      path: /var/log/gaia/audit.log
    - type: webhook
      path: https://hooks.example.test/token-in-url
`

// openTestSettings opens the Settings screen from the main menu on a config
// file with the given content; "" means there is no file.
func openTestSettings(t *testing.T, w, h int, content string) (*model, string) {
	t.Helper()
	for _, env := range settingEnv {
		if _, set := os.LookupEnv(env); set {
			t.Setenv(env, "")
		}
	}
	path := filepath.Join(t.TempDir(), "gaia-config.yaml")
	if content != "" {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return reopenSettings(t, w, h, path), path
}

func reopenSettings(t *testing.T, w, h int, path string) *model {
	t.Helper()
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	m := initialModel(cfg)
	m.configPath = path
	m.activeScreen = mainMenu
	m = drive(t, m, tea.WindowSizeMsg{Width: w, Height: h}, keyDown, keyDown, keyEnter)
	if m.activeScreen != settingsScreen {
		t.Fatalf("screen = %v, want Settings", m.activeScreen)
	}
	return m
}

// selectSetting moves the selection to key with the arrow keys.
func selectSetting(t *testing.T, m *model, key string) *model {
	t.Helper()
	for range allSettings {
		if allSettings[m.settings.cursor].key == key {
			return m
		}
		m = drive(t, m, keyDown)
	}
	t.Fatalf("no setting %q", key)
	return nil
}

// retype clears a text field and types s into it.
func retype(s string) []tea.Msg {
	msgs := []tea.Msg{tea.KeyMsg{Type: tea.KeyCtrlU}}
	for _, r := range s {
		msgs = append(msgs, runeKey(string(r)))
	}
	return msgs
}

// press is drive for keys that may be typed text. A typed character only
// changes the field; the command it returns waits to blink the cursor, so it
// is not run.
func press(t *testing.T, m *model, msgs ...tea.Msg) *model {
	t.Helper()
	for _, msg := range msgs {
		if k, ok := msg.(tea.KeyMsg); ok && (k.Type == tea.KeyRunes || k.Type == tea.KeyCtrlU) {
			next, _ := m.Update(msg)
			m = next.(*model)
			continue
		}
		m = drive(t, m, msg)
	}
	return m
}

func fileText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestSettingsCoverTheSchema: a config key is on the screen or left out on
// purpose, never forgotten, and a secret is never editable.
func TestSettingsCoverTheSchema(t *testing.T) {
	docs, err := config.Schema()
	if err != nil {
		t.Fatal(err)
	}
	shown := map[string]setting{}
	for _, s := range allSettings {
		if _, dup := shown[s.key]; dup {
			t.Errorf("%s is on the screen twice", s.key)
		}
		shown[s.key] = s
	}
	known := map[string]bool{}
	for _, d := range docs {
		if d.Type == "object" || strings.Contains(d.Key, "[]") {
			continue
		}
		known[d.Key] = true
		s, on := shown[d.Key]
		_, off := settingsLeftOut[d.Key]
		if on == off {
			t.Errorf("%s: on the screen = %v, left out = %v; want exactly one", d.Key, on, off)
		}
		if on && d.Sensitive && s.edit != nil {
			t.Errorf("%s is sensitive and must not be editable", d.Key)
		}
	}
	for key := range shown {
		if !known[key] {
			t.Errorf("%s is on the screen but not in the config schema", key)
		}
	}
	for key := range settingsLeftOut {
		if !known[key] {
			t.Errorf("%s is left out but not in the config schema", key)
		}
	}
}

// TestSettingsEditableSet pins which settings a key press can change. Adding
// one is a security decision, so it should show up in a diff here.
func TestSettingsEditableSet(t *testing.T) {
	var got []string
	for _, s := range allSettings {
		if s.edit != nil {
			got = append(got, s.key)
		}
	}
	want := "gaia_tui_tick_interval grpc_client_timeout log.level tls.cert_expiry_days tls.ca_expiry_days"
	if strings.Join(got, " ") != want {
		t.Errorf("editable settings = %v, want %s", got, want)
	}
}

func TestSettingsEdit(t *testing.T) {
	cases := []struct {
		key      string
		keys     []tea.Msg
		wantLine string
		wantMsg  string
		check    func(c *config.Config) bool
	}{
		{"log.level", []tea.Msg{tea.KeyMsg{Type: tea.KeyUp}}, "  level: debug # kept too\n", "Log level is now debug.",
			func(c *config.Config) bool { return c.Log.Level == "debug" }},
		{"gaia_tui_tick_interval", retype("5s"), "gaia_tui_tick_interval: 5s\n", "Refresh interval is now 5s.",
			func(c *config.Config) bool { return c.GaiaTuiTickInterval == 5*time.Second }},
		{"grpc_client_timeout", retype("30s"), "grpc_client_timeout: 30s\n", "Request timeout is now 30s.",
			func(c *config.Config) bool { return c.GRPCClientTimeout == 30*time.Second }},
		{"tls.cert_expiry_days", retype("90"), "tls:\n  cert_expiry_days: 90\n", "Certificate validity is now 90 days.",
			func(c *config.Config) bool { return c.TLS.CertExpiryDays == 90 }},
		{"tls.ca_expiry_days", retype("1000"), "tls:\n  ca_expiry_days: 1000\n", "CA validity is now 1000 days.",
			func(c *config.Config) bool { return c.TLS.CAExpiryDays == 1000 }},
	}
	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			m, path := openTestSettings(t, 80, 24, settingsFixture)
			m = selectSetting(t, m, tc.key)
			old := m.config

			m = drive(t, m, keyEnter)
			if m.settings.form == nil {
				t.Fatalf("enter opened no dialog; message = %q", m.statusMessage)
			}
			m = press(t, m, append(tc.keys, keyEnter)...)

			text := fileText(t, path)
			if !strings.Contains(text, tc.wantLine) {
				t.Errorf("file misses %q:\n%s", tc.wantLine, text)
			}
			for _, kept := range []string{"# kept\n", "hmac_key: very-secret-key\n", "listen_addr: \"127.0.0.1:50051\"\n"} {
				if !strings.Contains(text, kept) {
					t.Errorf("file lost %q:\n%s", kept, text)
				}
			}
			if !strings.HasPrefix(m.statusMessage, tc.wantMsg) || m.statusMessageType != msgSuccess || m.busy {
				t.Errorf("message = %q (type %v, busy %v), want %q", m.statusMessage, m.statusMessageType, m.busy, tc.wantMsg)
			}
			if !tc.check(m.config) || !tc.check(m.settings.snap.Config) || !tc.check(m.inspector.config) {
				t.Error("the new value is not in use everywhere")
			}
			if m.config == old || tc.check(old) {
				t.Error("the config that commands in flight read was changed in place")
			}
			if got := m.settings.snap.Source(tc.key); got != config.SourceConfigFile {
				t.Errorf("source = %s, want the file", got)
			}
		})
	}
}

// TestSettingsEditKeepsTheFile covers every way out of an edit that must not
// write.
func TestSettingsEditKeepsTheFile(t *testing.T) {
	cases := []struct {
		name, key string
		keys      []tea.Msg
		wantForm  bool
		wantMsg   string
	}{
		{"esc", "tls.cert_expiry_days", append(retype("90"), keyEsc), false, ""},
		{"same value", "log.level", []tea.Msg{keyEnter}, false, "Log level was not changed."},
		{"out of range", "tls.cert_expiry_days", append(retype("0"), keyEnter), true, ""},
		{"too long", "tls.cert_expiry_days", append(retype("3651"), keyEnter), true, ""},
		{"not a number", "tls.cert_expiry_days", append(retype("ten"), keyEnter), true, ""},
		{"no unit", "grpc_client_timeout", append(retype("5"), keyEnter), true, ""},
		{"a refresh that would flood the daemon", "gaia_tui_tick_interval", append(retype("1ms"), keyEnter), true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, path := openTestSettings(t, 80, 24, settingsFixture)
			m = drive(t, selectSetting(t, m, tc.key), keyEnter)
			m = press(t, m, tc.keys...)
			if got := m.settings.form != nil; got != tc.wantForm {
				t.Errorf("dialog open = %v, want %v", got, tc.wantForm)
			}
			if m.statusMessage != tc.wantMsg {
				t.Errorf("message = %q, want %q", m.statusMessage, tc.wantMsg)
			}
			if m.activeScreen != settingsScreen || m.quitting {
				t.Errorf("left the screen: %v, quitting %v", m.activeScreen, m.quitting)
			}
			if got := fileText(t, path); got != settingsFixture {
				t.Errorf("file changed:\n%s", got)
			}
		})
	}
}

func TestSettingsReadOnlyRowsSayWhy(t *testing.T) {
	m, path := openTestSettings(t, 80, 24, settingsFixture)
	for i, s := range allSettings {
		if s.edit != nil {
			continue
		}
		m.settings.cursor = i
		m = drive(t, m, keyEnter)
		if m.settings.form != nil {
			t.Errorf("%s opened an editor", s.key)
		}
		if !strings.HasPrefix(s.note, "Read-only here: ") || !strings.HasPrefix(m.statusMessage, s.label+": ") {
			t.Errorf("%s: note %q, message %q", s.key, s.note, m.statusMessage)
		}
	}
	if got := fileText(t, path); got != settingsFixture {
		t.Errorf("file changed:\n%s", got)
	}
}

func TestSettingsEnvironmentWins(t *testing.T) {
	_, path := openTestSettings(t, 80, 24, settingsFixture)
	t.Setenv("GAIA_LOG_LEVEL", "error")
	m := selectSetting(t, reopenSettings(t, 80, 24, path), "log.level")
	if out := plain(m.View()); !strings.Contains(out, "error") || !strings.Contains(out, "env") {
		t.Errorf("the overriding value is not shown:\n%s", out)
	}
	m = drive(t, m, keyEnter)
	if m.settings.form != nil || m.statusMessageType != msgWarning || !strings.Contains(m.statusMessage, "GAIA_LOG_LEVEL") {
		t.Errorf("form open = %v, message = %q", m.settings.form != nil, m.statusMessage)
	}
}

func TestSettingsWithoutAConfigFile(t *testing.T) {
	m, path := openTestSettings(t, 80, 24, "")
	if out := plain(m.View()); !strings.Contains(out, "no config file") {
		t.Errorf("the screen does not say there is no file:\n%s", out)
	}
	m = drive(t, m, keyEnter)
	if m.settings.form != nil || !strings.Contains(m.statusMessage, path) {
		t.Errorf("form open = %v, message = %q", m.settings.form != nil, m.statusMessage)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("a config file was created")
	}
}

func TestSettingsReportsAFailedWrite(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Log("a read-only file does not stop this user; checking the missing file only")
	} else {
		m, path := openTestSettings(t, 80, 24, settingsFixture)
		if err := os.Chmod(path, 0o400); err != nil {
			t.Fatal(err)
		}
		m = drive(t, selectSetting(t, m, "log.level"), keyEnter, tea.KeyMsg{Type: tea.KeyUp}, keyEnter)
		if m.statusMessageType != msgError || !strings.Contains(m.statusMessage, "may not write") {
			t.Errorf("message = %q", m.statusMessage)
		}
	}

	m, path := openTestSettings(t, 80, 24, settingsFixture)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	m = drive(t, selectSetting(t, m, "log.level"), keyEnter, tea.KeyMsg{Type: tea.KeyUp}, keyEnter)
	if m.statusMessageType != msgError || m.config.Log.Level != "info" || m.busy {
		t.Errorf("message = %q, level = %s, busy = %v", m.statusMessage, m.config.Log.Level, m.busy)
	}
}

// TestSettingsSavedAfterLeaving: a save that finishes on another screen still
// takes effect and says so.
func TestSettingsSavedAfterLeaving(t *testing.T) {
	m, path := openTestSettings(t, 80, 24, settingsFixture)
	msg := saveSettingCmd(path, allSettings[0], 7*time.Second)()
	m = drive(t, m, keyEsc, msg)
	if m.activeScreen != mainMenu || m.config.GaiaTuiTickInterval != 7*time.Second || m.statusMessageType != msgSuccess {
		t.Errorf("screen %v, interval %v, message %q", m.activeScreen, m.config.GaiaTuiTickInterval, m.statusMessage)
	}
}

func TestSettingsUnreadableConfig(t *testing.T) {
	m, path := openTestSettings(t, 80, 24, settingsFixture)
	if err := os.WriteFile(path, []byte("log: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m = drive(t, m, keyEsc, keyEnter)
	if out := plain(m.View()); !strings.Contains(out, "could not be read") {
		t.Errorf("view:\n%s", out)
	}
	m = drive(t, m, keyEnter, keyDown, keyEsc)
	if m.activeScreen != mainMenu {
		t.Errorf("screen = %v, want the main menu", m.activeScreen)
	}
}

// TestSettingsNeverShowsSecrets walks every row, so every detail text and
// every scroll position is drawn.
func TestSettingsNeverShowsSecrets(t *testing.T) {
	m, _ := openTestSettings(t, 120, 60, settingsFixture)
	for range allSettings {
		out := plain(m.View())
		for _, secret := range []string{"very-secret-key", "token-in-url"} {
			if strings.Contains(out, secret) {
				t.Fatalf("%q is on screen:\n%s", secret, out)
			}
		}
		m = drive(t, m, keyDown)
	}
}

// TestSettingsFits: at every size the frame keeps its shape, and the selected
// row is on screen wherever the selection is, dialogs included.
func TestSettingsFits(t *testing.T) {
	for _, sz := range [][2]int{{200, 60}, {120, 40}, {80, 24}, {60, 18}, {40, 12}, {minFrameWidth, minFrameHeight}} {
		t.Run(fmt.Sprintf("%dx%d", sz[0], sz[1]), func(t *testing.T) {
			m, _ := openTestSettings(t, sz[0], sz[1], settingsFixture)
			for i := range 2 * len(allSettings) {
				out := m.View()
				assertFits(t, out, sz[0], sz[1])
				if got := lipgloss.Height(out); got != sz[1] {
					t.Fatalf("height = %d", got)
				}
				if !strings.Contains(plain(out), glyphBar+" "+allSettings[m.settings.cursor].label[:6]) {
					t.Fatalf("the selected row %q is not on screen:\n%s", allSettings[m.settings.cursor].label, plain(out))
				}
				if allSettings[m.settings.cursor].edit != nil {
					next, _ := m.Update(keyEnter)
					m = next.(*model)
					if m.settings.form == nil {
						t.Fatalf("no dialog for %q", allSettings[m.settings.cursor].label)
					}
					assertFits(t, m.View(), sz[0], sz[1])
					m = drive(t, m, keyEsc)
				}
				if i < len(allSettings) {
					m = drive(t, m, keyDown)
				} else {
					m = drive(t, m, tea.KeyMsg{Type: tea.KeyUp})
				}
			}
		})
	}
}

// TestSettingsShowsACutValueInFull: a path too long for its column is written
// out under the list when its row is selected.
func TestSettingsShowsACutValueInFull(t *testing.T) {
	long := "/srv/" + strings.Repeat("d", 50) + "/gaia.db"
	m, _ := openTestSettings(t, 80, 24, "daemon:\n  db_file: "+long+"\n")
	if strings.Contains(plain(m.View()), long) {
		t.Fatal("the path fits its column; the fixture is too short")
	}
	m = selectSetting(t, m, "daemon.db_file")
	if out := plain(m.View()); !strings.Contains(out, long) {
		t.Errorf("the whole path is not shown:\n%s", out)
	}
}
