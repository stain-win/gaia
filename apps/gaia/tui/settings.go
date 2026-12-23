package tui

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/stain-win/gaia/apps/gaia/config"
)

// settings.go is the Settings screen: what Gaia is configured to do, which
// layer set each value, and an editor for the few values that are safe to
// change from a terminal. It reads and writes the config file only; it works
// whether the daemon is unlocked, locked or not running.

// setting is one row of the screen.
type setting struct {
	key   string // dotted config key, as in the config reference
	label string
	about string // what it does
	// note says when a change takes effect or, for a read-only setting, why
	// it is changed in the config file instead.
	note  string
	value func(c *config.Config) string
	// caution, when set, returns a short warning about the current value.
	caution func(c *config.Config) string
	edit    *settingEdit // nil for a read-only setting
}

// settingEdit is how an editable setting is changed.
type settingEdit struct {
	options []string // the choices; nil means a typed value
	hint    string   // the accepted range, shown under the field
	current func(c *config.Config) string
	parse   func(s string) (any, error)
	apply   func(c *config.Config, v any) // sets the parsed value on a config
	done    string                        // when a saved change takes effect
}

// settingsSection is a labelled group of rows.
type settingsSection struct {
	title string
	rows  []setting
}

// Notes shared by several settings.
const (
	noteMoves     = "Read-only here: a new path does not move what is there, so the daemon would start without it. Change it in the config file."
	noteNextStart = "Takes effect when the daemon next starts. It starts locked unless it reads a passphrase file."
	noteAudit     = "Read-only here: what is audited should not change with a key press. Change it in the config file."
)

