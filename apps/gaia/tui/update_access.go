package tui

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
)

// updateAccessManagement handles updates for the access management menu screen.
func (m *model) updateAccessManagement(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "enter":
			selected := m.accessMenu.SelectedItem().(menuItem)
			switch selected.title {
			case "Manage Certificates":
				m.activeScreen = certManagement
			case "Manage Policies":
				m.activeScreen = policyManagement
			case "Back":
				m.activeScreen = mainMenu
			}
		case "b", "esc":
			m.activeScreen = mainMenu
			return m, nil
		}
	}
	m.accessMenu, cmd = m.accessMenu.Update(msg)
	return m, cmd
}

// updateCertManagement handles updates for the certificate management screen.
func (m *model) updateCertManagement(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			selected := m.certMenu.SelectedItem().(menuItem)
			switch selected.title {
			case "Create New Certificates":
				m.activeScreen = createCerts
				return m, m.certForm.Init()
			case "Register Client":
				m.registerClientFormModel = newRegisterClientFormModel()
				m.activeScreen = registerClient
				m.clearStatus()
				return m, m.registerClientFormModel.Init()
			case "List Existing Certificates":
				if isDaemonLocked(m.daemonStatus) {
					m.setWarning("Cannot list clients - Gaia is locked. Please unlock first.")
					return m, nil
				}
				if isOffline(m.daemonStatus) {
					m.setWarning("Cannot list clients - Daemon is not running.")
					return m, nil
				}
				m.setBusy("Loading registered clients...")
				return m, fetchAllClientsCmd(m.config)
			case "Back":
				m.activeScreen = accessManagement
			}
		case "b", "esc":
			m.activeScreen = accessManagement
			return m, nil
		}
	case allClientsLoadedMsg:
		if msg.err != nil {
			m.setError(fmt.Sprintf("Error loading clients: %s", errText(msg.err)))
			return m, nil
		}
		m.registeredClients = make([]registeredClientItem, len(msg.clients))
		for i, c := range msg.clients {
			m.registeredClients[i] = registeredClientItem{
				name:        c.Name,
				status:      c.Status,
				timeCreated: c.TimeCreated,
			}
		}
		m.clearStatus()
		m.activeScreen = listClients
		return m, nil
	}
	m.certMenu, cmd = m.certMenu.Update(msg)
	return m, cmd
}

// updateListClients handles the registered clients list screen.
func (m *model) updateListClients(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "b", "esc":
			m.activeScreen = certManagement
			m.clearStatus()
			return m, nil
		}
	}
	return m, nil
}

// updateCreateCerts handles updates for the 'Create Certificates' form screen.
func (m *model) updateCreateCerts(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle escape key to go back (for forms, only use esc, not 'b')
	if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "esc" {
		m.activeScreen = certManagement
		m.clearStatus()
		return m, nil
	}

	updatedForm, cmd := m.certForm.Update(msg)
	m.certForm = updatedForm.(*huh.Form)

	if m.certForm.State == huh.StateCompleted {
		m.generateCerts(
			m.certForm.GetString("outputPath"),
			m.certForm.GetString("caName"),
			m.certForm.GetString("serverName"),
			m.certForm.GetString("clientName"),
		)
		m.activeScreen = certManagement
		return m, nil
	}
	return m, cmd
}

// validateOutputDir is the Output Directory field's validator. A blank field is
// refused, as the other forms of this TUI refuse a blank required field: the
// placeholder ("./certs") is only a hint, and a blank value would otherwise mean
// the working directory (or, for a default, the daemon's own certificates
// directory, which this form must not reach by accident).
func validateOutputDir(v string) error {
	if strings.TrimSpace(v) == "" {
		return errors.New("output directory is required")
	}
	return nil
}

