package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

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

// Update is called when a message is received. Messages that apply to every
// screen are handled first; everything else is dispatched to the active
// screen's handler registered in screenSpecs.
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeSubModels()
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
		if m.width > 0 {
			// The menu's item count changed with the daemon state; re-fit it.
			m.resizeSubModels()
		}
		return true, m, nil
	case backToDataManagementMsg:
		m.activeScreen = dataManagement
		return true, m, nil
	}
	return false, m, nil
}
