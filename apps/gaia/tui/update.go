package tui

import (
	"errors"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"google.golang.org/grpc/status"
)

// errText returns the text of err for a status message. A gRPC error reads
// "rpc error: code = Unauthenticated desc = invalid passphrase"; the admin
// only needs the description, so the wrapper around it is dropped. Any other
// error is returned as it is.
func errText(err error) string {
	if err == nil {
		return ""
	}
	var rpc interface {
		error
		GRPCStatus() *status.Status
	}
	if errors.As(err, &rpc) {
		if desc := rpc.GRPCStatus().Message(); desc != "" {
			return strings.Replace(err.Error(), rpc.Error(), desc, 1)
		}
	}
	return err.Error()
}

func (m *model) Init() tea.Cmd {
	// Rebuild menu immediately with empty status (will be updated when status arrives)
	m.rebuildMainMenu()

	// Start splash animation alongside background status check
	var cmds []tea.Cmd
	if m.splash != nil {
		cmds = append(cmds, m.splash.Init())
	}
	cmds = append(cmds, checkStatusCmd(m.config))
	cmds = append(cmds, tea.Tick(m.config.GaiaTuiTickInterval, func(t time.Time) tea.Msg {
		return t
	}))
	return tea.Batch(cmds...)
}

// Update is called when a message is received. It wraps the dispatch with the
// two things every message shares: the sub-models are laid out again for
// whatever the message changed, and the animations that change calls for are
// started. The animation tick itself only advances the running animations.
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(uiTickMsg); ok {
		return m, m.advance()
	}

	before := m.snapshot()
	next, cmd := m.dispatch(msg)
	if m.width > 0 {
		m.resizeSubModels()
	}
	m.react(before)
	if tick := m.ensureTick(); tick != nil {
		cmd = tea.Batch(cmd, tick)
	}
	return next, cmd
}

// dispatch routes a message. Messages that apply to every screen are handled
// first; everything else goes to the active screen's handler registered in
// screenSpecs.
func (m *model) dispatch(msg tea.Msg) (tea.Model, tea.Cmd) {
	if handled, next, cmd := m.handleGlobal(msg); handled {
		return next, cmd
	}

	if m.activeScreen == splashScreen {
		// Splash handles its own animation via animationTickMsg
		return m, nil
	}

	if spec, ok := screenSpecs[m.activeScreen]; ok && spec.update != nil {
		return spec.update(m, msg)
	}
	return m, nil
}

// handleGlobal handles messages that apply to all screens. handled is false
// when the message should fall through to the active screen's handler: a
// non-quit key outside the splash, and a splash tick outside the splash.
func (m *model) handleGlobal(msg tea.Msg) (handled bool, next tea.Model, cmd tea.Cmd) {
	switch msg := msg.(type) {
	case time.Time:
		// Check status and schedule next tick
		return true, m, tea.Batch(
			checkStatusCmd(m.config),
			tea.Tick(m.config.GaiaTuiTickInterval, func(t time.Time) tea.Msg {
				return t
			}),
		)
	case pasteRefusedMsg:
		m.setWarning("The pasted text was left out: this field cannot hold it without changing it. Store the value with gaia secrets import.")
		return true, m, nil
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return true, m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			// While a screen is capturing text, a typed "q" is input, not a
			// shortcut: only ctrl+c quits there.
			if msg.Type != tea.KeyCtrlC && m.capturesText() {
				return false, m, nil
			}
			m.quitting = true
			return true, m, tea.Quit
		default:
			// Any key press during splash skips the animation
			if m.activeScreen == splashScreen {
				m.splashComplete = true
				m.activeScreen = mainMenu
				return true, m, nil
			}
		}
	case animationTickMsg:
		if m.activeScreen == splashScreen && m.splash != nil {
			done, cmd := m.splash.Update()
			if done {
				m.splashComplete = true
				m.activeScreen = mainMenu
				return true, m, nil
			}
			return true, m, cmd
		}
	case statusUpdatedMsg:
		// Set status - when err is present, status is already "offline"
		m.daemonStatus = msg.status
		// Rebuild main menu based on daemon state (locked/offline/unlocked)
		m.rebuildMainMenu()
		return true, m, nil
	case settingSavedMsg:
		m.settingSaved(msg)
		return true, m, nil
	case backToDataManagementMsg:
		m.activeScreen = dataManagement
		return true, m, nil
	}
	return false, m, nil
}
