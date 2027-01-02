package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/huh"
	"github.com/stain-win/gaia/apps/gaia/policy"
)

// policyListItem represents a policy in the list view
type policyListItem struct {
	clientName string
	ruleCount  int
	summary    string
}

func (i policyListItem) Title() string { return i.clientName }
func (i policyListItem) Description() string {
	return fmt.Sprintf("%s %s %s", countLabel(i.ruleCount, "rule", "rules"), glyphDot, i.summary)
}
func (i policyListItem) FilterValue() string { return i.clientName }

// policyDetailModel represents the detailed view of a single policy
type policyDetailModel struct {
	policy   policy.Policy
	viewport viewport.Model
	ready    bool
}

func newPolicyDetailModel(pol policy.Policy) *policyDetailModel {
	return &policyDetailModel{
		policy:   pol,
		viewport: viewport.New(contentMaxWidth, 20),
		ready:    false,
	}
}

// setSize fits the detail view into width columns and height rows.
func (m *policyDetailModel) setSize(width, height int) {
	m.viewport.Width = max(width, 1)
	m.viewport.Height = max(height, 1)
	m.ready = true
	m.updateContent()
}

// capabilityPill renders one capability. Reading is the quiet one; anything
// that changes data stands out.
func capabilityPill(c policy.Capability) string {
	switch c {
	case policy.CapabilityRead, policy.CapabilityList:
		return pill(string(c), pillSuccess)
	case policy.CapabilityDelete:
		return pill(string(c), pillDanger)
	default:
		return pill(string(c), pillWarning)
	}
}

// updateContent lays the policy out as one block per rule.
func (m *policyDetailModel) updateContent() {
	w := max(m.viewport.Width, 1)
	if len(m.policy.Rules) == 0 {
		m.viewport.SetContent(emptyState("This policy has no rules", "The client has no access to any secret", w))
		return
	}

	const labelW = 14
	field := func(label, value string) string {
		return strings.Repeat(" ", itemGutter) + detailKeyStyle.Render(fmt.Sprintf("%-*s", labelW, label)) + value
	}
	valueW := max(w-itemGutter-labelW, 1)

	var blocks []string
	for i, rule := range m.policy.Rules {
		caps := make([]string, len(rule.Capabilities))
		for j, capability := range rule.Capabilities {
			caps[j] = capabilityPill(capability)
		}
		lines := []string{
			sectionLabel(fmt.Sprintf("Rule %d", i+1), false),
			field("path", detailStrongStyle.Render(truncateCells(rule.Path, valueW))),
			field("capabilities", strings.Join(caps, " ")),
		}
		if rule.Description != "" {
			lines = append(lines, field("description", detailValueStyle.Render(truncateCells(rule.Description, valueW))))
		}
		blocks = append(blocks, strings.Join(lines, "\n"))
	}
	m.viewport.SetContent(strings.Join(blocks, "\n\n"))
}

// renderPolicyList builds the filterable list of policies, sized to width
// columns and height rows.
func renderPolicyList(policies []policyListItem, width, height int) list.Model {
	items := make([]list.Item, len(policies))
	for i, p := range policies {
		items[i] = p
	}

	d := policyListDelegate(height)
	l := newItemList(items, d)
	l.SetStatusBarItemName("policy", "policies")
	fitItemList(&l, d, width, height)
	return l
}

// buildAccessSummary creates a short summary of what a policy grants access to
func buildAccessSummary(pol policy.Policy) string {
	if len(pol.Rules) == 0 {
		return "No access"
	}

	hasCommon := false
	hasOwn := false
	crossAccess := 0

	for _, rule := range pol.Rules {
		if strings.HasPrefix(rule.Path, "common/") || rule.Path == "common/*" {
			hasCommon = true
		} else if strings.HasPrefix(rule.Path, pol.ClientName+"/") || rule.Path == pol.ClientName+"/*" {
			hasOwn = true
		} else {
			crossAccess++
		}
	}

	var parts []string
	if hasOwn {
		parts = append(parts, "own namespace")
	}
	if hasCommon {
		parts = append(parts, "common")
	}
	if crossAccess > 0 {
		parts = append(parts, fmt.Sprintf("+%d cross-namespace", crossAccess))
	}

	if len(parts) == 0 {
		return "custom access"
	}

	return strings.Join(parts, ", ")
}

// Policy Editor with huh forms

