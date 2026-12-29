package widgets

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// Component represents a Jira project component
type Component struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ComponentsModal is a reusable widget for editing issue components
type ComponentsModal struct {
	// Display state
	visible  bool
	width    int
	issueKey string

	// Data
	allComponents      []Component
	filteredComponents []Component
	selectedComponents map[string]bool // Track selected component IDs
	selectedOrder      []Component     // Maintain order of selections
	loading            bool

	// Input widget
	textInput  *TextInput
	cursor     int
	maxVisible int // Max items to show at once

	// API client for making requests
	apiClient *api.Client
}

// ComponentsModalCmd types that the parent screen should handle
type LoadComponentsForModalCmd struct {
	IssueKey string
}

type UpdateComponentsFromModalCmd struct {
	IssueKey     string
	ComponentIDs []string // Multiple component IDs
}

// NewComponentsModal creates a new components modal with default API client
func NewComponentsModal() *ComponentsModal {
	return NewComponentsModalWithClient(api.DefaultClient())
}

// NewComponentsModalWithClient creates a new components modal with a specific API client
func NewComponentsModalWithClient(apiClient *api.Client) *ComponentsModal {
	textInput := NewTextInput(SingleLine, "Type to search components...")
	textInput.SetWidth(45)

	return &ComponentsModal{
		apiClient:          apiClient,
		textInput:          textInput,
		maxVisible:         8,
		selectedComponents: make(map[string]bool),
		selectedOrder:      []Component{},
	}
}

// Show opens the modal for a specific issue
func (m *ComponentsModal) Show(issueKey string, currentComponents []string) tea.Cmd {
	m.visible = true
	m.issueKey = issueKey
	m.textInput.Reset()
	m.cursor = 0
	m.loading = true
	m.allComponents = nil
	m.filteredComponents = nil
	m.selectedComponents = make(map[string]bool)
	m.selectedOrder = []Component{}

	// Pre-populate current components (by name, we'll match by ID later)
	// Store names temporarily, will be matched to IDs once components are loaded
	for _, compName := range currentComponents {
		m.selectedComponents[compName] = true
	}

	return tea.Batch(
		m.textInput.Focus(),
		func() tea.Msg {
			return LoadComponentsForModalCmd{IssueKey: issueKey}
		},
	)
}

// Hide closes the modal
func (m *ComponentsModal) Hide() {
	m.visible = false
	m.loading = false
	m.allComponents = nil
	m.filteredComponents = nil
	m.textInput.Reset()
	m.cursor = 0
	m.selectedComponents = make(map[string]bool)
	m.selectedOrder = []Component{}
}

// IsVisible returns whether the modal is visible
func (m *ComponentsModal) IsVisible() bool {
	return m.visible
}

// SetWidth sets the modal width
func (m *ComponentsModal) SetWidth(width int) {
	m.width = width
}

// SetComponents updates the components data
func (m *ComponentsModal) SetComponents(components []Component) {
	m.allComponents = components
	m.loading = false
	m.cursor = 0

	// Match pre-selected component names to IDs
	newSelectedComponents := make(map[string]bool)
	newSelectedOrder := []Component{}

	for _, comp := range components {
		if m.selectedComponents[comp.Name] {
			newSelectedComponents[comp.ID] = true
			newSelectedOrder = append(newSelectedOrder, comp)
		}
	}

	m.selectedComponents = newSelectedComponents
	m.selectedOrder = newSelectedOrder
	m.filterComponents()
}

// filterComponents filters components based on input using fuzzy matching
func (m *ComponentsModal) filterComponents() {
	inputValue := m.textInput.Value()
	if inputValue == "" {
		m.filteredComponents = m.allComponents
		return
	}

	// Fuzzy search: match input against component name
	input := strings.ToLower(inputValue)
	m.filteredComponents = []Component{}

	for _, component := range m.allComponents {
		componentName := strings.ToLower(component.Name)

		// Check if input matches component name (fuzzy)
		if strings.Contains(componentName, input) {
			m.filteredComponents = append(m.filteredComponents, component)
		}
	}
}

