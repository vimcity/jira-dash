package widgets

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// TransitionModal is a reusable widget for changing issue status
type TransitionModal struct {
	// Display state
	visible  bool
	width    int
	issueKey string

	// Data
	transitions []api.Transition
	loading     bool
	cursor      int

	// API client for making requests
	apiClient *api.Client
}

// TransitionModalCmd types that the parent screen should handle
type LoadTransitionsForModalCmd struct {
	IssueKey string
}

type TransitionIssueFromModalCmd struct {
	IssueKey       string
	Transition     api.Transition
	TransitionID   string
	TransitionName string
	ToStatusName   string
}

// NewTransitionModal creates a new transition modal with default API client
func NewTransitionModal() *TransitionModal {
	return NewTransitionModalWithClient(api.DefaultClient())
}

// NewTransitionModalWithClient creates a new transition modal with a specific API client (for connection pooling)
func NewTransitionModalWithClient(apiClient *api.Client) *TransitionModal {
	return &TransitionModal{
		apiClient: apiClient,
	}
}

// Show opens the modal for a specific issue
func (m *TransitionModal) Show(issueKey string) tea.Cmd {
	m.visible = true
	m.issueKey = issueKey
	m.cursor = 0
	m.loading = true
	m.transitions = nil

	return func() tea.Msg {
		return LoadTransitionsForModalCmd{IssueKey: issueKey}
	}
}

// Hide closes the modal
func (m *TransitionModal) Hide() {
	m.visible = false
	m.loading = false
	m.transitions = nil
	m.cursor = 0
}

// IsVisible returns whether the modal is visible
func (m *TransitionModal) IsVisible() bool {
	return m.visible
}

// SetWidth sets the modal width
func (m *TransitionModal) SetWidth(width int) {
	m.width = width
}

// SetTransitions updates the transitions data
func (m *TransitionModal) SetTransitions(transitions []api.Transition) {
	m.transitions = transitions
	m.loading = false
	m.cursor = 0
}

// Update handles input and returns commands
func (m *TransitionModal) Update(msg tea.KeyMsg) tea.Cmd {
	if !m.visible {
		return nil
	}

	switch msg.String() {
	case "esc", "q":
		m.Hide()
		// Return a no-op command to signal we handled the key
		return func() tea.Msg { return nil }
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.transitions)-1 {
			m.cursor++
		}
	case "enter":
		if m.cursor < len(m.transitions) && len(m.transitions) > 0 {
			transition := m.transitions[m.cursor]
			// Hide modal before returning command
			m.Hide()
			return func() tea.Msg {
				return TransitionIssueFromModalCmd{
					IssueKey:       m.issueKey,
					Transition:     transition,
					TransitionID:   transition.ID,
					TransitionName: transition.Name,
					ToStatusName:   transition.To.Name,
				}
			}
		}
	}
	return nil
}

// View renders the modal
func (m *TransitionModal) View() string {
	if !m.visible {
		return ""
	}

	var content string

	// Modal styling
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(50).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Title
	content += lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render(
		fmt.Sprintf("Change Status for %s", m.issueKey),
	) + "\n\n"

	// Show loading state
	if m.loading {
		content += styles.Subtle.Render("Loading transitions...") + "\n"
		return modalStyle.Render(content)
	}

	// Show transitions
	if len(m.transitions) == 0 {
		content += styles.Error.Render("No transitions available") + "\n"
	} else {
		for idx, transition := range m.transitions {
			itemStyle := lipgloss.NewStyle().Padding(0, 1)
			if idx == m.cursor {
				itemStyle = itemStyle.Background(styles.ColorMantle).Bold(true)
			}

			line := fmt.Sprintf("%s → %s", transition.Name, transition.To.Name)
			content += itemStyle.Render(line) + "\n"
		}
	}

	content += "\n" + styles.Subtle.Render("↑↓/j/k: Select • Enter: Confirm • Esc: Cancel")

	return modalStyle.Render(content)
}
