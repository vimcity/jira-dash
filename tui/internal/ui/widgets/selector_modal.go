package widgets

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// SelectorItem represents an item in the selector modal
type SelectorItem struct {
	ID          string // Unique identifier
	DisplayText string // Text to display
	Metadata    string // Optional metadata (e.g., status, description)
	IsSelected  bool   // Whether this item is currently selected
}

// SelectorConfig defines the configuration for the selector modal
type SelectorConfig struct {
	Title         string                // Modal title
	Icon          string                // Icon to display (e.g., "󰙨", "")
	ThemeAccent   func() lipgloss.Color // Live palette role; preferred to a resolved Color
	Color         lipgloss.Color        // Optional static custom accent
	Width         int                   // Modal width
	Placeholder   string                // Input placeholder text
	AllowClear    bool                  // Whether Ctrl+X can clear the selection
	ClearHelpText string                // Help text for clear action
}

// SelectorModal is a reusable widget for selecting items from a list
type SelectorModal struct {
	// Display state
	visible bool
	config  SelectorConfig
	context string // Context identifier (e.g., issue key)

	// Data
	allItems      []SelectorItem
	filteredItems []SelectorItem
	loading       bool

	// Input widget
	textInput  *TextInput
	cursor     int
	maxVisible int // Max items to show at once
}

// SelectorModalCmd types for communication with parent
type LoadSelectorItemsCmd struct {
	Context string // Context identifier (e.g., issue key)
	Type    string // Type of selector (e.g., "epic", "fixVersion")
}

type SelectItemCmd struct {
	Context string // Context identifier
	Type    string // Type of selector
	ItemID  string // Selected item ID (empty string means clear)
}

// NewSelectorModal creates a new selector modal
func NewSelectorModal(config SelectorConfig) *SelectorModal {
	if config.Width == 0 {
		config.Width = 60
	}
	if config.Placeholder == "" {
		config.Placeholder = "Type to search..."
	}
	if config.Color == "" {
		config.Color = styles.ColorBlue
		if config.ThemeAccent == nil {
			config.ThemeAccent = func() lipgloss.Color { return styles.ColorBlue }
		}
	}

	textInput := NewTextInput(SingleLine, config.Placeholder)
	textInput.SetWidth(config.Width - 6) // Account for padding

	return &SelectorModal{
		config:     config,
		textInput:  textInput,
		maxVisible: 8,
	}
}

// Show opens the modal
func (m *SelectorModal) Show(context string, items []SelectorItem) tea.Cmd {
	m.visible = true
	m.context = context
	m.allItems = items
	m.loading = false
	m.textInput.Reset()
	m.cursor = 0
	m.filterItems()

	return m.textInput.Focus()
}

// ShowLoading opens the modal in loading state
func (m *SelectorModal) ShowLoading(context string) tea.Cmd {
	m.visible = true
	m.context = context
	m.loading = true
	m.allItems = nil
	m.filteredItems = nil
	m.textInput.Reset()
	m.cursor = 0

	return m.textInput.Focus()
}

// SetItems updates the items after loading
func (m *SelectorModal) SetItems(items []SelectorItem) {
	m.allItems = items
	m.loading = false
	m.cursor = 0
	m.filterItems()
}

// Hide closes the modal
func (m *SelectorModal) Hide() {
	m.visible = false
	m.loading = false
	m.allItems = nil
	m.filteredItems = nil
	m.textInput.Reset()
	m.cursor = 0
	m.context = ""
}

// IsVisible returns whether the modal is visible
func (m *SelectorModal) IsVisible() bool {
	return m.visible
}

// SetWidth updates modal and filter input width (minimum 40).
func (m *SelectorModal) SetWidth(width int) {
	if width < 40 {
		width = 40
	}
	m.config.Width = width
	m.textInput.SetWidth(width / 2)
}

// GetContext returns the current context
func (m *SelectorModal) GetContext() string {
	return m.context
}

// filterItems filters items based on input using fuzzy matching
func (m *SelectorModal) filterItems() {
	inputValue := m.textInput.Value()
	if inputValue == "" {
		m.filteredItems = m.allItems
		return
	}

	// Fuzzy search: match input against display text
	input := strings.ToLower(inputValue)
	m.filteredItems = []SelectorItem{}

	for _, item := range m.allItems {
		displayText := strings.ToLower(item.DisplayText)

		// Check if input matches display text (fuzzy)
		if strings.Contains(displayText, input) {
			m.filteredItems = append(m.filteredItems, item)
		}
	}
}