// policyEditorModel handles creating and editing policies
type policyEditorModel struct {
	form                 *huh.Form
	clientName           string
	existingPolicy       *policy.Policy
	step                 int // 0=client selection, 1=template/manual, 2=rule building
	rules                []policy.PolicyRule
	selectedTemplate     string
	ruleForm             *huh.Form // Active rule editing form
	editingRule          *policy.PolicyRule
	selectedCapabilities []string // Bound to the MultiSelect in the rule form
}

func newPolicyEditorModel(clientName string, existingPolicy *policy.Policy) *policyEditorModel {
	editor := &policyEditorModel{
		clientName:     clientName,
		existingPolicy: existingPolicy,
		step:           0,
		rules:          []policy.PolicyRule{},
	}

	if existingPolicy != nil {
		editor.rules = existingPolicy.Rules
		editor.step = 2 // Jump to rule editing
	}

	return editor
}

func (m *policyEditorModel) Init() *huh.Form {
	if m.clientName == "" {
		// Step 0: Client selection
		return newForm(
			huh.NewGroup(
				huh.NewInput().
					Key("clientName").
					Title("Client Name").
					Description("Name of the client (must match certificate CN)").
					Placeholder("myapp").
					Validate(func(s string) error {
						if s == "" {
							return fmt.Errorf("client name is required")
						}
						if s == "common" || s == "gaia" {
							return fmt.Errorf("'%s' is a reserved name", s)
						}
						return nil
					}),
			),
		)
	}

	// Step 1: Template selection (for new policies)
	if m.existingPolicy == nil && m.step == 0 {
		return newForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Key("template").
					Title("Policy Template").
					Description("A starting set of rules. You can add more in the next step.").
					Options(
						huh.NewOption("Default (own namespace + common read)", "default"),
						huh.NewOption("Read-Only Monitoring", "readonly"),
						huh.NewOption("Microservices (cross-namespace access)", "microservices"),
						huh.NewOption("Custom (start from scratch)", "custom"),
					).
					Value(&m.selectedTemplate),
			),
		)
	}

	// Step 2: Rule building - show the rule editor form
	if m.step == 2 {
		return m.initRuleForm()
	}

	return nil
}

func (m *policyEditorModel) applyTemplate() {
	switch m.selectedTemplate {
	case "default":
		m.rules = policy.CreateDefaultPolicy(m.clientName).Rules
	case "readonly":
		m.rules = []policy.PolicyRule{
			{
				Path:         "*/production/*",
				Capabilities: []policy.Capability{policy.CapabilityRead, policy.CapabilityList},
				Description:  "Read-only access to all production namespaces",
			},
		}
	case "microservices":
		m.rules = []policy.PolicyRule{
			{
				Path:         "common/*",
				Capabilities: []policy.Capability{policy.CapabilityRead},
				Description:  "Read common secrets",
			},
			{
				Path:         m.clientName + "/*",
				Capabilities: []policy.Capability{policy.CapabilityRead, policy.CapabilityWrite, policy.CapabilityDelete, policy.CapabilityList},
				Description:  "Full access to own namespace",
			},
		}
	case "custom":
		m.rules = []policy.PolicyRule{}
	}
}

func (m *policyEditorModel) buildPolicy() policy.Policy {
	return policy.Policy{
		ClientName: m.clientName,
		Rules:      m.rules,
	}
}

// initRuleForm initializes a new rule editing form using createRuleForm.
func (m *policyEditorModel) initRuleForm() *huh.Form {
	m.editingRule = &policy.PolicyRule{}
	m.selectedCapabilities = nil
	m.ruleForm = createRuleForm(m.editingRule, &m.selectedCapabilities)
	return m.ruleForm
}

// addRule appends the currently editing rule to the rules list.
func (m *policyEditorModel) addRule() {
	if m.editingRule != nil && m.editingRule.Path != "" {
		caps := make([]policy.Capability, len(m.selectedCapabilities))
		for i, c := range m.selectedCapabilities {
			caps[i] = policy.Capability(c)
		}
		m.editingRule.Capabilities = caps
		m.rules = append(m.rules, *m.editingRule)
		m.editingRule = nil
		m.ruleForm = nil
		m.selectedCapabilities = nil
	}
}

