package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/stain-win/gaia/apps/gaia/config"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
)

type inspectorPane int

const (
	clientsPane inspectorPane = iota
	secretsPane
)

// secretItem represents a single secret in the global list
type secretItem struct {
	client    string
	namespace string
	id        string
	value     string
}

func (i secretItem) Title() string { return i.id }

// Description names the namespace and the size of the value; the value itself
// is only ever shown in the detail pane.
func (i secretItem) Description() string {
	return fmt.Sprintf("%s %s %d bytes", i.namespace, glyphDot, len(i.value))
}
func (i secretItem) FilterValue() string { return i.id }

// clientListItem renders the client selector list
type clientListItem struct {
	name string
}

func (i clientListItem) Title() string       { return i.name }
func (i clientListItem) Description() string { return "" }
func (i clientListItem) FilterValue() string { return i.name }

type inspectorModel struct {
	config *config.Config
	width  int
	height int

	focusedPane inspectorPane
	clientsList list.Model
	secretsList list.Model
	viewport    viewport.Model

	// loading is true from Init until every client's secrets have arrived;
	// frame is the animation frame the loading globe is drawn at.
	loading bool
	frame   int

	allClients     []*pb.Client
	pendingClients int
	allData        map[string][]*pb.Namespace
	selectedClient string
	allSecrets     []secretItem
	// saveRecord stores a changed value; a test replaces it.
	saveRecord func(client, namespace, key, value string) tea.Cmd
	// notice is what the message bar has to say next; takeNotice hands it over.
	notice     string
	noticeType messageType

	// Edit form state
	editing       bool
	editForm      *huh.Form
	editKey       string
	editValue     string // as the field shows it
	editOriginal  string // as the daemon holds it
	editNamespace string
	editClient    string

	// Delete confirmation state
	deleting        bool
	deleteForm      *huh.Form
	deleteKey       string
	deleteNamespace string
	deleteClient    string
}

func newInspectorModel(cfg *config.Config) *inspectorModel {
	// Focus starts on the secrets; the client list holds its selection.
	clientsList := newItemList([]list.Item{}, itemDelegate{bar: true})
	secretsList := newItemList([]list.Item{}, itemDelegate{focused: true, desc: true, gap: true, bar: true})
	clientsList.SetStatusBarItemName("client", "clients")
	secretsList.SetStatusBarItemName("secret", "secrets")

	vp := viewport.New(0, 0)

	return &inspectorModel{
		config: cfg,
		saveRecord: func(client, namespace, key, value string) tea.Cmd {
			return addRecordToDaemonCmd(cfg, client, namespace, key, value)
		},
		focusedPane: secretsPane, // Default focus on secrets
		clientsList: clientsList,
		secretsList: secretsList,
		viewport:    vp,
		allData:     make(map[string][]*pb.Namespace),
		allSecrets:  []secretItem{},
	}
}

func (m *inspectorModel) Init() tea.Cmd {
	m.loading = true
	return fetchAllClientsCmd(m.config)
}

// updateFocusStates moves the accent to the focused pane's list.
func (m *inspectorModel) updateFocusStates() {
	m.fitLists()
}

