package widgets

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// LabelsModal is a reusable widget for editing issue labels
type LabelsModal struct {
	// Display state
	visible  bool
	width    int
	issueKey string

	// Data
	allLabels      []string        // All available labels from project
	filteredLabels []string        // Filtered labels based on input
	selectedLabels map[string]bool // Currently selected labels
	selectedOrder  []string        // Order of selected labels
	loading        bool

	// Input widget
	textInput  *TextInput
	cursor     int
	maxVisible int // Max items to show at once

	// API client for making requests
	apiClient *api.Client
}

// LoadLabelsForModalCmd types that the parent screen should handle
type LoadLabelsForModalCmd struct {
	IssueKey string
}

type UpdateLabelsFromModalCmd struct {
	IssueKey string
	Labels   []string
}

// NewLabelsModal creates a new labels modal with default API client
func NewLabelsModal() *LabelsModal {
	return NewLabelsModalWithClient(api.DefaultClient())
}

// NewLabelsModalWithClient creates a new labels modal with a specific API client (for connection pooling)
func NewLabelsModalWithClient(apiClient *api.Client) *LabelsModal {
	textInput := NewTextInput(SingleLine, "Type to search labels...")
	textInput.SetWidth(50)

	return &LabelsModal{
		apiClient:      apiClient,
		selectedLabels: make(map[string]bool),
		selectedOrder:  []string{},
		textInput:      textInput,
		maxVisible:     8,
	}
}

// Show opens the modal for a specific issue
func (m *LabelsModal) Show(issueKey string, currentLabels []string) tea.Cmd {
	m.visible = true
	m.issueKey = issueKey
	m.textInput.Reset()
	m.cursor = 0
	m.loading = true
	m.allLabels = nil
	m.filteredLabels = nil
	m.selectedLabels = make(map[string]bool)
	m.selectedOrder = []string{}

	// Pre-populate current labels
	for _, label := range currentLabels {
		m.selectedLabels[label] = true
		m.selectedOrder = append(m.selectedOrder, label)
	}

	return tea.Batch(
		m.textInput.Focus(),
		func() tea.Msg {
			return LoadLabelsForModalCmd{IssueKey: issueKey}
		},
	)
}

// Hide closes the modal
func (m *LabelsModal) Hide() {
	m.visible = false
	m.loading = false
	m.allLabels = nil
	m.filteredLabels = nil
	m.textInput.Reset()
	m.cursor = 0
	m.selectedLabels = make(map[string]bool)
	m.selectedOrder = []string{}
}

// IsVisible returns whether the modal is visible
func (m *LabelsModal) IsVisible() bool {
	return m.visible
}

// SetWidth sets the modal width
func (m *LabelsModal) SetWidth(width int) {
	m.width = width
}

// SetSuggestions updates the suggestions data
func (m *LabelsModal) SetSuggestions(suggestions []string) {
	m.allLabels = suggestions
	m.loading = false
	m.cursor = 0
	m.filterLabels()
}

// filterLabels filters labels based on input using fuzzy matching
func (m *LabelsModal) filterLabels() {
	inputValue := m.textInput.Value()
	if inputValue == "" {
		m.filteredLabels = m.allLabels
		return
	}

	// Fuzzy search: match input against label name
	input := strings.ToLower(inputValue)
	m.filteredLabels = []string{}

	for _, label := range m.allLabels {
		labelLower := strings.ToLower(label)

		// Check if input matches label (fuzzy)
		if strings.Contains(labelLower, input) {
			m.filteredLabels = append(m.filteredLabels, label)
		}
	}
}

