package widgets

import (
	"fmt"
	"regexp"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

type LoadResolveDefectMetadataCmd struct {
	IssueKey string
}

type ResolveDefectFromModalCmd struct {
	IssueKey        string
	TransitionID    string
	TransitionLabel string
	Resolution      string
	VersionID       string
	VersionName     string
	FixedInBuild    string
	Comment         string
}

// ResolveDefectModal collects resolve-only fields for bug/defect issues.
type ResolveDefectModal struct {
	visible         bool
	width           int
	issue           *api.Issue
	loading         bool
	submitting      bool
	focusIndex      int
	pendingLoads    int
	transitionID    string
	transitionLabel string
	form            config.TransitionFormProfile
	fieldOrder      []string
	validationError string

	showCreateVersionConfirm bool
	pendingVersionName       string

	versionByName    map[string]string
	resolutionPicker *InlinePicker
	fixVersionPicker *InlinePicker
	fixedBuildPicker *InlinePicker
	commentInput     *TextInput
}

func NewResolveDefectModal() *ResolveDefectModal {
	resolutionPicker := NewInlinePicker("Resolution")
	fixVersionPicker := NewInlinePicker("Type to search fix versions...")
	fixedBuildPicker := NewInlinePicker("Type fixed-in-build value...")
	commentInput := NewTextInput(MultiLine, "Optional comment")
	commentInput.SetHeight(4)
	resolutionPicker.SetChoices([]string{"Fixed", "Done", "Won't Fix", "Cannot Reproduce", "Duplicate"})
	resolutionPicker.SetValue("Fixed")
	return &ResolveDefectModal{
		versionByName:    map[string]string{},
		resolutionPicker: resolutionPicker,
		fixVersionPicker: fixVersionPicker,
		fixedBuildPicker: fixedBuildPicker,
		commentInput:     commentInput,
	}
}

func (m *ResolveDefectModal) Show(issue *api.Issue, transitionID string, transitionLabel string, form config.TransitionFormProfile) tea.Cmd {
	m.visible = true
	m.issue = issue
	m.loading = true
	m.pendingLoads = 2
	m.submitting = false
	m.focusIndex = 0
	m.versionByName = map[string]string{}
	m.transitionID = transitionID
	m.transitionLabel = transitionLabel
	m.form = form
	m.fieldOrder = transitionFormFieldOrder(form)
	m.validationError = ""
	m.resolutionPicker.Reset()
	m.fixVersionPicker.Reset()
	m.fixedBuildPicker.Reset()
	m.commentInput.Reset()
	m.resolutionPicker.SetChoices([]string{"Fixed", "Done", "Won't Fix", "Cannot Reproduce", "Duplicate"})
	m.resolutionPicker.SetValue("Fixed")
	if issue == nil {
		return nil
	}
	currentFixVersion := ""
	if issue != nil && len(issue.FixVersions) > 0 {
		currentFixVersion = issue.FixVersions[0].Name
	}
	m.fixVersionPicker.SetValue(currentFixVersion)
	m.fixedBuildPicker.SetChoices(buildFixedInBuildSuggestions(issue.Key, currentFixVersion))
	m.fixedBuildPicker.SetValue(issue.Key)
	return tea.Batch(
		m.focusCurrent(),
		func() tea.Msg { return LoadResolveDefectMetadataCmd{IssueKey: issue.Key} },
	)
}

func transitionFormFieldOrder(form config.TransitionFormProfile) []string {
	order := make([]string, 0, len(form.Fields))
	for _, field := range form.Fields {
		switch strings.ToLower(strings.TrimSpace(field.Name)) {
		case "resolution", "fix_versions", "fixed_in_build", "comment":
			order = append(order, strings.ToLower(strings.TrimSpace(field.Name)))
		}
	}
	if len(order) == 0 {
		return []string{"resolution", "fix_versions", "fixed_in_build", "comment"}
	}
	return order
}

func (m *ResolveDefectModal) activeField() string {
	if m.focusIndex < 0 || m.focusIndex >= len(m.fieldOrder) {
		return ""
	}
	return m.fieldOrder[m.focusIndex]
}

func (m *ResolveDefectModal) Hide() {
	m.visible = false
	m.loading = false
	m.submitting = false
	m.pendingLoads = 0
	m.issue = nil
	m.transitionID = ""
	m.transitionLabel = ""
	m.showCreateVersionConfirm = false
	m.pendingVersionName = ""
	m.validationError = ""
	m.fieldOrder = nil
}

func (m *ResolveDefectModal) IsVisible() bool {
	return m.visible
}

func (m *ResolveDefectModal) SetWidth(width int) {
	m.width = width
	inputWidth := 46
	if width > 0 && width < 70 {
		inputWidth = width - 18
	}
	if inputWidth < 24 {
		inputWidth = 24
	}
	m.resolutionPicker.SetWidth(inputWidth)
	m.fixVersionPicker.SetWidth(inputWidth)
	m.fixedBuildPicker.SetWidth(inputWidth)
	m.commentInput.SetWidth(inputWidth)
}

func (m *ResolveDefectModal) SetFixVersions(versions []api.Version) {
	choices := make([]string, 0, len(versions))
	m.versionByName = map[string]string{}
	for _, version := range versions {
		choices = append(choices, version.Name)
		m.versionByName[version.Name] = version.ID
	}
	m.fixVersionPicker.SetChoices(choices)
	if current := m.fixVersionPicker.Value(); current != "" {
		m.fixedBuildPicker.SetChoices(buildFixedInBuildSuggestions(m.issue.Key, current))
	}
	if m.pendingLoads > 0 {
		m.pendingLoads--
	}
	m.loading = m.pendingLoads > 0
}

func (m *ResolveDefectModal) SetResolutions(resolutions []api.Resolution) {
	choices := make([]string, 0, len(resolutions))
	for _, resolution := range resolutions {
		if strings.TrimSpace(resolution.Name) == "" {
			continue
		}
		choices = append(choices, resolution.Name)
	}
	if len(choices) > 0 {
		m.resolutionPicker.SetChoices(choices)
		if current := m.resolutionPicker.Value(); current == "" {
			m.resolutionPicker.SetValue(choices[0])
		} else {
			m.resolutionPicker.SetValue(current)
		}
	}
	if m.pendingLoads > 0 {
		m.pendingLoads--
	}
	m.loading = m.pendingLoads > 0
}

func (m *ResolveDefectModal) SetSubmitting(submitting bool) {
	m.submitting = submitting
}

func (m *ResolveDefectModal) pickerForFocus() *InlinePicker {
	switch m.activeField() {
	case "resolution":
		return m.resolutionPicker
	case "fix_versions":
		return m.fixVersionPicker
	case "fixed_in_build":
		return m.fixedBuildPicker
	default:
		return nil
	}
}

func (m *ResolveDefectModal) focusCurrent() tea.Cmd {
	m.resolutionPicker.Blur()
	m.fixVersionPicker.Blur()
	m.fixedBuildPicker.Blur()
	m.commentInput.Blur()
	if m.activeField() == "comment" {
		return m.commentInput.Focus()
	}
	if picker := m.pickerForFocus(); picker != nil {
		return picker.Focus()
	}
	return nil
}

func (m *ResolveDefectModal) moveFocus(delta int) tea.Cmd {
	m.focusIndex += delta
	if m.focusIndex < 0 {
		m.focusIndex = len(m.fieldOrder) - 1
	}
	if m.focusIndex >= len(m.fieldOrder) {
		m.focusIndex = 0
	}
	return m.focusCurrent()
}

func (m *ResolveDefectModal) resolveFixVersion() (versionID, createName string) {
	if versionName, ok := m.fixVersionPicker.ResolvedChoice(); ok {
		return m.versionByName[versionName], ""
	}
	typed := m.fixVersionPicker.Value()
	if typed == "" {
		return "", ""
	}
	for name, id := range m.versionByName {
		if strings.EqualFold(name, typed) {
			return id, ""
		}
	}
	return "", typed
}

func (m *ResolveDefectModal) buildSubmitCmd(versionID, versionName string) tea.Cmd {
	resolution := m.resolutionPicker.Value()
	if resolved, ok := m.resolutionPicker.ResolvedChoice(); ok {
		resolution = resolved
	}
	issueKey := m.issue.Key
	transitionID := m.transitionID
	transitionLabel := m.transitionLabel
	fixedInBuild := m.fixedBuildPicker.Value()
	comment := strings.TrimSpace(m.commentInput.Value())
	return func() tea.Msg {
		return ResolveDefectFromModalCmd{
			IssueKey:        issueKey,
			TransitionID:    transitionID,
			TransitionLabel: transitionLabel,
			Resolution:      resolution,
			VersionID:       versionID,
			VersionName:     versionName,
			FixedInBuild:    fixedInBuild,
			Comment:         comment,
		}
	}
}

func (m *ResolveDefectModal) submitCmd() tea.Cmd {
	if strings.TrimSpace(m.transitionID) == "" {
		return nil
	}
	versionID, versionName := m.resolveFixVersion()
	if m.form.RequiredField("resolution") && strings.TrimSpace(m.resolutionPicker.Value()) == "" {
		m.validationError = "Resolution is required"
		return nil
	}
	if m.form.RequiredField("fix_versions") && versionID == "" && versionName == "" {
		m.validationError = "Fix version is required"
		return nil
	}
	if m.form.RequiredField("fixed_in_build") && strings.TrimSpace(m.fixedBuildPicker.Value()) == "" {
		m.validationError = "Fixed-in-build value is required"
		return nil
	}
	if m.form.RequiredField("comment") && strings.TrimSpace(m.commentInput.Value()) == "" {
		m.validationError = "Comment is required"
		return nil
	}
	m.validationError = ""
	if versionName != "" {
		m.showCreateVersionConfirm = true
		m.pendingVersionName = versionName
		return nil
	}
	m.submitting = true
	return m.buildSubmitCmd(versionID, "")
}

func (m *ResolveDefectModal) handleCreateVersionConfirmation(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "y", "Y":
		versionName := m.pendingVersionName
		m.showCreateVersionConfirm = false
		m.pendingVersionName = ""
		m.submitting = true
		return m.buildSubmitCmd("", versionName)
	case "n", "N", "esc":
		m.showCreateVersionConfirm = false
		m.pendingVersionName = ""
		return nil
	}
	return nil
}

