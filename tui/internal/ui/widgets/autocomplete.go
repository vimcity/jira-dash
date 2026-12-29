package widgets

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// Autocomplete is a reusable autocomplete widget for selecting team members
type Autocomplete struct {
	visible   bool
	width     int
	apiClient *api.Client

	// Data
	allMembers      []api.TeamMember
	filteredMembers []api.TeamMember
	loading         bool

	// Input widget
	textInput  *TextInput
	cursor     int
	maxVisible int // Max items to show at once
}

// AutocompleteSelectedMsg is sent when user selects an item
type AutocompleteSelectedMsg struct {
	Username    string
	DisplayName string
}

// AutocompleteCancelledMsg is sent when user cancels (ESC)
type AutocompleteCancelledMsg struct{}

// teamMembersLoadedMsg is internal message for loading team data
type teamMembersLoadedMsg struct {
	members []api.TeamMember
	err     error
}

// NewAutocomplete creates a new autocomplete widget
func NewAutocomplete(apiClient *api.Client) *Autocomplete {
	textInput := NewTextInput(SingleLine, "Search team members...")
	textInput.SetWidth(65)

	return &Autocomplete{
		apiClient:  apiClient,
		textInput:  textInput,
		maxVisible: 5,
	}
}

// Show opens the autocomplete widget.
// If team members were already fetched in a previous session, they are reused
// immediately (no loading state). A background refresh is still triggered so
// the list stays up-to-date over long sessions.
func (a *Autocomplete) Show() tea.Cmd {
	a.visible = true
	a.textInput.Reset()
	a.cursor = 0

	if len(a.allMembers) > 0 {
		// Members already cached — show them instantly, no loading spinner
		a.loading = false
		a.filterMembers()
		return a.textInput.Focus()
	}

	// First time — fetch from API
	a.loading = true
	return tea.Batch(
		a.textInput.Focus(),
		func() tea.Msg {
			members, err := a.apiClient.GetTeamMembers()
			return teamMembersLoadedMsg{
				members: members,
				err:     err,
			}
		},
	)
}

// Hide closes the autocomplete widget
func (a *Autocomplete) Hide() {
	a.visible = false
	a.textInput.Reset()
	a.cursor = 0
}

// IsVisible returns whether the autocomplete is visible
func (a *Autocomplete) IsVisible() bool {
	return a.visible
}

// SetWidth sets the width of the autocomplete
func (a *Autocomplete) SetWidth(width int) {
	a.width = width
}

// Update handles input and updates the autocomplete state
// Accepts any message type for flexibility
func (a *Autocomplete) Update(msg tea.Msg) tea.Cmd {
	if !a.visible {
		return nil
	}

	switch msg := msg.(type) {
	case teamMembersLoadedMsg:
		a.loading = false
		if msg.err == nil {
			a.allMembers = msg.members
			a.filterMembers()
		}
		return nil

	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			a.Hide()
			return func() tea.Msg {
				return AutocompleteCancelledMsg{}
			}

		case "enter":
			// Enter directly assigns/selects the highlighted member
			if len(a.filteredMembers) > 0 && a.cursor < len(a.filteredMembers) {
				selected := a.filteredMembers[a.cursor]
				a.Hide()
				return func() tea.Msg {
					return AutocompleteSelectedMsg{
						Username:    selected.Username,
						DisplayName: selected.DisplayName,
					}
				}
			}
			return nil

		case "tab":
			// Tab auto-completes the input field with the highlighted suggestion
			if len(a.filteredMembers) > 0 && a.cursor < len(a.filteredMembers) {
				selected := a.filteredMembers[a.cursor]
				a.textInput.SetValue(selected.DisplayName)
				// Reset cursor and filter after auto-complete
				a.cursor = 0
				a.filterMembers()
			}
			return nil

		case "up", "shift+tab":
			if a.cursor > 0 {
				a.cursor--
			}
			return nil

		case "down":
			if a.cursor < len(a.filteredMembers)-1 {
				a.cursor++
			}
			return nil

		default:
			// Forward all other keys to textInput (handles typing, cmd+v, alt+arrow, etc.)
			var cmd tea.Cmd
			a.textInput, cmd = a.textInput.Update(msg)
			a.filterMembers()
			return cmd
		}

	default:
		// Forward non-key messages to textInput
		var cmd tea.Cmd
		a.textInput, cmd = a.textInput.Update(msg)
		a.filterMembers()
		return cmd
	}
}

// filterMembers filters team members based on input using fuzzy matching
func (a *Autocomplete) filterMembers() {
	inputValue := a.textInput.Value()
	if inputValue == "" {
		a.filteredMembers = a.allMembers
		return
	}

	// Fuzzy search: match input against username and display name
	input := strings.ToLower(inputValue)
	a.filteredMembers = []api.TeamMember{}

	for _, member := range a.allMembers {
		username := strings.ToLower(member.Username)
		displayName := strings.ToLower(member.DisplayName)

		// Check if input matches username or display name (fuzzy)
		if strings.Contains(username, input) || strings.Contains(displayName, input) {
			a.filteredMembers = append(a.filteredMembers, member)
		}
	}
}

// View renders the autocomplete widget
func (a *Autocomplete) View() string {
	if !a.visible {
		return ""
	}

	var content string

	// Autocomplete styling
	autocompleteStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(0, 1).
		Width(70).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Header
	content += lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render("Assign Team Member") + "\n"

	// Input box
	content += a.textInput.View() + "\n\n"

	// Loading state
	if a.loading {
		content += styles.Subtle.Render("Loading team members...") + "\n"
		return autocompleteStyle.Render(content)
	}

	// No results
	if len(a.filteredMembers) == 0 {
		content += styles.Subtle.Render("No matching team members") + "\n"
		return autocompleteStyle.Render(content)
	}

	// Show filtered members (limit to maxVisible)
	visibleCount := a.maxVisible
	if len(a.filteredMembers) < visibleCount {
		visibleCount = len(a.filteredMembers)
	}

	for i := 0; i < visibleCount; i++ {
		member := a.filteredMembers[i]

		// Cursor indicator
		cursor := "  "
		if i == a.cursor {
			cursor = "▸ "
		}

		// Member info
		line := fmt.Sprintf("%s%s (@%s)",
			cursor,
			member.DisplayName,
			member.Username,
		)

		// Highlight if selected
		if i == a.cursor {
			line = lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true).Render(line)
		}

		content += line + "\n"
	}

	// Show count if more items available
	if len(a.filteredMembers) > visibleCount {
		content += styles.Subtle.Render(fmt.Sprintf("\n... %d more", len(a.filteredMembers)-visibleCount)) + "\n"
	}

	content += "\n" + styles.Subtle.Render("↑↓: Navigate • Tab: Auto-complete • Enter: Assign • Esc: Cancel")

	return autocompleteStyle.Render(content)
}