// quoteShellArg returns s as one shell word. A string made only of characters a
// shell leaves alone is returned as it is. Otherwise it is single-quoted for a
// POSIX shell (an apostrophe becomes '\”), or double-quoted when windows is
// true, where paths cannot hold a double quote.
func quoteShellArg(s string, windows bool) string {
	safe := func(r rune) bool {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return true
		}
		return strings.ContainsRune("_@%+=:,./-", r) || (windows && r == '\\')
	}
	if s != "" && strings.IndexFunc(s, func(r rune) bool { return !safe(r) }) < 0 {
		return s
	}
	if windows {
		return `"` + s + `"`
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ExistingCAMessage returns the refusal text when a CA already exists in
// cfg.TLS.CertsDirectory, or when that directory cannot be inspected, and ""
// when it is safe to generate a new CA there. Generating over an existing CA
// would invalidate every certificate issued from it, so the form never does so.
//
// The message names the absolute directory that was inspected, and both
// remedies carry --output-dir with that directory: `gaia certs` commands act on
// the config's certificates directory unless told otherwise, so a bare
// `gaia certs generate --force` would replace a different CA than the one the
// form found. --output-dir is a persistent flag of `certs`, valid after any of
// its subcommands. Each command ends its line, so the quoted path is the last
// word of the line a reader pastes.
func ExistingCAMessage(cfg *config.Config) string {
	dir := absDir(cfg.TLS.CertsDirectory)
	files := certs.InspectCAFiles(cfg)
	switch {
	case files.StatErr != nil:
		return fmt.Sprintf("Cannot tell whether a CA already exists: %s could not be inspected (%v). No certificates were generated. Fix access to %s or choose another output directory.",
			files.StatPath, files.StatErr, dir)
	case len(files.Present) > 0:
		arg := quoteShellArg(dir, runtime.GOOS == "windows")
		return fmt.Sprintf("A CA already exists in %s (%s), so no certificates were generated. Choose another output directory, or issue certificates from that CA with:\n"+
			"  gaia certs create-server <hostname> --output-dir %s\n"+
			"To replace the CA deliberately (--force replaces the CA and invalidates every certificate issued from it):\n"+
			"  gaia certs generate --force --output-dir %s",
			dir, strings.Join(files.Present, ", "), arg, arg)
	}
	return ""
}

// absDir returns dir as an absolute path. A directory that cannot be made
// absolute (the working directory is gone) is returned as it is.
func absDir(dir string) string {
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}

// generateCerts generates a CA, a server certificate and a client certificate in
// outPath and reports the outcome in the status line. A blank outPath is
// refused. It refuses, before writing anything, when a CA already exists in
// outPath or the directory cannot be inspected. outPath is resolved to an
// absolute directory once, so the directory inspected, the directory written and
// the directory the refusal names are the same.
func (m *model) generateCerts(outPath, caName, serverName, clientName string) {
	if err := validateOutputDir(outPath); err != nil {
		m.setError("Enter an output directory: the Output Directory field cannot be blank. No certificates were generated.")
		return
	}
	dir, err := filepath.Abs(strings.TrimSpace(outPath))
	if err != nil {
		m.setError(fmt.Sprintf("Cannot resolve the output directory %q: %v. No certificates were generated.", outPath, err))
		return
	}
	cfg := *m.config
	cfg.TLS.CertsDirectory = dir

	if msg := ExistingCAMessage(&cfg); msg != "" {
		m.setError(msg)
		return
	}

	if err = certs.GenerateCA(&cfg, caName); err != nil {
		err = fmt.Errorf("generating CA failed: %w", err)
	} else if err = certs.GenerateServerCertificate(&cfg, serverName); err != nil {
		err = fmt.Errorf("generating server certificate failed: %w", err)
	} else if err = certs.GenerateAdminClientCertificate(&cfg, clientName); err != nil {
		// As in 'gaia certs generate', the certificate made with a new CA is the
		// administrator's; applications get theirs from Register Client.
		err = fmt.Errorf("generating client certificate failed: %w", err)
	}

	if err != nil {
		m.setError(fmt.Sprintf("Error generating certificates: %v", err))
	} else {
		m.setSuccess(fmt.Sprintf("Certificates generated successfully in %s/", dir))
	}
}

// updateRegisterClient handles updates for the 'Register Client' form screen.
func (m *model) updateRegisterClient(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case BackMsg:
		m.activeScreen = certManagement
		m.clearStatus()
		return m, nil
	case RegisterClientMsg:
		m.setBusy(fmt.Sprintf("Registering client '%s'...", msg.ClientName))
		return m, registerClientCmd(m.config, msg.ClientName)
	case clientRegisteredMsg:
		if msg.err != nil {
			m.setError(fmt.Sprintf("Error registering client: %s", errText(msg.err)))
		} else {
			m.setSuccess(fmt.Sprintf("Client '%s' registered successfully!\nCert: %s\nKey: %s",
				msg.clientName, msg.certPath, msg.keyPath))
		}
		m.activeScreen = certManagement
		return m, nil
	}

	updatedModel, cmd := m.registerClientFormModel.Update(msg)
	m.registerClientFormModel = updatedModel.(*registerClientFormModel)
	return m, cmd
}