func (m *ResolveDefectModal) Update(msg tea.Msg) tea.Cmd {
	if !m.visible {
		return nil
	}
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		if m.activeField() == "comment" {
			var cmd tea.Cmd
			m.commentInput, cmd = m.commentInput.Update(msg)
			return cmd
		}
		if picker := m.pickerForFocus(); picker != nil {
			return picker.Update(msg)
		}
		return nil
	}
	if m.submitting {
		return nil
	}
	if m.showCreateVersionConfirm {
		return m.handleCreateVersionConfirmation(keyMsg)
	}
	switch keyMsg.String() {
	case "esc":
		m.Hide()
		return nil
	case "q":
		if m.activeField() == "comment" {
			var cmd tea.Cmd
			m.commentInput, cmd = m.commentInput.Update(msg)
			return cmd
		}
		m.Hide()
		return nil
	case "tab":
		if m.activeField() == "comment" {
			return m.moveFocus(1)
		}
		if picker := m.pickerForFocus(); picker != nil {
			picker.AcceptSuggestion()
		}
		if m.activeField() == "fix_versions" {
			m.fixedBuildPicker.SetChoices(buildFixedInBuildSuggestions(m.issue.Key, m.fixVersionPicker.Value()))
		}
		return m.moveFocus(1)
	case "shift+tab":
		return m.moveFocus(-1)
	case "enter":
		if m.activeField() == "comment" {
			var cmd tea.Cmd
			m.commentInput, cmd = m.commentInput.Update(msg)
			return cmd
		}
		if picker := m.pickerForFocus(); picker != nil {
			picker.AcceptSuggestion()
		}
		if m.activeField() == "fix_versions" {
			m.fixedBuildPicker.SetChoices(buildFixedInBuildSuggestions(m.issue.Key, m.fixVersionPicker.Value()))
		}
		return m.moveFocus(1)
	case "ctrl+s":
		return m.submitCmd()
	default:
		if m.activeField() == "comment" {
			var cmd tea.Cmd
			m.commentInput, cmd = m.commentInput.Update(msg)
			return cmd
		}
		if picker := m.pickerForFocus(); picker != nil {
			cmd := picker.Update(msg)
			if m.activeField() == "fix_versions" {
				m.fixedBuildPicker.SetChoices(buildFixedInBuildSuggestions(m.issue.Key, m.fixVersionPicker.Value()))
			}
			return cmd
		}
		return nil
	}
}

