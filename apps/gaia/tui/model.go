package tui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/huh"
	"github.com/stain-win/gaia/apps/gaia/config"
)

// messageType identifies the severity of a status message.
type messageType int

const (
	msgInfo messageType = iota
	msgSuccess
	msgError
	msgWarning
)

type screen int

const (
	splashScreen screen = iota // Animated splash on startup
	mainMenu
	dataManagement
	addRecord
	accessManagement // Renamed from certManagement
	certManagement   // Submenu for certificates
	policyManagement // New: Submenu for policies
	createCerts
	registerClient
	listRecords
	unlockScreen
	listPolicies       // New: List all policies
	viewPolicy         // New: View specific policy
	createPolicy       // New: Create/edit policy
	deletePolicy       // New: Delete policy with confirmation
	editPolicy         // New: Edit existing policy
	selectPolicyClient // New: Select client for policy operations
	policyExport       // New: Export policy
	listClients        // List registered clients / certificates
	settingsScreen     // View and edit the configuration
	numScreens         // sentinel, keep last
)

// registeredClientItem holds display data for a registered client on the list clients screen.
type registeredClientItem struct {
	name        string
	status      string
	timeCreated string
}

// menuItem is one entry of a navigation menu. note marks an entry whose
// description is a caveat: it cannot be used in the current daemon state.
type menuItem struct {
	title string
	desc  string
	note  bool
}

func (i menuItem) Title() string       { return i.title }
func (i menuItem) Description() string { return i.desc }
func (i menuItem) FilterValue() string { return i.title }

// Noted reports whether the description is a caveat (see notedItem).
func (i menuItem) Noted() bool { return i.note }

// model holds the state for the main TUI application.
type model struct {
	activeScreen            screen
	splash                  *splashModel
	splashComplete          bool
	mainMenu                list.Model
	dataMenu                list.Model
	accessMenu              list.Model // New: Access management menu
	certMenu                list.Model
	policyMenu              list.Model // New: Policy management menu
	addRecordFormModel      *addRecordFormModel
	registerClientFormModel *registerClientFormModel
	quitting                bool
	certForm                *huh.Form
	caName                  string
	serverName              string
	clientName              string
	outputPath              string
	help                    help.Model
	width                   int
	height                  int
	clients                 []string
	daemonStatus            string
	config                  *config.Config
	inspector               *inspectorModel
	unlockFormModel         *unlockFormModel
	statusMessage           string
	statusMessageType       messageType
	// busy marks the status message as work in progress: a daemon call is
	// running and its reply will replace the message. The message bar shows
	// it with the turning globe.
	busy bool
	// anim is the state of the frame animations (see anim.go).
	anim animState
	// menuShapes is the density each navigation menu was last fitted with.
	menuShapes map[screen]itemDelegate
	// Certificate/client list state
	registeredClients []registeredClientItem
	// Policy management state
	policies           []policyListItem
	policyListView     list.Model
	clientSelectorForm *huh.Form
	selectedPolicy     *policyDetailModel
	policyEditorModel  *policyEditorModel
	policyDeleteModel  *policyDeleteModel
	selectedClientName string // For policy operations
	policyOperation    string // Tracks pending operation: view, edit, create, delete, export
	// configPath is the config file the TUI was started with; "" means the
	// platform default. settings is nil until the screen is first opened.
	configPath string
	settings   *settingsModel
}

// settingsMenuDesc describes the Settings entry of the main menu.
const settingsMenuDesc = "See how Gaia is configured and change what is safe to change"

// menuItems defines the items for the main menu.
var menuItems = []list.Item{
	menuItem{title: "Manage Data", desc: "Add, view, or delete secret records"},
	menuItem{title: "Manage Access", desc: "Manage certificates and authorization policies"},
	menuItem{title: "Settings", desc: settingsMenuDesc},
	menuItem{title: "Quit", desc: "Exit the Gaia application (q)"},
}

// dataMenuItems defines the items for the data management menu.
var dataMenuItems = []list.Item{
	menuItem{title: "Add New Record", desc: "Add a new secret record to Gaia"},
	menuItem{title: "List All Records", desc: "View records in the database"},
	menuItem{title: "Back", desc: "Return to the main menu (b)"},
}