func (m *inspectorModel) Update(msg tea.Msg) (*inspectorModel, tea.Cmd) {
	if m.deleting {
		return m.updateDeleteView(msg)
	}
	if m.editing {
		return m.updateEditView(msg)
	}

	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetSize(msg.Width, msg.Height)
		return m, nil

	case allClientsLoadedMsg:
		if msg.err != nil {
			m.loading = false
			m.note(msgError, fmt.Sprintf("Error loading clients: %s", errText(msg.err)))
			return m, nil
		}

		m.allClients = msg.clients

		items := make([]list.Item, len(m.allClients))
		for i, c := range m.allClients {
			items[i] = clientListItem{name: c.Name}
		}
		m.clientsList.SetItems(items)

		m.pendingClients = len(m.allClients)
		m.allData = make(map[string][]*pb.Namespace)

		if m.pendingClients == 0 {
			m.loading = false
			return m, nil
		}

		if len(m.allClients) > 0 {
			m.selectedClient = m.allClients[0].Name
			m.clientsList.Select(0)
		}

		for _, client := range m.allClients {
			cmds = append(cmds, fetchSecretsForClientCmd(m.config, client.Name))
		}
		m.updateFocusStates()

	case secretsForClientLoadedMsg:
		m.pendingClients--
		if msg.err == nil {
			m.allData[msg.clientName] = msg.namespaces
		}

		if m.pendingClients == 0 {
			m.loading = false
			m.rebuildSecretsList()
		}

	case recordAddedMsg:
		if msg.err != nil {
			m.note(msgError, fmt.Sprintf("The secret was not changed: %s", errText(msg.err)))
			return m, m.Init()
		}
		m.note(msgSuccess, "Secret updated.")
		return m, nil

	case recordDeletedMsg:
		if msg.err != nil {
			m.note(msgError, fmt.Sprintf("The secret was not deleted: %s", errText(msg.err)))
			return m, m.Init()
		}
		m.note(msgSuccess, fmt.Sprintf("Deleted '%s'.", msg.id))
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Back):
			if m.focusedPane == secretsPane && m.secretsList.FilterState() != list.Filtering {
				return m, func() tea.Msg { return backToDataManagementMsg{} }
			} else if m.focusedPane == clientsPane && m.clientsList.FilterState() != list.Filtering {
				m.focusedPane = secretsPane
				m.updateFocusStates()
				return m, nil
			}
		case key.Matches(msg, keys.Tab), key.Matches(msg, keys.ShiftTab):
			if m.focusedPane == clientsPane {
				m.focusedPane = secretsPane
			} else {
				m.focusedPane = clientsPane
			}
			m.updateFocusStates()
			return m, nil
		case msg.String() == "d" || msg.String() == "delete":
			if m.focusedPane == secretsPane &&
				m.secretsList.SelectedItem() != nil &&
				m.secretsList.FilterState() != list.Filtering {
				return m.startDeleting()
			}
		case key.Matches(msg, keys.Enter):
			if m.focusedPane == secretsPane && m.secretsList.SelectedItem() != nil {
				return m.startEditing()
			} else if m.focusedPane == clientsPane {
				// Only move to secrets pane if the selected client has secrets
				if len(m.allSecrets) > 0 {
					m.focusedPane = secretsPane
					m.updateFocusStates()
				}
				return m, nil
			}
		}
	}

	var cmd tea.Cmd
	switch m.focusedPane {
	case clientsPane:
		var oldClient string
		if item, ok := m.clientsList.SelectedItem().(clientListItem); ok {
			oldClient = item.name
		}

		m.clientsList, cmd = m.clientsList.Update(msg)

		var newClient string
		if item, ok := m.clientsList.SelectedItem().(clientListItem); ok {
			newClient = item.name
		}

		// If selection changed, immediately update the secrets list
		if newClient != "" && oldClient != newClient {
			m.selectedClient = newClient
			m.rebuildSecretsList()
		}
	case secretsPane:
		m.secretsList, cmd = m.secretsList.Update(msg)
		m.updateDetailView()
	}
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *inspectorModel) rebuildSecretsList() {
	m.allSecrets = []secretItem{}
	if namespaces, ok := m.allData[m.selectedClient]; ok {
		for _, ns := range namespaces {
			for _, sec := range ns.Secrets {
				m.allSecrets = append(m.allSecrets, secretItem{
					client:    m.selectedClient,
					namespace: ns.Name,
					id:        sec.Id,
					value:     sec.Value,
				})
			}
		}
	}

	m.refreshSecretItems()
	m.updateDetailView()
}

// note leaves a message for the message bar.
func (m *inspectorModel) note(t messageType, text string) {
	m.notice, m.noticeType = text, t
}

// takeNotice returns the message left by note, once.
func (m *inspectorModel) takeNotice() (string, messageType, bool) {
	text := m.notice
	m.notice = ""
	return text, m.noticeType, text != ""
}

