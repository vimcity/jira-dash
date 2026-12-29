package widgets

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// SprintSelectorModal is a reusable widget for selecting a sprint
type SprintSelectorModal struct {
	// Display state
	visible         bool
	width           int
	currentSprintID string

	// Data
	sprints []api.Sprint
	loading bool
	cursor  int
	err     string

	// API client for making requests
	apiClient *api.Client

	// Callback when sprint is selected
	onSelect    func(api.Sprint) tea.Cmd
	multiSelect bool
	selected    map[string]bool
}

// SelectSprintCmd signals that a sprint was selected
type SelectSprintCmd struct {
	Sprint api.Sprint
}

// SelectSprintsCmd signals that multiple sprints were selected.
type SelectSprintsCmd struct {
	Sprints []api.Sprint
}

// NewSprintSelectorModal creates a new sprint selector modal with default API client
func NewSprintSelectorModal(onSelect func(api.Sprint) tea.Cmd) *SprintSelectorModal {
	return NewSprintSelectorModalWithClient(api.DefaultClient(), onSelect)
}

// NewSprintSelectorModalWithClient creates a new sprint selector modal with a specific API client (for connection pooling)
func NewSprintSelectorModalWithClient(apiClient *api.Client, onSelect func(api.Sprint) tea.Cmd) *SprintSelectorModal {
	return &SprintSelectorModal{
		apiClient: apiClient,
		onSelect:  onSelect,
	}
}

// ShowLoading opens the modal immediately in a loading state (no sprints yet).
// Call this on keypress so the modal appears instantly; call Show() when data arrives.
func (m *SprintSelectorModal) ShowLoading(currentSprintID string) {
	m.visible = true
	m.multiSelect = false
	m.selected = nil
	m.sprints = nil
	m.currentSprintID = currentSprintID
	m.cursor = 0
	m.err = ""
	m.loading = true
}

// Show opens the modal with available sprints
func (m *SprintSelectorModal) Show(sprints []api.Sprint, currentSprintID string) {
	m.visible = true
	m.multiSelect = false
	m.selected = nil
	m.sprints = sprints
	m.currentSprintID = currentSprintID
	m.cursor = 0
	m.err = ""
	m.loading = false

	// Move cursor to current sprint if available
	for i, sprint := range sprints {
		if sprint.ID == currentSprintID {
			m.cursor = i
			break
		}
	}
}

// ShowMulti opens the modal with independent sprint checkboxes.
func (m *SprintSelectorModal) ShowMulti(sprints []api.Sprint, selectedIDs []string) {
	m.visible = true
	m.multiSelect = true
	m.selected = make(map[string]bool, len(selectedIDs))
	for _, id := range selectedIDs {
		m.selected[id] = true
	}
	m.sprints = sprints
	m.currentSprintID = ""
	m.cursor = 0
	m.err = ""
	m.loading = false
}

// ShowError sets the modal into an error state (keeps it visible so user can see the message).
func (m *SprintSelectorModal) ShowError(errMsg string) {
	m.visible = true
	m.loading = false
	m.err = errMsg
	m.sprints = nil
}

// Hide closes the modal
func (m *SprintSelectorModal) Hide() {
	m.visible = false
	m.sprints = nil
	m.selected = nil
	m.multiSelect = false
	m.cursor = 0
	m.err = ""
}

// IsVisible returns whether the modal is visible
func (m *SprintSelectorModal) IsVisible() bool {
	return m.visible
}

// SetWidth sets the modal width
func (m *SprintSelectorModal) SetWidth(width int) {
	m.width = width
}

// Update handles input and returns commands
func (m *SprintSelectorModal) Update(msg tea.KeyMsg) tea.Cmd {
	if !m.visible {
		return nil
	}

	switch msg.String() {
	case "esc", "q":
		m.Hide()
		return func() tea.Msg { return nil }
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.sprints)-1 {
			m.cursor++
		}
	case "space":
		if m.multiSelect && m.cursor < len(m.sprints) {
			id := m.sprints[m.cursor].ID
			m.selected[id] = !m.selected[id]
		}
	case "enter":
		if m.multiSelect {
			selected := make([]api.Sprint, 0, len(m.selected))
			for _, sprint := range m.sprints {
				if m.selected[sprint.ID] {
					selected = append(selected, sprint)
				}
			}
			m.Hide()
			return func() tea.Msg { return SelectSprintsCmd{Sprints: selected} }
		}
		if m.cursor < len(m.sprints) && len(m.sprints) > 0 {
			sprint := m.sprints[m.cursor]
			m.Hide()
			if m.onSelect != nil {
				return m.onSelect(sprint)
			}
			selected := sprint
			return func() tea.Msg { return SelectSprintCmd{Sprint: selected} }
		}
	}
	return nil
}

// View renders the modal
func (m *SprintSelectorModal) View() string {
	if !m.visible {
		return ""
	}

	var content string

	// Modal styling - make it wider for sprint display
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(70).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Title
	title := "Select Sprint"
	if m.multiSelect {
		title = "Select Sprint Values"
	}
	content += lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render(title) + "\n\n"

	// Show error if any
	if m.err != "" {
		content += styles.Error.Render(m.err) + "\n"
		return modalStyle.Render(content)
	}

	// Show loading state
	if m.loading {
		content += styles.Subtle.Render("Loading sprints...") + "\n"
		return modalStyle.Render(content)
	}

	// Show sprints
	if len(m.sprints) == 0 {
		content += styles.Error.Render("No sprints available") + "\n"
	} else {
		for idx, sprint := range m.sprints {
			itemStyle := lipgloss.NewStyle().Padding(0, 1)
			if idx == m.cursor {
				itemStyle = itemStyle.Background(styles.ColorMantle).Bold(true)
			}

			// Mark selected or current sprint with an indicator
			indicator := "  "
			if m.multiSelect {
				if m.selected[sprint.ID] {
					indicator = "✓ "
				}
			} else if sprint.ID == m.currentSprintID {
				indicator = "✓ "
			}

			// Format sprint info (name, state, dates if available)
			sprintInfo := fmt.Sprintf("%s%s", indicator, sprint.Name)
			if sprint.State != "" {
				sprintInfo = fmt.Sprintf("%s [%s]", sprintInfo, sprint.State)
			}

			content += itemStyle.Render(sprintInfo) + "\n"
		}
	}

	hint := "↑↓/j/k: Select • Enter: Choose • Esc: Cancel"
	if m.multiSelect {
		hint = "↑↓/j/k: Move • Space: Toggle • Enter: Apply • Esc: Cancel"
	}
	content += "\n" + styles.Subtle.Render(hint)

	return modalStyle.Render(content)
}

// Overlay renders the modal as an overlay on top of other content
func (m *SprintSelectorModal) Overlay(baseContent string) string {
	if !m.visible {
		return baseContent
	}

	// Get modal view
	modal := m.View()

	// Simple centered overlay
	// In a real implementation, you'd want more sophisticated positioning
	return lipgloss.JoinVertical(
		lipgloss.Center,
		baseContent,
		modal,
	)
}
