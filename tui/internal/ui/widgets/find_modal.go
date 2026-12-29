package widgets

import (
	"regexp"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// issueKeyPattern matches Jira issue keys like PROJ-123, ABC-DEF-456
var issueKeyPattern = regexp.MustCompile(`^[A-Z]+(?:-[A-Z]+)*-\d+$`)

// FindModalCmd types for the parent screen.
type FetchIssueCmd struct {
	IssueKey string
}

type ApplyLocalFilterCmd struct {
	Query string
}

type LiveFilterCmd struct {
	Query string
}

// FindModal is a simple text-input modal for finding issues by keyword or jumping to one.
type FindModal struct {
	visible bool
	width   int

	textInput *TextInput
	query     string // applied query (empty = no filter)
}

// NewFindModal creates a new find modal.
func NewFindModal() *FindModal {
	ti := NewTextInput(SingleLine, "Search issues or type PROJ-123…")
	ti.SetWidth(50)

	return &FindModal{
		textInput: ti,
	}
}

// Show opens the modal.
func (m *FindModal) Show() tea.Cmd {
	m.visible = true
	m.textInput.Reset()
	return m.textInput.Focus()
}

// ShowForKey opens the modal pre-filled with an issue key.
func (m *FindModal) ShowForKey(key string) {
	m.visible = true
	m.textInput.SetValue(strings.ToUpper(key))
}

// Hide closes the modal.
func (m *FindModal) Hide() {
	m.visible = false
	m.textInput.Blur()
}

// IsVisible returns whether the modal is open.
func (m *FindModal) IsVisible() bool {
	return m.visible
}

// Query returns the currently applied search query.
func (m *FindModal) Query() string {
	if m == nil {
		return ""
	}
	return m.query
}

// SetQuery applies a query without closing the modal.
func (m *FindModal) SetQuery(q string) {
	m.query = q
}

// HandlesKey reports whether the modal should consume the key instead of the dashboard.
func (m *FindModal) HandlesKey(tea.Msg) bool {
	return true
}

// Update processes keyboard input for the modal.
func (m *FindModal) Update(msg tea.Msg) (*FindModal, tea.Cmd) {
	if !m.visible {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.query = "" // cancel clears the filter
			m.Hide()
			return m, nil

		case "enter":
			q := strings.TrimSpace(m.textInput.Value())
			if q == "" {
				m.query = ""
				m.Hide()
			} else if IsIssueKey(q) {
				// Jira issue key: fetch from server
				m.query = ""
				m.Hide()
				return m, func() tea.Msg { return FetchIssueCmd{IssueKey: q} }
			}
			// Local filter: apply and close
			m.query = q
			m.Hide()
			return m, func() tea.Msg { return ApplyLocalFilterCmd{Query: q} }

		}
	}
	var cmd tea.Cmd
	before := m.textInput.Value()
	m.textInput, cmd = m.textInput.Update(msg)
	if m.textInput.Value() != before {
		q := strings.TrimSpace(m.textInput.Value())
		m.query = q
		return m, tea.Batch(cmd, func() tea.Msg { return LiveFilterCmd{Query: q} })
	}
	return m, cmd
}

// View renders the modal.
func (m *FindModal) View() string {
	if !m.visible {
		return ""
	}

	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(m.width).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	content := lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render("Find") + "\n\n"
	content += m.textInput.View() + "\n"
	content += "\n"
	content += styles.Subtle.Render("Enter: Apply • Esc: Clear & close")

	return modalStyle.Render(content)
}

// IsIssueKey reports whether the query looks like a Jira issue key (e.g. PROJ-123).
func IsIssueKey(q string) bool {
	return issueKeyPattern.MatchString(strings.ToUpper(q))
}

// IssueMatchesFind performs case-insensitive substring matching across row fields.
// Complete Jira keys match exactly.
func IssueMatchesFind(issue api.Issue, query string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return true
	}
	if IsIssueKey(query) {
		return strings.EqualFold(issue.Key, query)
	}
	fields := []string{issue.Key, issue.Summary, issue.Status.Name, issue.IssueType.Name, issue.Reporter.DisplayName}
	if issue.Assignee != nil {
		fields = append(fields, issue.Assignee.DisplayName)
	}
	fields = append(fields, issue.Labels...)
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), query) {
			return true
		}
	}
	return false
}