// accessMenuItems defines the items for the access management menu.
var accessMenuItems = []list.Item{
	menuItem{title: "Manage Certificates", desc: "View and manage mTLS certificates"},
	menuItem{title: "Manage Policies", desc: "View and manage authorization policies"},
	menuItem{title: "Back", desc: "Return to the main menu (b)"},
}

// certMenuItems defines the items for the certificate management menu.
var certMenuItems = []list.Item{
	menuItem{title: "Create New Certificates", desc: "Generate a new set of mTLS certificates"},
	menuItem{title: "Register Client", desc: "Register a new client for namespacing and mTLS"},
	menuItem{title: "List Existing Certificates", desc: "View all certificates known to Gaia"},
	menuItem{title: "Back", desc: "Return to access management (b)"},
}

// policyMenuItems defines the items for the policy management menu.
var policyMenuItems = []list.Item{
	menuItem{title: "List All Policies", desc: "View all authorization policies"},
	menuItem{title: "View Policy", desc: "View details of a specific policy"},
	menuItem{title: "Create New Policy", desc: "Create a new authorization policy"},
	menuItem{title: "Edit Policy", desc: "Edit an existing policy"},
	menuItem{title: "Delete Policy", desc: "Remove an authorization policy"},
	menuItem{title: "Export Policy", desc: "Export a policy to JSON/YAML file"},
	menuItem{title: "Back", desc: "Return to access management (b)"},
}

// initialModel creates the starting state of the TUI.
func initialModel(config *config.Config) *model {
	mainList := newMenuList(menuItems)
	dataList := newMenuList(dataMenuItems)
	accessList := newMenuList(accessMenuItems)
	certList := newMenuList(certMenuItems)
	policyList := newMenuList(policyMenuItems)

	m := model{
		activeScreen:            splashScreen,
		splash:                  newSplashModel(),
		anim:                    animState{motion: motionEnabled()},
		mainMenu:                mainList,
		dataMenu:                dataList,
		accessMenu:              accessList,
		certMenu:                certList,
		policyMenu:              policyList,
		help:                    help.New(),
		addRecordFormModel:      newAddRecordFormModel(nil),
		registerClientFormModel: newRegisterClientFormModel(),
		unlockFormModel:         newUnlockFormModel(),
		daemonStatus:            "",
		config:                  config,
		inspector:               newInspectorModel(config),
	}

	if !m.anim.motion {
		// Animations are off: no splash, straight to the main menu.
		m.splash = nil
		m.splashComplete = true
		m.activeScreen = mainMenu
	}

	m.certForm = newForm(
		huh.NewGroup(
			huh.NewInput().Key("caName").Title("CA Common Name").Placeholder("e.g., gaia-ca").Value(&m.caName),
			huh.NewInput().Key("serverName").Title("Server Common Name").Placeholder("e.g., localhost").Value(&m.serverName),
			huh.NewInput().Key("clientName").Title("Client Common Name").Placeholder("e.g., gaia_client").Value(&m.clientName),
			huh.NewInput().Key("outputPath").Title("Output Directory").Placeholder("./certs").Validate(validateOutputDir).Value(&m.outputPath),
		),
	)

	return &m
}

// setStatus replaces the status message.
func (m *model) setStatus(msg string, t messageType, busy bool) {
	m.statusMessage = msg
	m.statusMessageType = t
	m.busy = busy
}

// setInfo sets the status message with info styling.
func (m *model) setInfo(msg string) { m.setStatus(msg, msgInfo, false) }

// setBusy sets an info message for work in progress: a daemon call has been
// sent and its reply will replace the message.
func (m *model) setBusy(msg string) { m.setStatus(msg, msgInfo, true) }

// setSuccess sets the status message with success styling.
func (m *model) setSuccess(msg string) { m.setStatus(msg, msgSuccess, false) }

// setError sets the status message with error styling.
func (m *model) setError(msg string) { m.setStatus(msg, msgError, false) }

// setWarning sets the status message with warning styling.
func (m *model) setWarning(msg string) { m.setStatus(msg, msgWarning, false) }

// clearStatus clears the status message.
func (m *model) clearStatus() { m.setStatus("", msgInfo, false) }
