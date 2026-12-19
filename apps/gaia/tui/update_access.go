package tui

import (
	"fmt"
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
				m.setInfo("Loading registered clients...")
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
			m.setError(fmt.Sprintf("Error loading clients: %v", msg.err))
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

// existingCAMessage returns the refusal text when a CA already exists in
// cfg.TLS.CertsDirectory, or when that directory cannot be inspected, and ""
// when it is safe to generate a new CA there. Generating over an existing CA
// would invalidate every certificate issued from it, so the form never does so.
// The message names the directory and the remedy.
func existingCAMessage(cfg *config.Config) string {
	dir := cfg.TLS.CertsDirectory
	files := certs.InspectCAFiles(cfg)
	switch {
	case files.StatErr != nil:
		return fmt.Sprintf("Cannot tell whether a CA already exists: %s could not be inspected (%v). No certificates were generated. Fix access to %s or choose another output directory.",
			files.StatPath, files.StatErr, dir)
	case len(files.Present) > 0:
		return fmt.Sprintf("A CA already exists in %s (%s), so no certificates were generated: replacing it would invalidate every certificate issued from it. Choose another output directory, issue certificates from the existing CA with: gaia certs create-server <hostname>, or replace the CA deliberately from the command line with: gaia certs generate --force",
			dir, strings.Join(files.Present, ", "))
	}
	return ""
}

// generateCerts generates a CA, a server certificate and a client certificate in
// outPath and reports the outcome in the status line. It refuses, before writing
// anything, when a CA already exists in outPath or the directory cannot be
// inspected.
func (m *model) generateCerts(outPath, caName, serverName, clientName string) {
	cfg := *m.config
	cfg.TLS.CertsDirectory = outPath

	if msg := existingCAMessage(&cfg); msg != "" {
		m.setError(msg)
		return
	}

	var err error
	if err = certs.GenerateCA(&cfg, caName); err != nil {
		err = fmt.Errorf("generating CA failed: %w", err)
	} else if err = certs.GenerateServerCertificate(&cfg, serverName); err != nil {
		err = fmt.Errorf("generating server certificate failed: %w", err)
	} else if err = certs.GenerateClientCertificate(&cfg, clientName); err != nil {
		err = fmt.Errorf("generating client certificate failed: %w", err)
	}

	if err != nil {
		m.setError(fmt.Sprintf("Error generating certificates: %v", err))
	} else {
		m.setSuccess(fmt.Sprintf("Certificates generated successfully in %s/", outPath))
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
		m.setInfo(fmt.Sprintf("Registering client '%s'...", msg.ClientName))
		return m, registerClientCmd(m.config, msg.ClientName)
	case clientRegisteredMsg:
		if msg.err != nil {
			m.setError(fmt.Sprintf("Error registering client: %v", msg.err))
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