// refreshSecretItems shows allSecrets in the list and the detail pane.
func (m *inspectorModel) refreshSecretItems() {
	items := make([]list.Item, len(m.allSecrets))
	for i, s := range m.allSecrets {
		items[i] = s
	}
	m.secretsList.SetItems(items)
	m.updateDetailView()
}

func (m *inspectorModel) startEditing() (*inspectorModel, tea.Cmd) {
	item, ok := m.secretsList.SelectedItem().(secretItem)
	if !ok {
		return m, nil
	}

	if !canEditValue(item.value) {
		m.note(msgWarning, fmt.Sprintf("The editor cannot hold the value of '%s' without changing it. Change it with gaia secrets import and --overwrite.", item.id))
		return m, nil
	}

	m.editing = true
	m.editKey = item.id
	m.editOriginal = item.value
	m.editValue = showValue(item.value)
	m.editNamespace = item.namespace
	m.editClient = item.client

	input := newValueField(&m.editValue).
		Title(fmt.Sprintf("New value for %s", m.editKey)).
		Description(fmt.Sprintf("Client: %s %s Namespace: %s", m.editClient, glyphDot, m.editNamespace))

	m.editForm = newDialogForm(false, huh.NewGroup(input))
	m.fitDialogs()
	return m, m.editForm.Init()
}

func (m *inspectorModel) updateEditView(msg tea.Msg) (*inspectorModel, tea.Cmd) {
	// Intercept ESC before passing to the form for immediate cancel
	if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "esc" {
		m.editing = false
		return m, nil
	}

	msg = forValueField(m.editForm, msg)
	if refused, ok := msg.(pasteRefusedMsg); ok {
		return m, func() tea.Msg { return refused }
	}

	var cmds []tea.Cmd
	form, cmd := m.editForm.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.editForm = f
	}
	cmds = append(cmds, cmd)

	if m.editForm.State == huh.StateCompleted {
		newValue := readValue(m.editForm.GetString("value"))
		m.editing = false
		if newValue == m.editOriginal {
			m.note(msgInfo, fmt.Sprintf("'%s' is unchanged.", m.editKey))
			return m, tea.Batch(cmds...)
		}

		// Optimistically update local data
		for i, s := range m.allSecrets {
			if s.id == m.editKey && s.namespace == m.editNamespace && s.client == m.editClient {
				m.allSecrets[i].value = newValue
				break
			}
		}

		// Refresh list items
		m.refreshSecretItems()

		// Send update to daemon
		cmds = append(cmds, m.saveRecord(m.editClient, m.editNamespace, m.editKey, newValue))
	} else if m.editForm.State == huh.StateAborted {
		m.editing = false
	}

	return m, tea.Batch(cmds...)
}

func (m *inspectorModel) startDeleting() (*inspectorModel, tea.Cmd) {
	item, ok := m.secretsList.SelectedItem().(secretItem)
	if !ok {
		return m, nil
	}

	m.deleting = true
	m.deleteKey = item.id
	m.deleteNamespace = item.namespace
	m.deleteClient = item.client

	var confirmed bool
	m.deleteForm = newDialogForm(true,
		huh.NewGroup(
			huh.NewConfirm().
				Key("confirm").
				Title(fmt.Sprintf("Delete secret '%s'?", item.id)).
				Description(fmt.Sprintf("Client: %s %s Namespace: %s\nThis action is irreversible.", item.client, glyphDot, item.namespace)).
				Affirmative("Yes, delete").
				Negative("No, cancel").
				Value(&confirmed),
		),
	)
	m.fitDialogs()
	return m, m.deleteForm.Init()
}

