package widgets

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// FixVersionsModal is a reusable widget for editing issue fix versions
type FixVersionsModal struct {
	// Display state
	visible  bool
	width    int
	issueKey string

	// Data
	allVersions      []api.Version
	filteredVersions []api.Version
	currentVersionID string // Currently selected version ID
	loading          bool

	// Create confirmation state
	showCreateConfirm  bool
	pendingVersionName string

	// Input widget
	textInput  *TextInput
	cursor     int
	maxVisible int // Max items to show at once

	// API client for making requests
	apiClient *api.Client
}

// FixVersionsModalCmd types that the parent screen should handle
type LoadFixVersionsForModalCmd struct {
	IssueKey string
}

type UpdateFixVersionsFromModalCmd struct {
	IssueKey  string
	VersionID string // Single version ID (not multiple)
}

type CreateFixVersionFromModalCmd struct {
	IssueKey    string
	VersionName string
}

// NewFixVersionsModal creates a new fix versions modal with default API client
func NewFixVersionsModal() *FixVersionsModal {
	return NewFixVersionsModalWithClient(api.DefaultClient())
}

// NewFixVersionsModalWithClient creates a new fix versions modal with a specific API client (for connection pooling)
func NewFixVersionsModalWithClient(apiClient *api.Client) *FixVersionsModal {
	textInput := NewTextInput(SingleLine, "Type to search versions...")
	textInput.SetWidth(45)

	return &FixVersionsModal{
		apiClient:  apiClient,
		textInput:  textInput,
		maxVisible: 8,
	}
}

// Show opens the modal for a specific issue
func (m *FixVersionsModal) Show(issueKey string, currentVersionID string) tea.Cmd {
	m.visible = true
	m.issueKey = issueKey
	m.textInput.Reset()
	m.cursor = 0
	m.loading = true
	m.allVersions = nil
	m.filteredVersions = nil
	m.currentVersionID = currentVersionID
	m.showCreateConfirm = false
	m.pendingVersionName = ""

	return tea.Batch(
		m.textInput.Focus(),
		func() tea.Msg {
			return LoadFixVersionsForModalCmd{IssueKey: issueKey}
		},
	)
}

// Hide closes the modal
func (m *FixVersionsModal) Hide() {
	m.visible = false
	m.loading = false
	m.allVersions = nil
	m.filteredVersions = nil
	m.textInput.Reset()
	m.cursor = 0
	m.currentVersionID = ""
	m.showCreateConfirm = false
	m.pendingVersionName = ""
}

// IsVisible returns whether the modal is visible
func (m *FixVersionsModal) IsVisible() bool {
	return m.visible
}

// SetWidth sets the modal width
func (m *FixVersionsModal) SetWidth(width int) {
	m.width = width
}

// SetVersions updates the versions data
func (m *FixVersionsModal) SetVersions(versions []api.Version) {
	m.allVersions = versions
	m.loading = false
	m.cursor = 0
	m.filterVersions()
}

func (m *FixVersionsModal) findVersionByName(name string) (api.Version, bool) {
	for _, version := range m.allVersions {
		if strings.EqualFold(version.Name, name) {
			return version, true
		}
	}
	return api.Version{}, false
}

func (m *FixVersionsModal) selectVersionCmd(versionID string) tea.Cmd {
	issueKey := m.issueKey
	m.Hide()
	return func() tea.Msg {
		return UpdateFixVersionsFromModalCmd{
			IssueKey:  issueKey,
			VersionID: versionID,
		}
	}
}

func (m *FixVersionsModal) createVersionCmd(versionName string) tea.Cmd {
	issueKey := m.issueKey
	m.Hide()
	return func() tea.Msg {
		return CreateFixVersionFromModalCmd{
			IssueKey:    issueKey,
			VersionName: versionName,
		}
	}
}

func (m *FixVersionsModal) handleCreateConfirmation(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "y", "Y":
		versionName := m.pendingVersionName
		m.showCreateConfirm = false
		m.pendingVersionName = ""
		return m.createVersionCmd(versionName)
	case "n", "N", "esc":
		m.showCreateConfirm = false
		m.pendingVersionName = ""
		return nil
	}
	return nil
}

func (m *FixVersionsModal) trySelectVersion() tea.Cmd {
	if len(m.filteredVersions) > 0 && m.cursor < len(m.filteredVersions) {
		selected := m.filteredVersions[m.cursor]
		return m.selectVersionCmd(selected.ID)
	}

	typed := strings.TrimSpace(m.textInput.Value())
	if typed == "" {
		return nil
	}
	if version, ok := m.findVersionByName(typed); ok {
		return m.selectVersionCmd(version.ID)
	}

	m.showCreateConfirm = true
	m.pendingVersionName = typed
	return nil
}