// Rule editor form
func createRuleForm(rule *policy.PolicyRule, selectedCaps *[]string) *huh.Form {
	if rule == nil {
		rule = &policy.PolicyRule{}
	}

	// Pre-select capabilities from existing rule
	var hasRead, hasWrite, hasDelete, hasList bool
	for _, capability := range rule.Capabilities {
		switch capability {
		case policy.CapabilityRead:
			hasRead = true
		case policy.CapabilityWrite:
			hasWrite = true
		case policy.CapabilityDelete:
			hasDelete = true
		case policy.CapabilityList:
			hasList = true
		}
	}

	return newForm(
		huh.NewGroup(
			huh.NewInput().
				Key("path").
				Title("Path Pattern").
				Description("e.g., common/*, myapp/production/*").
				Placeholder("common/*").
				Value(&rule.Path).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("path is required")
					}
					return nil
				}),
			huh.NewMultiSelect[string]().
				Key("capabilities").
				Title("Capabilities").
				Description("Select allowed actions").
				Options(
					huh.NewOption("Read (get secrets)", "read").Selected(hasRead),
					huh.NewOption("Write (add/update secrets)", "write").Selected(hasWrite),
					huh.NewOption("Delete (remove secrets)", "delete").Selected(hasDelete),
					huh.NewOption("List (list namespaces)", "list").Selected(hasList),
				).
				Value(selectedCaps),
			huh.NewInput().
				Key("description").
				Title("Description (optional)").
				Placeholder("Access description").
				Value(&rule.Description),
		),
	)
}

// Policy delete confirmation model
type policyDeleteModel struct {
	clientName string
	policy     policy.Policy
	form       *huh.Form
}

// newPolicyDeleteModel builds the confirmation for deleting a client's policy.
// The answer is read from the form with GetBool("confirm") once it completes;
// the bound variable only gives the dialog its starting answer, "No, cancel".
func newPolicyDeleteModel(clientName string, pol policy.Policy) *policyDeleteModel {
	var confirmed bool
	form := newDialogForm(true,
		huh.NewGroup(
			huh.NewConfirm().
				Key("confirm").
				Title(fmt.Sprintf("Delete policy for '%s'?", clientName)).
				Description(fmt.Sprintf("This will remove %d rules and deny all access. This action cannot be undone.", len(pol.Rules))).
				Affirmative("Yes, delete").
				Negative("No, cancel").
				Value(&confirmed),
		),
	)

	return &policyDeleteModel{
		clientName: clientName,
		policy:     pol,
		form:       form,
	}
}

// Policy export functionality
func exportPolicyToFile(pol policy.Policy, format string) error {
	filename := fmt.Sprintf("%s-policy-%s.%s", pol.ClientName, time.Now().Format("20060102-150405"), format)

	var data []byte
	var err error

	if format == "json" {
		data, err = json.MarshalIndent(pol, "", "  ")
	} else {
		// YAML format (simple implementation)
		data = []byte(formatPolicyAsYAML(pol))
	}

	if err != nil {
		return fmt.Errorf("failed to marshal policy: %w", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func formatPolicyAsYAML(pol policy.Policy) string {
	var b strings.Builder
	fmt.Fprintf(&b, "client_name: %s\n", pol.ClientName)
	b.WriteString("rules:\n")
	for _, rule := range pol.Rules {
		fmt.Fprintf(&b, "  - path: %s\n", rule.Path)
		b.WriteString("    capabilities:\n")
		for _, capability := range rule.Capabilities {
			fmt.Fprintf(&b, "      - %s\n", capability)
		}
		if rule.Description != "" {
			fmt.Fprintf(&b, "    description: %s\n", rule.Description)
		}
	}
	return b.String()
}

// Policy validation feedback
func validatePolicyWithFeedback(pol policy.Policy) (bool, []string) {
	var warnings []string

	err := policy.ValidatePolicy(pol)
	if err != nil {
		return false, []string{err.Error()}
	}

	// Check for common issues
	if len(pol.Rules) == 0 {
		warnings = append(warnings, "Policy has no rules - client will have no access")
	}

	// Check for overly permissive rules
	for i, rule := range pol.Rules {
		if rule.Path == "*" || rule.Path == "*/*" {
			warnings = append(warnings, fmt.Sprintf("Rule %d: Wildcard path '*' grants access to everything", i+1))
		}

		if len(rule.Capabilities) == 4 {
			warnings = append(warnings, fmt.Sprintf("Rule %d: All capabilities granted on %s", i+1, rule.Path))
		}
	}

	// Check for duplicate paths
	seen := make(map[string]bool)
	for i, rule := range pol.Rules {
		if seen[rule.Path] {
			warnings = append(warnings, fmt.Sprintf("Rule %d: Duplicate path '%s'", i+1, rule.Path))
		}
		seen[rule.Path] = true
	}

	return true, warnings
}

// Client selector for policy operations
func createClientSelector(clients []string, title string) *huh.Form {
	options := make([]huh.Option[string], len(clients))
	for i, client := range clients {
		options[i] = huh.NewOption(client, client)
	}

	var selected string
	return newForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Key("client").
				Title(title).
				Description("Every registered client is listed, with or without a policy.").
				Options(options...).
				Value(&selected),
		),
	)
}

// The answers to newExistingPolicyForm.
const (
	existingPolicyEdit    = "edit"
	existingPolicyReplace = "replace"
	existingPolicyCancel  = "cancel"
)

// newExistingPolicyForm asks what to do when a policy is to be created for a
// client that has one. The first choice loses nothing.
func newExistingPolicyForm(pol policy.Policy) *huh.Form {
	return newForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Key("existing").
				Title(fmt.Sprintf("'%s' already has a policy", pol.ClientName)).
				Description(fmt.Sprintf("It has %s. A new policy replaces all of it when you save.", countLabel(len(pol.Rules), "rule", "rules"))).
				Options(
					huh.NewOption("Edit the existing policy", existingPolicyEdit),
					huh.NewOption("Replace it with a new policy", existingPolicyReplace),
					huh.NewOption("Cancel", existingPolicyCancel),
				),
		),
	)
}