func (m *inspectorModel) updateDeleteView(msg tea.Msg) (*inspectorModel, tea.Cmd) {
	// Intercept ESC for immediate cancel
	if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "esc" {
		m.deleting = false
		return m, nil
	}

	var cmds []tea.Cmd
	form, cmd := m.deleteForm.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.deleteForm = f
	}
	cmds = append(cmds, cmd)

	switch m.deleteForm.State {
	case huh.StateCompleted:
		confirmed := m.deleteForm.GetBool("confirm")
		m.deleting = false

		if confirmed {
			// Optimistically remove from local list
			filtered := make([]secretItem, 0, len(m.allSecrets))
			for _, s := range m.allSecrets {
				if s.id != m.deleteKey || s.namespace != m.deleteNamespace || s.client != m.deleteClient {
					filtered = append(filtered, s)
				}
			}
			m.allSecrets = filtered

			m.refreshSecretItems()
			m.note(msgInfo, fmt.Sprintf("Deleting '%s'...", m.deleteKey))
			cmds = append(cmds, deleteRecordFromDaemonCmd(m.config, m.deleteClient, m.deleteNamespace, m.deleteKey))
		}
	case huh.StateAborted:
		m.deleting = false
	}

	return m, tea.Batch(cmds...)
}

// updateDetailView fills the detail pane with the selected secret. The value
// is shown as it is stored, wrapped to the pane.
func (m *inspectorModel) updateDetailView() {
	item, ok := m.secretsList.SelectedItem().(secretItem)
	if !ok {
		m.viewport.SetContent("")
		return
	}
	w := max(m.viewport.Width, 1)

	field := func(label, value string, style lipgloss.Style) string {
		const labelW = 11
		return detailKeyStyle.Render(fmt.Sprintf("%-*s", labelW, label)) +
			style.Render(truncateCells(value, max(w-labelW, 1)))
	}

	sb := strings.Builder{}
	sb.WriteString(field("KEY", item.id, detailStrongStyle))
	sb.WriteString("\n")
	sb.WriteString(field("NAMESPACE", item.namespace, detailValueStyle))
	sb.WriteString("\n")
	sb.WriteString(field("CLIENT", item.client, detailValueStyle))
	sb.WriteString("\n")
	sb.WriteString(separatorStyle.Render(strings.Repeat(glyphRule, w)))
	sb.WriteString("\n")
	sb.WriteString(detailKeyStyle.Render("VALUE"))
	sb.WriteString("\n")
	sb.WriteString(detailValueStyle.Width(w).Render(displayValue(item.value)))

	m.viewport.SetContent(sb.String())
}

// summary is the fact shown beside the screen heading: how much is loaded.
func (m *inspectorModel) summary() string {
	if m.loading {
		return ""
	}
	s := countLabel(len(m.allClients), "client", "clients")
	if m.selectedClient != "" {
		s += fmt.Sprintf(" %s %s in %s", glyphDot, countLabel(len(m.allSecrets), "secret", "secrets"), m.selectedClient)
	}
	return s
}

// help returns the key hints for what the inspector is doing right now.
func (m *inspectorModel) help() []helpEntry {
	switch {
	case m.deleting:
		return helpConfirm
	case m.editing:
		return []helpEntry{{"enter", "save"}, {"alt+enter", "new line"}, {"esc", "cancel"}}
	case m.secretsList.FilterState() == list.Filtering || m.clientsList.FilterState() == list.Filtering:
		return helpFilter
	case m.loading:
		return []helpEntry{{"b/esc", "back"}}
	case m.focusedPane == clientsPane:
		return []helpEntry{{"↑/↓", "choose client"}, {"/", "filter"}, {"tab/esc", "back to secrets"}}
	}
	return nil
}

// paneSizes splits the inspector into the list column and the detail pane.
// The separator between them takes three cells.
func (m *inspectorModel) paneSizes() (leftW, rightW int) {
	leftW = min(max(m.width/3, 22), 40)
	if leftW > m.width/2 {
		leftW = max(m.width/2, 1)
	}
	return leftW, max(m.width-leftW-3, 1)
}

// stacked reports whether the inspector is too short to show both lists; it
// then shows only the focused one.
func (m *inspectorModel) stacked() bool { return m.height < 9 }

// listHeights splits the list column between the clients and the secrets.
// Each list has a one-row label and a blank row separates the two.
func (m *inspectorModel) listHeights() (clientsH, secretsH int) {
	if m.stacked() {
		return max(m.height-1, 1), max(m.height-1, 1)
	}
	room := m.height - 3
	clientsH = min(max(len(m.clientsList.Items()), 3), max(room/3, 3))
	return clientsH, max(room-clientsH, 1)
}