// settingsSections is every row of the screen, in order. A test compares it
// with the config schema, so a new config key has to be put here or in
// settingsLeftOut.
var settingsSections = []settingsSection{
	{"This terminal", []setting{
		{
			key: "gaia_tui_tick_interval", label: "Refresh interval",
			about: "How often Gaia's terminal screens ask the daemon for its status.",
			note:  "Takes effect at once.",
			value: func(c *config.Config) string { return c.GaiaTuiTickInterval.String() },
			edit: durationEdit(500*time.Millisecond, 10*time.Minute, "Takes effect at once.",
				func(c *config.Config) *time.Duration { return &c.GaiaTuiTickInterval }),
		},
		{
			key: "grpc_client_timeout", label: "Request timeout",
			about: "How long to wait for the daemon to answer.",
			note:  "Takes effect at once.",
			value: func(c *config.Config) string { return c.GRPCClientTimeout.String() },
			edit: durationEdit(time.Second, 2*time.Minute, "Takes effect at once.",
				func(c *config.Config) *time.Duration { return &c.GRPCClientTimeout }),
		},
	}},
	{"Daemon", []setting{
		{
			key: "daemon.listen_addr", label: "Listen address",
			about: "Where the daemon accepts connections.",
			note:  "Read-only here: it decides who on the network can reach your secrets. Change it in the config file.",
			value: func(c *config.Config) string { return c.Daemon.ListenAddr },
		},
		{
			key: "daemon.db_file", label: "Database",
			about: "The file that holds the encrypted secrets.",
			note:  noteMoves,
			value: func(c *config.Config) string { return c.Daemon.DBFile },
		},
		{
			key: "log.level", label: "Log level",
			about: "How much the daemon writes to its log. Secret values are never logged.",
			note:  noteNextStart,
			value: func(c *config.Config) string { return c.Log.Level },
			edit: &settingEdit{
				options: []string{"debug", "info", "warn", "error"},
				current: func(c *config.Config) string { return normalLogLevel(c.Log.Level) },
				parse:   func(s string) (any, error) { return s, nil },
				apply:   func(c *config.Config, v any) { c.Log.Level = v.(string) },
				done:    noteNextStart,
			},
		},
		{
			key: "log.file_path", label: "Log file",
			about: "Where the daemon writes its log.",
			note:  "Read-only here: the daemon's own user must be able to write to it. Change it in the config file.",
			value: func(c *config.Config) string { return c.Log.FilePath },
		},
	}},
	{"Certificates", []setting{
		{
			key: "tls.certs_directory", label: "Directory",
			about: "Holds the CA, server and client certificates and keys.",
			note:  noteMoves,
			value: func(c *config.Config) string { return c.TLS.CertsDirectory },
		},
		{
			key: "tls.cert_expiry_days", label: "Certificate validity",
			about: "How long new server and client certificates last.",
			note:  "Existing certificates keep their dates. The daemon uses the new value once it is restarted.",
			value: func(c *config.Config) string { return countLabel(c.TLS.CertExpiryDays, "day", "days") },
			edit: daysEdit(3650, "New certificates only. The daemon uses it once it is restarted.",
				func(c *config.Config) *int { return &c.TLS.CertExpiryDays }),
		},
		{
			key: "tls.ca_expiry_days", label: "CA validity",
			about: "How long a new certificate authority lasts.",
			note:  "The CA you have keeps its date.",
			value: func(c *config.Config) string {
				if c.TLS.CAExpiryDays <= 0 {
					return "10 times the certificate validity"
				}
				return countLabel(c.TLS.CAExpiryDays, "day", "days")
			},
			edit: daysEdit(36500, "It applies to the next CA you create.",
				func(c *config.Config) *int { return &c.TLS.CAExpiryDays }),
		},
		{
			key: "tls.admin_common_names", label: "Extra admin names",
			about: "Certificate names treated as admin without the admin marker.",
			note:  "Read-only here: a name on this list gets full control of Gaia. Change it in the config file.",
			value: func(c *config.Config) string { return listOrNone(c.TLS.AdminCommonNames) },
		},
	}},
	{"Audit", []setting{
		{
			key: "audit.enabled", label: "Audit log",
			about: "Records who asked the daemon for what.",
			note:  noteAudit,
			value: func(c *config.Config) string { return onOff(c.Audit.Enabled) },
		},
		{
			key: "audit.log_request", label: "Requests",
			about: "Records an entry for each incoming request.",
			note:  noteAudit,
			value: func(c *config.Config) string { return onOff(c.Audit.LogRequest) },
		},
		{
			key: "audit.log_response", label: "Responses",
			about: "Records an entry for each response.",
			note:  noteAudit,
			value: func(c *config.Config) string { return onOff(c.Audit.LogResponse) },
		},
		{
			key: "audit.backends", label: "Written to",
			about: "Where audit entries go.",
			note:  noteAudit,
			value: auditBackendsValue,
		},
		{
			key: "audit.hmac_key", label: "Hashing key",
			about: "Hashes sensitive values in audit entries. The key itself is never shown.",
			note:  "Read-only here: it is a secret. Change it in the config file.",
			value: func(c *config.Config) string {
				if c.Audit.HMACKey == "" {
					return "not set"
				}
				return "set"
			},
			caution: func(c *config.Config) string {
				if c.Audit.Enabled && c.Audit.HMACKey == "" {
					return "The built-in key is in use. Set your own in the config file."
				}
				return ""
			},
		},
	}},
}

// settingsLeftOut lists the config keys the screen does not show, and why.
var settingsLeftOut = map[string]string{
	"daemon.timeout":        "nothing reads it",
	"log.max_size_mb":       "nothing reads it",
	"log.max_backups":       "nothing reads it",
	"log.max_age_days":      "nothing reads it",
	"tls.key_algorithm":     "nothing reads it",
	"tls.key_size":          "nothing reads it",
	"tls.ca_cert":           "a file name inside the certificates directory",
	"tls.server_cert":       "a file name inside the certificates directory",
	"tls.server_key":        "a file name inside the certificates directory",
	"gaia_client_cert_file": "a file name inside the certificates directory",
	"gaia_client_key_file":  "a file name inside the certificates directory",
}

// allSettings is settingsSections without the grouping, in screen order.
var allSettings = func() []setting {
	var out []setting
	for _, s := range settingsSections {
		out = append(out, s.rows...)
	}
	return out
}()