// Update handles input and returns commands
func (m *LabelsModal) Update(msg tea.Msg) tea.Cmd {
	if !m.visible {
		return nil
	}

	// Handle keyboard events
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		// Forward non-key messages to textInput
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		m.filterLabels()
		return cmd
	}

	switch keyMsg.String() {
	case "esc":
		// Close without saving
		m.Hide()
		return nil

	case "ctrl+s":
		// Save and close
		// Capture labels BEFORE hiding (Hide() clears selectedOrder)
		labelsToSend := make([]string, len(m.selectedOrder))
		copy(labelsToSend, m.selectedOrder)

		m.Hide()

		return func() tea.Msg {
			return UpdateLabelsFromModalCmd{
				IssueKey: m.issueKey,
				Labels:   labelsToSend,
			}
		}

	case "enter", "tab", " ":
		// Toggle selection
		if len(m.filteredLabels) > 0 && m.cursor < len(m.filteredLabels) {
			// Toggle from filtered list
			label := m.filteredLabels[m.cursor]
			if m.selectedLabels[label] {
				// Deselect
				delete(m.selectedLabels, label)
				// Remove from order
				newOrder := []string{}
				for _, l := range m.selectedOrder {
					if l != label {
						newOrder = append(newOrder, l)
					}
				}
				m.selectedOrder = newOrder
			} else {
				// Select
				m.selectedLabels[label] = true
				m.selectedOrder = append(m.selectedOrder, label)
			}
		} else if keyMsg.String() == "enter" && strings.TrimSpace(m.textInput.Value()) != "" {
			// Add custom label from input (only on Enter, not space/tab)
			label := strings.TrimSpace(m.textInput.Value())
			if !m.selectedLabels[label] {
				m.selectedLabels[label] = true
				m.selectedOrder = append(m.selectedOrder, label)
			}
			m.textInput.Reset()
			m.cursor = 0
			m.filterLabels()
			return m.textInput.Focus()
		}
		return nil

	case "up", "shift+tab":
		if m.cursor > 0 {
			m.cursor--
		}
		return nil

	case "down":
		if m.cursor < len(m.filteredLabels)-1 {
			m.cursor++
		}
		return nil

	case "backspace":
		// Only remove selected label if input is empty
		if m.textInput.Value() == "" && len(m.selectedOrder) > 0 {
			// Remove last selected label
			lastLabel := m.selectedOrder[len(m.selectedOrder)-1]
			delete(m.selectedLabels, lastLabel)
			m.selectedOrder = m.selectedOrder[:len(m.selectedOrder)-1]
			return nil
		}
		// Otherwise, let textInput handle the backspace
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		m.filterLabels()
		return cmd

	case "ctrl+d", "ctrl+x":
		// Remove last selected label (explicit removal)
		if len(m.selectedOrder) > 0 {
			lastLabel := m.selectedOrder[len(m.selectedOrder)-1]
			delete(m.selectedLabels, lastLabel)
			m.selectedOrder = m.selectedOrder[:len(m.selectedOrder)-1]
		}
		return nil

	default:
		// Forward all other keys to textInput (handles typing, cmd+v, alt+arrow, etc.)
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		m.filterLabels()
		return cmd
	}
}

// View renders the modal
func (m *LabelsModal) View() string {
	if !m.visible {
		return ""
	}

	var content string

	// Modal styling - compact
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(60).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Title
	content += lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render(
		"Edit Labels",
	) + "\n"

	// Show selected labels
	if len(m.selectedOrder) > 0 {
		selectedStyle := lipgloss.NewStyle().Foreground(styles.ColorGreen)
		content += styles.Subtle.Render("Selected: ") + selectedStyle.Render(
			strings.Join(m.selectedOrder, ", "),
		) + "\n"
	} else {
		content += styles.Subtle.Render("No labels selected") + "\n"
	}

	// Input box
	content += m.textInput.View() + "\n\n"

	// Show loading state
	if m.loading {
		content += styles.Subtle.Render("Loading labels...") + "\n"
		return modalStyle.Render(content)
	}

	// Show filtered labels
	inputValue := m.textInput.Value()
	if len(m.filteredLabels) == 0 {
		if inputValue == "" {
			content += styles.Subtle.Render("No labels available") + "\n"
		} else {
			content += styles.Subtle.Render(fmt.Sprintf("No labels matching '%s'", inputValue)) + "\n"
			content += styles.Subtle.Render("Press Enter to add as custom label") + "\n"
		}
	} else {
		// Show count if filtered
		if len(m.filteredLabels) < len(m.allLabels) {
			content += styles.Subtle.Render(fmt.Sprintf("Showing %d of %d labels", len(m.filteredLabels), len(m.allLabels))) + "\n"
		}

		// Calculate visible range (show max 8 at a time)
		startIdx := 0
		endIdx := len(m.filteredLabels)
		if endIdx > m.maxVisible {
			// Center cursor in visible area
			startIdx = m.cursor - m.maxVisible/2
			if startIdx < 0 {
				startIdx = 0
			}
			endIdx = startIdx + m.maxVisible
			if endIdx > len(m.filteredLabels) {
				endIdx = len(m.filteredLabels)
				startIdx = endIdx - m.maxVisible
				if startIdx < 0 {
					startIdx = 0
				}
			}
		}

		// Render visible items
		for idx := startIdx; idx < endIdx; idx++ {
			label := m.filteredLabels[idx]
			itemStyle := lipgloss.NewStyle()

			// Highlight cursor
			prefix := "  "
			if idx == m.cursor {
				prefix = "▸ "
				itemStyle = itemStyle.Foreground(styles.ColorBlue).Bold(true)
			}

			// Show checkmark if already selected
			suffix := ""
			if m.selectedLabels[label] {
				suffix = " ✓"
				itemStyle = itemStyle.Foreground(styles.ColorGreen)
			}

			content += itemStyle.Render(fmt.Sprintf("%s%s%s", prefix, label, suffix)) + "\n"
		}
	}

	content += "\n" + styles.Subtle.Render("↑↓: Navigate • Space/Enter: Toggle • Backspace: Delete • Ctrl+S: Save • Esc: Cancel")

	return modalStyle.Render(content)
}