// Update handles input and returns commands
func (m *ComponentsModal) Update(msg tea.Msg) tea.Cmd {
	if !m.visible {
		return nil
	}

	// Handle keyboard events
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		// Forward non-key messages to textInput
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		m.filterComponents()
		return cmd
	}

	switch keyMsg.String() {
	case "esc":
		m.Hide()
		return nil

	case "ctrl+s":
		// Save and close
		componentIDs := make([]string, len(m.selectedOrder))
		for i, comp := range m.selectedOrder {
			componentIDs[i] = comp.ID
		}
		m.Hide()
		return func() tea.Msg {
			return UpdateComponentsFromModalCmd{
				IssueKey:     m.issueKey,
				ComponentIDs: componentIDs,
			}
		}

	case "enter", "tab", " ":
		// Toggle selection
		if len(m.filteredComponents) > 0 && m.cursor < len(m.filteredComponents) {
			selected := m.filteredComponents[m.cursor]
			if m.selectedComponents[selected.ID] {
				// Deselect
				delete(m.selectedComponents, selected.ID)
				// Remove from order
				newOrder := []Component{}
				for _, comp := range m.selectedOrder {
					if comp.ID != selected.ID {
						newOrder = append(newOrder, comp)
					}
				}
				m.selectedOrder = newOrder
			} else {
				// Select
				m.selectedComponents[selected.ID] = true
				m.selectedOrder = append(m.selectedOrder, selected)
			}
		}
		return nil

	case "up", "shift+tab":
		if m.cursor > 0 {
			m.cursor--
		}
		return nil

	case "down":
		if m.cursor < len(m.filteredComponents)-1 {
			m.cursor++
		}
		return nil

	case "backspace":
		// Only remove selected component if input is empty
		if m.textInput.Value() == "" && len(m.selectedOrder) > 0 {
			// Remove last selected component
			lastComp := m.selectedOrder[len(m.selectedOrder)-1]
			delete(m.selectedComponents, lastComp.ID)
			m.selectedOrder = m.selectedOrder[:len(m.selectedOrder)-1]
			return nil
		}
		// Otherwise, let textInput handle the backspace
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		m.filterComponents()
		return cmd

	default:
		// Forward all other keys to textInput
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		m.filterComponents()
		return cmd
	}
}

// View renders the modal
func (m *ComponentsModal) View() string {
	if !m.visible {
		return ""
	}

	var content string

	// Modal styling
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(60).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Title
	content += lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render(
		"Edit Components",
	) + "\n"

	// Show selected components
	if len(m.selectedOrder) > 0 {
		selectedStyle := lipgloss.NewStyle().Foreground(styles.ColorGreen)
		componentNames := []string{}
		for _, comp := range m.selectedOrder {
			componentNames = append(componentNames, comp.Name)
		}
		content += styles.Subtle.Render("Selected: ") + selectedStyle.Render(
			strings.Join(componentNames, ", "),
		) + "\n"
	} else {
		content += styles.Subtle.Render("No components selected") + "\n"
	}

	// Input box
	content += m.textInput.View() + "\n\n"

	// Show loading state
	if m.loading {
		content += styles.Subtle.Render("Loading components...") + "\n"
		return modalStyle.Render(content)
	}

	// Show filtered components
	inputValue := m.textInput.Value()
	if len(m.filteredComponents) == 0 {
		if inputValue == "" {
			content += styles.Subtle.Render("No components available") + "\n"
		} else {
			content += styles.Subtle.Render(fmt.Sprintf("No components matching '%s'", inputValue)) + "\n"
		}
	} else {
		// Show count if filtered
		if len(m.filteredComponents) < len(m.allComponents) {
			content += styles.Subtle.Render(fmt.Sprintf("Showing %d of %d components", len(m.filteredComponents), len(m.allComponents))) + "\n"
		}

		// Calculate visible range (show max 8 at a time)
		startIdx := 0
		endIdx := len(m.filteredComponents)
		if endIdx > m.maxVisible {
			// Center cursor in visible area
			startIdx = m.cursor - m.maxVisible/2
			if startIdx < 0 {
				startIdx = 0
			}
			endIdx = startIdx + m.maxVisible
			if endIdx > len(m.filteredComponents) {
				endIdx = len(m.filteredComponents)
				startIdx = endIdx - m.maxVisible
				if startIdx < 0 {
					startIdx = 0
				}
			}
		}

		// Render visible items
		for idx := startIdx; idx < endIdx; idx++ {
			component := m.filteredComponents[idx]
			itemStyle := lipgloss.NewStyle()

			// Highlight cursor
			prefix := "  "
			if idx == m.cursor {
				prefix = "▸ "
				itemStyle = itemStyle.Foreground(styles.ColorBlue).Bold(true)
			}

			// Show checkmark if selected
			suffix := ""
			if m.selectedComponents[component.ID] {
				suffix = " ✓"
				itemStyle = itemStyle.Foreground(styles.ColorGreen)
			}

			content += itemStyle.Render(fmt.Sprintf("%s%s%s", prefix, component.Name, suffix)) + "\n"
		}
	}

	content += "\n" + styles.Subtle.Render("↑↓: Navigate • Space/Enter: Toggle • Backspace: Delete • Ctrl+S: Save • Esc: Cancel")

	return modalStyle.Render(content)
}