// durationEdit edits the duration field points at, between lo and hi.
func durationEdit(lo, hi time.Duration, done string, field func(*config.Config) *time.Duration) *settingEdit {
	hint := fmt.Sprintf("A duration from %s to %s, such as 2s or 1m30s", shortDuration(lo), shortDuration(hi))
	return &settingEdit{
		hint:    hint,
		current: func(c *config.Config) string { return field(c).String() },
		parse: func(s string) (any, error) {
			d, err := time.ParseDuration(strings.TrimSpace(s))
			if err != nil {
				return nil, errors.New("write a number and a unit, such as 2s")
			}
			if d < lo || d > hi {
				return nil, fmt.Errorf("must be from %s to %s", shortDuration(lo), shortDuration(hi))
			}
			return d, nil
		},
		apply: func(c *config.Config, v any) { *field(c) = v.(time.Duration) },
		done:  done,
	}
}

// daysEdit edits the number of days field points at, from 1 to hi.
func daysEdit(hi int, done string, field func(*config.Config) *int) *settingEdit {
	return &settingEdit{
		hint:    fmt.Sprintf("A number of days from 1 to %d", hi),
		current: func(c *config.Config) string { return strconv.Itoa(*field(c)) },
		parse: func(s string) (any, error) {
			n, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil {
				return nil, errors.New("write a whole number of days")
			}
			if n < 1 || n > hi {
				return nil, fmt.Errorf("must be from 1 to %d", hi)
			}
			return n, nil
		},
		apply: func(c *config.Config, v any) { *field(c) = v.(int) },
		done:  done,
	}
}

// shortDuration is Duration.String without zero units: "10m", not "10m0s".
func shortDuration(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	return s
}

// normalLogLevel maps a configured level to one of the four the form offers,
// the way the logger reads it.
func normalLogLevel(s string) string {
	switch l := strings.ToLower(strings.TrimSpace(s)); l {
	case "debug", "warn", "error":
		return l
	case "warning":
		return "warn"
	}
	return "info"
}

func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

func listOrNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}

// auditBackendsValue names the audit backends. A webhook shows its type only:
// its address can carry a token.
func auditBackendsValue(c *config.Config) string {
	var names []string
	for _, b := range c.Audit.Backends {
		switch {
		case b.Type == "file" && (b.Path == "" || b.Path == "-"):
			names = append(names, "standard output")
		case b.Type == "file":
			names = append(names, b.Path)
		case b.Type == "internal":
			names = append(names, "database")
		default:
			names = append(names, b.Type)
		}
	}
	if len(names) == 0 && c.Audit.Enabled {
		return "standard output"
	}
	return listOrNone(names)
}

// settingEnv is the environment variable that overrides each key that has one.
var settingEnv = func() map[string]string {
	out := map[string]string{}
	docs, err := config.Schema()
	if err != nil {
		return out // the config package's own tests fail on this
	}
	for _, d := range docs {
		if d.Env != "" {
			out[d.Key] = d.Env
		}
	}
	return out
}()

// settingsModel is the state of the Settings screen.
type settingsModel struct {
	snap    *config.Snapshot // nil while loading, or when loading failed
	loadErr error
	cursor  int // index into allSettings
	offset  int // first visible line of the list

	width, height int

	// form is the open edit dialog of the setting under the cursor.
	form *huh.Form
}

// settingsLoadedMsg carries a fresh reading of the configuration.
type settingsLoadedMsg struct {
	snap *config.Snapshot
	err  error
}

// settingSavedMsg reports the outcome of writing one setting. value is the
// parsed value; snap is the configuration as it reads after the change.
type settingSavedMsg struct {
	setting setting
	value   any
	snap    *config.Snapshot
	err     error
}

// loadSettingsCmd reads the configuration from path ("" is the default one).
func loadSettingsCmd(path string) tea.Cmd {
	return func() tea.Msg {
		snap, err := config.LoadSnapshot(path)
		return settingsLoadedMsg{snap: snap, err: err}
	}
}

// saveSettingCmd writes one setting to the config file and reads it back.
func saveSettingCmd(path string, s setting, value any) tea.Cmd {
	return func() tea.Msg {
		if err := config.SetFileValue(path, s.key, value); err != nil {
			return settingSavedMsg{setting: s, value: value, err: err}
		}
		snap, err := config.LoadSnapshot(path)
		return settingSavedMsg{setting: s, value: value, snap: snap, err: err}
	}
}