func (m *ResolveDefectModal) View() string {
	if !m.visible {
		return ""
	}
	modalWidth := 64
	if m.width > 0 && m.width < modalWidth+6 {
		modalWidth = m.width - 6
	}
	if modalWidth < 56 {
		modalWidth = 56
	}
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(modalWidth).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)
	var b strings.Builder
	title := m.form.Name
	if title == "" {
		title = "Complete Transition"
	}
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render(fmt.Sprintf("%s %s", title, m.issue.Key)))
	b.WriteString("\n\n")
	if m.loading {
		b.WriteString(styles.Subtle.Render("Loading fix versions and resolutions..."))
		return modalStyle.Render(b.String())
	}
	b.WriteString(renderResolveField("Transition", styles.Subtle.Render(m.transitionLabel), false))
	b.WriteString("\n")
	for _, field := range m.fieldOrder {
		var label, body string
		switch field {
		case "resolution":
			label, body = "Resolution", m.resolutionPicker.View()
		case "fix_versions":
			label, body = "Fix version", m.fixVersionPicker.View()
		case "fixed_in_build":
			label, body = "Fixed in build", m.fixedBuildPicker.View()
		case "comment":
			label, body = "Comment", m.commentInput.View()
		}
		if label == "" {
			continue
		}
		b.WriteString(renderResolveField(label, body, m.activeField() == field))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	if m.validationError != "" {
		b.WriteString(styles.Error.Render(m.validationError) + "\n")
	}
	if m.submitting {
		b.WriteString(styles.Subtle.Render("Applying transition..."))
	} else {
		b.WriteString(styles.Subtle.Render("Tab/Shift+Tab: Next field • Enter: Next • Ctrl+S: Submit • Esc: Cancel"))
	}
	body := modalStyle.Render(b.String())
	if m.showCreateVersionConfirm {
		return lipgloss.JoinVertical(lipgloss.Center,
			body,
			"",
			RenderConfirmationDialog(fmt.Sprintf("Create fix version '%s'?", m.pendingVersionName), 58),
		)
	}
	return body
}