// fitLists sizes both lists and gives the accent to the focused one.
func (m *inspectorModel) fitLists() {
	if m.width <= 0 || m.height <= 0 {
		return
	}
	leftW, _ := m.paneSizes()
	clientsH, secretsH := m.listHeights()

	fitItemList(&m.clientsList, itemDelegate{focused: m.focusedPane == clientsPane, bar: true}, leftW, clientsH)

	d := shapeFor(min(len(m.secretsList.VisibleItems()), 3), secretsH)
	d.focused, d.bar = m.focusedPane == secretsPane, true
	fitItemList(&m.secretsList, d, leftW, secretsH)
}

// fitDialogs sizes the edit and delete forms for the dialog box.
func (m *inspectorModel) fitDialogs() {
	w, h := dialogInnerWidth(m.width), max(m.height-dialogChromeRows, 1)
	if m.editing {
		fitForm(m.editForm, w, h)
	}
	if m.deleting {
		fitForm(m.deleteForm, w, h)
	}
}

// paneLabel renders the label above a list: its name, the number of items and
// the filter in force, if any.
func paneLabel(name string, l *list.Model, focused bool, w int) string {
	label := sectionLabel(name, focused) + " " + detailKeyStyle.Render(fmt.Sprintf("%d", len(l.Items())))
	if l.FilterState() == list.FilterApplied {
		label = sectionLabel(name, focused) + " " + pill("filter: "+l.FilterValue(), pillKey)
	}
	return strings.Repeat(" ", itemGutter) + lipgloss.NewStyle().MaxWidth(max(w-itemGutter, 1)).Render(label)
}

func (m *inspectorModel) View() string {
	if m.editing {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			dialog("", m.editForm.View(), m.width, false))
	}
	if m.deleting {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			dialog("", m.deleteForm.View(), m.width, true))
	}
	if m.loading {
		label := "Loading secrets"
		if m.pendingClients > 0 {
			label = fmt.Sprintf("Loading secrets %s %s to go", glyphDot, countLabel(m.pendingClients, "client", "clients"))
		}
		return loadingState(label, m.frame, m.width)
	}
	if len(m.allClients) == 0 {
		return emptyState("No clients registered", "Register one from Access "+glyphCrumb+" Certificates "+glyphCrumb+" Register Client", m.width)
	}

	leftW, rightW := m.paneSizes()
	clientsLabel := paneLabel("Clients", &m.clientsList, m.focusedPane == clientsPane, leftW)
	secretsLabel := paneLabel("Secrets", &m.secretsList, m.focusedPane == secretsPane, leftW)

	var left string
	switch {
	case m.stacked() && m.focusedPane == clientsPane:
		left = lipgloss.JoinVertical(lipgloss.Left, clientsLabel, m.clientsList.View())
	case m.stacked():
		left = lipgloss.JoinVertical(lipgloss.Left, secretsLabel, m.secretsList.View())
	default:
		left = lipgloss.JoinVertical(lipgloss.Left,
			clientsLabel, m.clientsList.View(), "", secretsLabel, m.secretsList.View())
	}

	right := m.viewport.View()
	if len(m.allSecrets) == 0 {
		right = emptyState("No secrets for "+m.selectedClient, "Add one from Data "+glyphCrumb+" Add New Record", rightW)
	}

	rule := strings.TrimSuffix(strings.Repeat(" "+separatorStyle.Render("│")+" \n", m.height), "\n")
	return lipgloss.JoinHorizontal(lipgloss.Top,
		boxBlock(left, leftW, m.height), rule, boxBlock(right, rightW, m.height))
}

// SetSize fits the inspector into w columns and h rows.
func (m *inspectorModel) SetSize(w, h int) {
	resized := w != m.width || h != m.height
	m.width = w
	m.height = h

	m.fitLists()
	m.fitDialogs()

	_, rightW := m.paneSizes()
	m.viewport.Width = rightW
	m.viewport.Height = max(h, 1)
	if resized {
		m.updateDetailView()
	}
}