// openSettings shows the Settings screen and reads the configuration for it.
func (m *model) openSettings() (tea.Model, tea.Cmd) {
	m.settings = &settingsModel{}
	m.activeScreen = settingsScreen
	m.clearStatus()
	return m, loadSettingsCmd(m.configPath)
}

// updateSettings handles updates for the Settings screen.
func (m *model) updateSettings(msg tea.Msg) (tea.Model, tea.Cmd) {
	s := m.settings
	if s == nil {
		return m.openSettings()
	}
	if msg, ok := msg.(settingsLoadedMsg); ok {
		s.snap, s.loadErr = msg.snap, msg.err
		return m, nil
	}
	if s.form != nil {
		return m.updateSettingForm(msg)
	}

	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch keyMsg.String() {
	case "b", "esc":
		m.activeScreen = mainMenu
		m.clearStatus()
	case "up", "k":
		s.move(-1)
	case "down", "j":
		s.move(1)
	case "home", "g":
		s.move(-len(allSettings))
	case "end", "G":
		s.move(len(allSettings))
	case "enter":
		return m.editSetting()
	}
	return m, nil
}

// move shifts the selection by n rows, stopping at the ends.
func (s *settingsModel) move(n int) {
	s.cursor = min(max(s.cursor+n, 0), len(allSettings)-1)
	s.scroll()
}

// editSetting opens the edit dialog for the selected setting, or says why it
// cannot be edited.
func (m *model) editSetting() (tea.Model, tea.Cmd) {
	s := m.settings
	if s.snap == nil || m.busy {
		return m, nil
	}
	row := allSettings[s.cursor]
	switch {
	case row.edit == nil:
		m.setInfo(fmt.Sprintf("%s: %s", row.label, strings.TrimPrefix(row.note, "Read-only here: ")))
		return m, nil
	case s.snap.Source(row.key) == config.SourceEnv:
		m.setWarning(fmt.Sprintf("%s is set by %s, which wins over the config file. Unset it to change the value here.",
			row.label, settingEnv[row.key]))
		return m, nil
	case !s.snap.FileExists:
		m.setWarning(fmt.Sprintf("There is no config file at %s yet, so there is nothing to change. Create it with gaia setup.", s.snap.Path))
		return m, nil
	}

	m.clearStatus()
	value := row.edit.current(s.snap.Config)
	var field huh.Field
	if row.edit.options != nil {
		field = huh.NewSelect[string]().
			Key("value").
			Title(row.label).
			Options(huh.NewOptions(row.edit.options...)...).
			Value(&value)
	} else {
		field = huh.NewInput().
			Key("value").
			Title(row.label).
			Description(row.edit.hint).
			Validate(func(v string) error { _, err := row.edit.parse(v); return err }).
			Value(&value)
	}
	s.form = newDialogForm(false, huh.NewGroup(field))
	s.fitForm()
	return m, s.form.Init()
}

// updateSettingForm handles updates while the edit dialog is open.
func (m *model) updateSettingForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	s := m.settings
	if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "esc" {
		s.form = nil
		return m, nil
	}

	form, cmd := s.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		s.form = f
	}
	switch s.form.State {
	case huh.StateAborted:
		s.form = nil
		return m, nil
	case huh.StateCompleted:
		row := allSettings[s.cursor]
		text := s.form.GetString("value")
		s.form = nil
		value, err := row.edit.parse(text)
		if err != nil {
			m.setError(fmt.Sprintf("%s was not changed: %v", row.label, err))
			return m, nil
		}
		if current, err := row.edit.parse(row.edit.current(s.snap.Config)); err == nil && current == value {
			m.setInfo(fmt.Sprintf("%s was not changed.", row.label))
			return m, nil
		}
		m.setBusy(fmt.Sprintf("Saving %s...", strings.ToLower(row.label)))
		return m, saveSettingCmd(s.snap.Path, row, value)
	}
	return m, cmd
}