// Update handles input and returns commands
func (m *SelectorModal) Update(msg tea.Msg) tea.Cmd {
	if !m.visible {
		return nil
	}

	// Handle keyboard events
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		// Forward non-key messages to textInput
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		m.filterItems()
		return cmd
	}

	switch keyMsg.String() {
	case "esc":
		m.Hide()
		return nil

	case "enter", "tab":
		// Select current item
		if len(m.filteredItems) > 0 && m.cursor < len(m.filteredItems) {
			selected := m.filteredItems[m.cursor]
			context := m.context
			m.Hide()
			return func() tea.Msg {
				return SelectItemCmd{
					Context: context,
					ItemID:  selected.ID,
				}
			}
		}
		return nil

	case "ctrl+x":
		// Clear selection (if allowed)
		if m.config.AllowClear {
			context := m.context
			m.Hide()
			return func() tea.Msg {
				return SelectItemCmd{
					Context: context,
					ItemID:  "", // Empty string to clear
				}
			}
		}
		return nil

	case "up", "shift+tab":
		if m.cursor > 0 {
			m.cursor--
		}
		return nil

	case "down":
		if m.cursor < len(m.filteredItems)-1 {
			m.cursor++
		}
		return nil

	default:
		// Forward all other keys to textInput (handles typing, cmd+v, alt+arrow, etc.)
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		m.filterItems()
		return cmd
	}
}

// View renders the modal
func (m *SelectorModal) View() string {
	if m.config.ThemeAccent != nil {
		m.config.Color = m.config.ThemeAccent()
	}
	if !m.visible {
		return ""
	}

	var content string

	// Modal styling
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.config.Color).
		Padding(1, 2).
		Width(m.config.Width).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Title with icon
	titleText := m.config.Title
	if m.config.Icon != "" {
		titleText = m.config.Icon + " " + titleText
	}
	content += lipgloss.NewStyle().Bold(true).Foreground(m.config.Color).Render(titleText) + "\n"

	// Input box
	content += m.textInput.View() + "\n\n"

	// Show loading state
	if m.loading {
		content += styles.Subtle.Render("Loading...") + "\n"
		return modalStyle.Render(content)
	}

	// Show filtered items
	inputValue := m.textInput.Value()
	if len(m.filteredItems) == 0 {
		if inputValue == "" {
			content += styles.Subtle.Render("No items available") + "\n"
		} else {
			content += styles.Subtle.Render(fmt.Sprintf("No items matching '%s'", inputValue)) + "\n"
		}
	} else {
		// Show count if filtered
		if len(m.filteredItems) < len(m.allItems) {
			content += styles.Subtle.Render(fmt.Sprintf("Showing %d of %d items", len(m.filteredItems), len(m.allItems))) + "\n"
		}

		// Calculate visible range (show max items at a time)
		startIdx := 0
		endIdx := len(m.filteredItems)
		if endIdx > m.maxVisible {
			// Center cursor in visible area
			startIdx = m.cursor - m.maxVisible/2
			if startIdx < 0 {
				startIdx = 0
			}
			endIdx = startIdx + m.maxVisible
			if endIdx > len(m.filteredItems) {
				endIdx = len(m.filteredItems)
				startIdx = endIdx - m.maxVisible
				if startIdx < 0 {
					startIdx = 0
				}
			}
		}

		// Render visible items
		for idx := startIdx; idx < endIdx; idx++ {
			item := m.filteredItems[idx]
			itemStyle := lipgloss.NewStyle()

			// Highlight cursor
			prefix := "  "
			if idx == m.cursor {
				prefix = "▸ "
				itemStyle = itemStyle.Foreground(m.config.Color).Bold(true)
			}

			// Highlight currently selected item
			if item.IsSelected {
				itemStyle = itemStyle.Foreground(styles.ColorGreen)
			}

			// Format display text with optional metadata
			displayText := item.DisplayText
			if item.Metadata != "" {
				displayText += " " + styles.Subtle.Render(fmt.Sprintf("(%s)", item.Metadata))
			}

			content += itemStyle.Render(fmt.Sprintf("%s%s", prefix, displayText)) + "\n"
		}
	}

	// Help text
	content += "\n"
	helpText := "↑/↓: Navigate • Enter: Select"
	if m.config.AllowClear {
		clearText := "Clear"
		if m.config.ClearHelpText != "" {
			clearText = m.config.ClearHelpText
		}
		helpText += " • Ctrl+X: " + clearText
	}
	helpText += " • Esc: Cancel"
	content += styles.Subtle.Render(helpText)

	return modalStyle.Render(content)
}