// filterVersions filters versions based on input using fuzzy matching
func (m *FixVersionsModal) filterVersions() {
	inputValue := m.textInput.Value()
	if inputValue == "" {
		m.filteredVersions = m.allVersions
		return
	}

	// Fuzzy search: match input against version name
	input := strings.ToLower(inputValue)
	m.filteredVersions = []api.Version{}

	for _, version := range m.allVersions {
		versionName := strings.ToLower(version.Name)

		// Check if input matches version name (fuzzy)
		if strings.Contains(versionName, input) {
			m.filteredVersions = append(m.filteredVersions, version)
		}
	}
}

// Update handles input and returns commands
func (m *FixVersionsModal) Update(msg tea.Msg) tea.Cmd {
	if !m.visible {
		return nil
	}

	// Handle keyboard events
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		if m.showCreateConfirm {
			return nil
		}
		// Forward non-key messages to textInput
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		m.filterVersions()
		return cmd
	}

	if m.showCreateConfirm {
		return m.handleCreateConfirmation(keyMsg)
	}

	switch keyMsg.String() {
	case "esc":
		m.Hide()
		return nil

	case "enter", "tab":
		return m.trySelectVersion()

	case "up", "shift+tab":
		if m.cursor > 0 {
			m.cursor--
		}
		return nil

	case "down":
		if m.cursor < len(m.filteredVersions)-1 {
			m.cursor++
		}
		return nil

	default:
		// Forward all other keys to textInput (handles typing, cmd+v, alt+arrow, etc.)
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		m.filterVersions()
		return cmd
	}
}

func (m *FixVersionsModal) renderCreateConfirmation() string {
	modalWidth := 58
	message := fmt.Sprintf("Create fix version '%s'?", m.pendingVersionName)
	return RenderConfirmationDialog(message, modalWidth)
}

// View renders the modal
func (m *FixVersionsModal) View() string {
	if !m.visible {
		return ""
	}

	if m.showCreateConfirm {
		return lipgloss.JoinVertical(lipgloss.Center,
			m.renderModalContent(),
			"",
			m.renderCreateConfirmation(),
		)
	}

	return m.renderModalContent()
}

func (m *FixVersionsModal) renderModalContent() string {
	var content string

	// Modal styling - compact
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(50).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Title
	content += lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render(
		"Select Fix Version",
	) + "\n"

	// Input box
	content += m.textInput.View() + "\n\n"

	// Show loading state
	if m.loading {
		content += styles.Subtle.Render("Loading versions...") + "\n"
		return modalStyle.Render(content)
	}

	// Show filtered versions
	inputValue := m.textInput.Value()
	if len(m.filteredVersions) == 0 {
		if inputValue == "" {
			content += styles.Subtle.Render("No versions available") + "\n"
		} else {
			content += styles.Subtle.Render(fmt.Sprintf("No versions matching '%s'", inputValue)) + "\n"
			content += styles.Subtle.Render("Press Enter to create this fix version") + "\n"
		}
	} else {
		// Show count if filtered
		if len(m.filteredVersions) < len(m.allVersions) {
			content += styles.Subtle.Render(fmt.Sprintf("Showing %d of %d versions", len(m.filteredVersions), len(m.allVersions))) + "\n"
		}

		// Calculate visible range (show max 8 at a time)
		startIdx := 0
		endIdx := len(m.filteredVersions)
		if endIdx > m.maxVisible {
			// Center cursor in visible area
			startIdx = m.cursor - m.maxVisible/2
			if startIdx < 0 {
				startIdx = 0
			}
			endIdx = startIdx + m.maxVisible
			if endIdx > len(m.filteredVersions) {
				endIdx = len(m.filteredVersions)
				startIdx = endIdx - m.maxVisible
				if startIdx < 0 {
					startIdx = 0
				}
			}
		}

		// Render visible items
		for idx := startIdx; idx < endIdx; idx++ {
			version := m.filteredVersions[idx]
			itemStyle := lipgloss.NewStyle()

			// Highlight cursor
			prefix := "  "
			if idx == m.cursor {
				prefix = "▸ "
				itemStyle = itemStyle.Foreground(styles.ColorBlue).Bold(true)
			}

			// Highlight current version
			if version.ID == m.currentVersionID {
				itemStyle = itemStyle.Foreground(styles.ColorGreen)
			}

			content += itemStyle.Render(fmt.Sprintf("%s%s", prefix, version.Name)) + "\n"
		}
	}

	content += "\n" + styles.Subtle.Render("↑↓: Navigate • Tab/Enter: Select • Esc: Cancel • Cmd+V: Paste • Alt+arrows: Navigate")

	return modalStyle.Render(content)
}