// settingSaved takes in the outcome of a save. It is handled for every screen:
// the admin may have left Settings before the write finished.
func (m *model) settingSaved(msg settingSavedMsg) {
	name := msg.setting.label
	if msg.err != nil {
		if errors.Is(msg.err, os.ErrPermission) {
			m.setError(fmt.Sprintf("%s was not changed: this user may not write the config file. Run gaia as a user who can.", name))
			return
		}
		m.setError(fmt.Sprintf("%s was not changed: %v", name, msg.err))
		return
	}

	// Commands in flight still read the old config, so the change goes on a
	// copy that replaces it.
	cfg := *m.config
	msg.setting.edit.apply(&cfg, msg.value)
	m.config = &cfg
	if m.inspector != nil {
		m.inspector.config = &cfg
	}
	if m.settings != nil {
		m.settings.snap = msg.snap
	}
	m.setSuccess(fmt.Sprintf("%s is now %s. %s", name, msg.setting.value(&cfg), msg.setting.edit.done))
}

// Geometry of the Settings screen.
const (
	settingLabelW  = 22
	settingSourceW = 7

	// settingsDetailRows is the height of the block under the list that
	// explains the selected setting: a rule, the key and up to three lines.
	settingsDetailRows = 5
	// settingsMinList is the least list height worth giving up rows for.
	settingsMinList = 5
)

// setSize fits the screen into w columns and h rows.
func (s *settingsModel) setSize(w, h int) {
	s.width, s.height = max(w, 1), max(h, 1)
	s.scroll()
	s.fitForm()
}

func (s *settingsModel) fitForm() {
	if s.width > 0 {
		fitForm(s.form, dialogInnerWidth(s.width), max(s.height-dialogChromeRows, 1))
	}
}

// listHeight is the number of rows the list gets; the rest is the detail.
func (s *settingsModel) listHeight() int {
	if s.height-settingsDetailRows < settingsMinList {
		return s.height
	}
	return s.height - settingsDetailRows
}

// settingLines returns, for each line of the list, the index of the setting on
// it, -1 for a section label and -2 for a blank line.
var settingLines = func() []int {
	var lines []int
	n := 0
	for i, sec := range settingsSections {
		if i > 0 {
			lines = append(lines, -2)
		}
		lines = append(lines, -1)
		for range sec.rows {
			lines = append(lines, n)
			n++
		}
	}
	return lines
}()

// scroll keeps the selected row in view, with its section label when it is the
// first of its section and there is room.
func (s *settingsModel) scroll() {
	h := s.listHeight()
	line := slices.Index(settingLines, s.cursor)
	top := line
	if line > 0 && settingLines[line-1] == -1 && h > 1 {
		top--
	}
	s.offset = min(s.offset, top)
	s.offset = max(s.offset, line-h+1)
	s.offset = min(max(s.offset, 0), max(len(settingLines)-h, 0))
}

// sourceLabel names the layer a value came from.
func sourceLabel(src config.PathSource) string {
	switch src {
	case config.SourceEnv:
		return "env"
	case config.SourceConfigFile:
		return "file"
	}
	return "default"
}

// view renders the screen into w columns.
func (s *settingsModel) view(w, frame int) string {
	switch {
	case s.loadErr != nil:
		return emptyState("The configuration could not be read", s.loadErr.Error(), w)
	case s.snap == nil:
		return loadingState("Reading the configuration", frame, w)
	case s.form != nil:
		return dialog("", s.form.View(), w, false)
	}

	rows := make([]string, 0, len(settingLines))
	section := 0
	for _, i := range settingLines {
		switch i {
		case -2:
			rows = append(rows, "")
		case -1:
			rows = append(rows, strings.Repeat(" ", itemGutter)+sectionLabel(settingsSections[section].title, false))
			section++
		default:
			rows = append(rows, s.row(i, w))
		}
	}
	h := s.listHeight()
	end := min(s.offset+h, len(rows))
	out := boxBlock(strings.Join(rows[s.offset:end], "\n"), w, h)
	if h < s.height {
		out += "\n" + s.detail(w)
	}
	return out
}

// settingColumns splits w cells into the columns of a row. On a narrow
// terminal the label shrinks and the source goes.
func settingColumns(w int) (labelW, valueW int, withSource bool) {
	labelW = min(settingLabelW, max(w/2-itemGutter, 1))
	rest := 2 // the edit mark and the blank before it
	if withSource = w >= 48; withSource {
		rest += settingSourceW + 1
	}
	return labelW, max(w-itemGutter-labelW-1-rest, 1), withSource
}

