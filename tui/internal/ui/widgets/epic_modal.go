package widgets

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// Epic represents an epic in the modal
type Epic struct {
	Key    string
	Name   string
	Status string
}

// EpicModal is a wrapper around SelectorModal for editing issue epic link
type EpicModal struct {
	selector  *SelectorModal
	apiClient *api.Client
}

// EpicModalCmd types that the parent screen should handle
type LoadEpicsForModalCmd struct {
	IssueKey string
}

// NewEpicModal creates a new epic modal with default API client
func NewEpicModal() *EpicModal {
	return NewEpicModalWithClient(api.DefaultClient())
}

// NewEpicModalWithClient creates a new epic modal with a specific API client
func NewEpicModalWithClient(apiClient *api.Client) *EpicModal {
	config := SelectorConfig{
		Title:         "Select Epic",
		Icon:          "󰙨",
		ThemeAccent:   func() lipgloss.Color { return styles.ColorMauve },
		Width:         30,
		Placeholder:   "Type to search epics...",
		AllowClear:    true,
		ClearHelpText: "Clear",
	}

	return &EpicModal{
		selector:  NewSelectorModal(config),
		apiClient: apiClient,
	}
}

// Show opens the modal for a specific issue
func (m *EpicModal) Show(issueKey string, currentEpicKey string, epics []Epic) tea.Cmd {
	// Convert epics to selector items
	items := make([]SelectorItem, len(epics))
	for i, epic := range epics {
		items[i] = SelectorItem{
			ID:          epic.Key,
			DisplayText: fmt.Sprintf("%s - %s", epic.Key, epic.Name),
			Metadata:    epic.Status,
			IsSelected:  epic.Key == currentEpicKey,
		}
	}

	return m.selector.Show(issueKey, items)
}

// ShowLoading opens the modal in loading state
func (m *EpicModal) ShowLoading(issueKey string) tea.Cmd {
	return tea.Batch(
		m.selector.ShowLoading(issueKey),
		func() tea.Msg {
			return LoadEpicsForModalCmd{IssueKey: issueKey}
		},
	)
}

// SetEpics updates the epics data after loading
func (m *EpicModal) SetEpics(epics []Epic, currentEpicKey string) {
	items := make([]SelectorItem, len(epics))
	for i, epic := range epics {
		items[i] = SelectorItem{
			ID:          epic.Key,
			DisplayText: fmt.Sprintf("%s - %s", epic.Key, epic.Name),
			Metadata:    epic.Status,
			IsSelected:  epic.Key == currentEpicKey,
		}
	}
	m.selector.SetItems(items)
}

// Hide closes the modal
func (m *EpicModal) Hide() {
	m.selector.Hide()
}

// IsVisible returns whether the modal is visible
func (m *EpicModal) IsVisible() bool {
	return m.selector.IsVisible()
}

// SetWidth sets the modal width for responsive layouts.
func (m *EpicModal) SetWidth(width int) {
	m.selector.SetWidth(width)
}

// Update handles input and returns commands.
// SelectItemCmd is handled by the parent screen after the selector hides (see IssueDetail).
func (m *EpicModal) Update(msg tea.Msg) tea.Cmd {
	return m.selector.Update(msg)
}

// View renders the modal
func (m *EpicModal) View() string {
	return m.selector.View()
}