// guideLines is the height of the tallest template guide; every guide is
// padded to it so the form does not move as the cursor changes template.
var guideLines = func() int {
	n := 0
	for _, desc := range policyTemplateDescriptions {
		n = max(n, len(templateGuideLines(desc)))
	}
	return n
}()

// templateGuideLines drops the blank lines of a template description.
func templateGuideLines(desc string) []string {
	var lines []string
	for _, line := range strings.Split(desc, "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// showsGuide reports whether the editor is on the template step, where the
// guide to the template under the cursor is shown below the form.
func (m *policyEditorModel) showsGuide() bool {
	return m.clientName != "" && m.existingPolicy == nil && m.step == 0
}

// guideRows is the number of rows the guide and the gap above it take.
func (m *policyEditorModel) guideRows() int {
	if !m.showsGuide() {
		return 0
	}
	return guideLines + 2
}

// guide renders what the template under the cursor grants: its name as a
// label, its rules as a list and who it is meant for.
func (m *policyEditorModel) guide(w int) string {
	if !m.showsGuide() {
		return ""
	}
	tmpl := m.selectedTemplate
	if tmpl == "" {
		tmpl = "default"
	}
	textW := max(w-itemGutter, 1)
	out := make([]string, 0, guideLines)
	for i, line := range templateGuideLines(policyTemplateDescriptions[tmpl]) {
		pad := strings.Repeat(" ", itemGutter)
		switch {
		case i == 0:
			out = append(out, pad+sectionLabel(truncateCells(strings.TrimSuffix(line, ":"), textW), false))
		case strings.HasPrefix(line, "- "):
			out = append(out, pad+detailKeyStyle.Render(glyphDot)+" "+
				detailValueStyle.Render(truncateCells(strings.TrimPrefix(line, "- "), max(textW-2, 1))))
		default:
			out = append(out, pad+emptyHintStyle.Render(truncateCells(line, textW)))
		}
	}
	for len(out) < guideLines {
		out = append(out, "")
	}
	return strings.Join(out, "\n")
}

// Template descriptions for help text
var policyTemplateDescriptions = map[string]string{
	"default": `Default Policy:
- Read-only access to common/* (shared secrets)
- Full access to own namespace (read, write, delete, list)

Best for: Standard application clients`,

	"readonly": `Read-Only Monitoring:
- Read and list access to all production namespaces
- No write or delete permissions

Best for: Monitoring tools, audit systems`,

	"microservices": `Microservices Template:
- Read access to common secrets
- Full access to own namespace
- Add custom cross-service access as needed

Best for: Services that need to access other services' secrets`,

	"custom": `Custom Policy:
- Start with no rules
- Build policy from scratch
- Full control over all permissions

Best for: Special cases and fine-grained control`,
}