// row renders one setting: label, value, the layer that set it and a mark on
// the ones that can be edited.
func (s *settingsModel) row(i, w int) string {
	row := allSettings[i]
	labelStyle, valueStyle := itemTitleStyle, detailValueStyle
	gutter := strings.Repeat(" ", itemGutter)
	if row.edit == nil {
		valueStyle = itemDimStyle
	}
	if i == s.cursor {
		labelStyle, valueStyle = itemSelectedTitleStyle, itemSelectedTitleStyle
		gutter = barStyle.Render(glyphBar) + strings.Repeat(" ", itemGutter-1)
	}
	if row.caution != nil && row.caution(s.snap.Config) != "" {
		valueStyle = itemNoteStyle
	}

	labelW, valueW, withSource := settingColumns(w)
	cell := func(text string, width int, style lipgloss.Style) string {
		text = truncateCells(text, width)
		return style.Render(text) + strings.Repeat(" ", max(width-lipgloss.Width(text), 0))
	}

	mark := " "
	if row.edit != nil {
		mark = helpMark
	}
	out := gutter + cell(row.label, labelW, labelStyle) + " " + cell(row.value(s.snap.Config), valueW, valueStyle)
	if withSource {
		out += " " + cell(sourceLabel(s.snap.Source(row.key)), settingSourceW, detailKeyStyle)
	}
	return out + " " + mark
}

// helpMark is drawn at the end of a row that enter can edit.
var helpMark = barStyle.Render(glyphCrumb)

// detail explains the selected setting: its position and key, what it does and
// when a change takes effect or why it is read-only.
func (s *settingsModel) detail(w int) string {
	row := allSettings[s.cursor]
	pad := strings.Repeat(" ", itemGutter)
	textW := max(w-itemGutter, 1)

	origin := row.key
	if env := settingEnv[row.key]; env != "" {
		origin += " " + glyphDot + " " + env
	}
	text, style := row.about+" "+row.note, detailValueStyle
	value := row.value(s.snap.Config)
	if _, valueW, _ := settingColumns(w); lipgloss.Width(value) > valueW {
		// The row had to cut the value: show it whole here.
		text = value + "\n" + row.note
	}
	if row.caution != nil {
		if c := row.caution(s.snap.Config); c != "" {
			text, style = row.about+" "+c, itemNoteStyle
		}
	}

	const room = settingsDetailRows - 2
	lines := strings.Split(lipgloss.NewStyle().Width(textW).Render(text), "\n")
	if len(lines) > room {
		lines = lines[:room]
		lines[room-1] = truncateCells(strings.TrimRight(lines[room-1], " "), max(textW-1, 1)) + glyphEllipsis
	}
	out := []string{
		headingRuleStyle.Render(strings.Repeat(glyphRule, w)),
		pad + detailKeyStyle.Render(truncateCells(origin, textW)),
	}
	for _, l := range lines {
		out = append(out, pad+style.Render(strings.TrimRight(l, " ")))
	}
	return strings.Join(out, "\n")
}

// settingsMeta is the fact beside the heading: the file being shown.
func settingsMeta(m *model) string {
	if m.settings == nil || m.settings.snap == nil {
		return ""
	}
	if !m.settings.snap.FileExists {
		return "no config file, showing defaults"
	}
	return m.settings.snap.Path
}

// settingsHelp returns the key hints for the selected row and mode.
func settingsHelp(m *model) []helpEntry {
	s := m.settings
	if s == nil || s.snap == nil {
		return []helpEntry{{"b/esc", "back"}, {"q", "quit"}}
	}
	if s.form != nil {
		if allSettings[s.cursor].edit.options != nil {
			return []helpEntry{{"↑/↓", "choose"}, {"enter", "save"}, {"esc", "cancel"}}
		}
		return []helpEntry{{"enter", "save"}, {"esc", "cancel"}}
	}
	action := "edit"
	if allSettings[s.cursor].edit == nil {
		action = "why read-only"
	}
	return []helpEntry{{"↑/↓", "navigate"}, {"enter", action}, {"b/esc", "back"}, {"q", "quit"}}
}
