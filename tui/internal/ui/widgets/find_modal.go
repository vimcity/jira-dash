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
}

// IsVisible returns whether the modal is open.
func (m *FindModal) IsVisible() bool {
	return m.visible
}

// Query returns the currently applied search query.
func (m *FindModal) Query() string {
	return m.query
}

// SetQuery applies a query without closing the modal.
func (m *FindModal) SetQuery(q string) {
	m.query = q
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

		default:
			// Forward all other keys to the underlying widget (Cmd+Backspace, Ctrl+C/V, etc.)
			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			// Live filter: refresh table as you type (modal stays open)
			q := strings.TrimSpace(m.textInput.Value())
			if q != "" {
				m.query = q
				return m, func() tea.Msg { return LiveFilterCmd{Query: q} }
			}
			return m, cmd
		}

	default:
		// Non-key messages (clipboard paste etc.)
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		return m, cmd
	}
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
		Background(styles.ColorBase)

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

// IssueMatchesFind reports whether an issue matches the given find query.
// If the query is a Jira issue key, it only matches by key.
// Otherwise it does simple case-insensitive substring matching across all row fields.
func IssueMatchesFind(issue api.Issue, query string) bool {
	if query == "" {
		return true
	}

	// Jira issue key: match only by key
	if IsIssueKey(query) {
		return strings.EqualFold(issue.Key, query)
	}

	// Full-row text match: check all visible fields
	lower := strings.ToLower(query)
	return strings.Contains(strings.ToLower(issue.Key), lower) ||
		strings.Contains(strings.ToLower(issue.Summary), lower) ||
		strings.Contains(strings.ToLower(issue.Status.Name), lower) ||
		strings.Contains(strings.ToLower(issue.IssueType.Name), lower) ||
		func() bool {
			if issue.Assignee != nil {
				return strings.Contains(strings.ToLower(issue.Assignee.DisplayName), lower)
			}
			return false
		}() ||
		func() bool {
			return strings.Contains(strings.ToLower(issue.Reporter.DisplayName), lower)
		}() ||
		func() bool {
			for _, label := range issue.Labels {
				if strings.Contains(strings.ToLower(label), lower) {
					return true
				}
			}
			return false
		}()
}