func renderResolveField(label, body string, active bool) string {
	labelStyle := lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	if active {
		labelStyle = lipgloss.NewStyle().Foreground(styles.ColorBlue).Bold(true)
	}
	return labelStyle.Render(label) + "\n" + body
}

var issueNumberPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*-(\d+)$`)

func buildFixedInBuildSuggestions(issueKey, fixVersion string) []string {
	seen := map[string]struct{}{}
	add := func(out []string, value string) []string {
		value = strings.TrimSpace(value)
		if value == "" {
			return out
		}
		if _, ok := seen[value]; ok {
			return out
		}
		seen[value] = struct{}{}
		return append(out, value)
	}
	var out []string
	projectKey := issueKey
	issueNumber := ""
	if parts := strings.SplitN(issueKey, "-", 2); len(parts) == 2 {
		projectKey = parts[0]
	}
	if match := issueNumberPattern.FindStringSubmatch(strings.TrimSpace(issueKey)); len(match) == 2 {
		issueNumber = match[1]
	}
	out = add(out, issueKey)
	out = add(out, fmt.Sprintf("PR-%s/", issueKey))
	out = add(out, fmt.Sprintf("hotfix-%s", issueKey))
	if issueNumber != "" {
		out = add(out, fmt.Sprintf("%s-%s", projectKey, issueNumber))
		out = add(out, fmt.Sprintf("main-v%s", issueNumber))
		out = add(out, fmt.Sprintf("hotfix-v%s", issueNumber))
	}
	cleanVersion := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(fixVersion), "v"), "V")
	out = add(out, fixVersion)
	if cleanVersion != "" {
		out = add(out, fmt.Sprintf("main-v%s", cleanVersion))
		out = add(out, fmt.Sprintf("hotfix-v%s", cleanVersion))
	}
	return out
}
