package widgets

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// SubtasksModal is a reusable widget for managing subtasks
type SubtasksModal struct {
	// Display state
	visible       bool
	width         int
	parentKey     string
	parentSummary string

	// Data
	subtasks []api.Issue
	loading  bool

	// Cursor and input
	cursor         int
	inputMode      string     // "", "create", "assign", "rename"
	createInput    *TextInput // For creating new subtasks
	renameInput    *TextInput // For renaming subtasks
	renameIssueKey string     // Track which subtask is being renamed

	// Status modal state
	showStatusModal    bool
	selectedIssueKey   string
	transitions        []api.Transition
	transitionCursor   int
	loadingTransitions bool

	// Delete confirmation state
	showDeleteConfirm  bool
	deleteIssueKey     string
	deleteIssueSummary string

	// Operation loading states
	operationInProgress bool          // True when assigning/deleting/transitioning
	operationMessage    string        // Message to show during operation
	operationSpinner    spinner.Model // Animated spinner for operations

	// Autocomplete widget for assignee selection
	autocomplete *Autocomplete

	// API client for making requests
	apiClient *api.Client
}

// SubtasksModalMsg types that the parent screen should handle
type LoadSubtasksCmd struct {
	ParentKey string
}

type CreateSubtaskCmd struct {
	ParentKey string
	Summary   string
}

type AssignSubtaskCmd struct {
	IssueKey string
	Assignee string
}

type DeleteSubtaskCmd struct {
	IssueKey string
}

type RenameSubtaskCmd struct {
	IssueKey   string
	NewSummary string
}

type LoadTransitionsCmd struct {
	IssueKey string
}

type TransitionIssueCmd struct {
	IssueKey     string
	TransitionID string
}

// NewSubtasksModal creates a new subtasks modal with default API client
func NewSubtasksModal() *SubtasksModal {
	return NewSubtasksModalWithClient(api.DefaultClient())
}

// NewSubtasksModalWithClient creates a new subtasks modal with a specific API client (for connection pooling)
func NewSubtasksModalWithClient(apiClient *api.Client) *SubtasksModal {
	// Create spinner for operations
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(styles.ColorYellow)

	// Create text input for subtask creation
	createInput := NewTextInput(SingleLine, "Enter subtask summary...")
	createInput.SetWidth(50)

	// Create text input for subtask renaming
	renameInput := NewTextInput(SingleLine, "Enter new summary...")
	renameInput.SetWidth(50)

	return &SubtasksModal{
		apiClient:        apiClient,
		autocomplete:     NewAutocomplete(apiClient),
		operationSpinner: s,
		createInput:      createInput,
		renameInput:      renameInput,
	}
}

// Show opens the modal for a specific parent issue
func (m *SubtasksModal) Show(parentKey, parentSummary string) tea.Cmd {
	m.visible = true
	m.parentKey = parentKey
	m.parentSummary = parentSummary
	m.cursor = 0
	m.loading = true
	m.subtasks = nil // Clear old subtasks data immediately
	m.inputMode = ""
	m.showStatusModal = false
	m.showDeleteConfirm = false
	m.deleteIssueKey = ""
	m.deleteIssueSummary = ""
	m.renameIssueKey = ""

	// Start spinner and load subtasks
	return tea.Batch(
		m.operationSpinner.Tick,
		func() tea.Msg {
			return LoadSubtasksCmd{ParentKey: parentKey}
		},
	)
}

// Hide closes the modal
func (m *SubtasksModal) Hide() {
	m.visible = false
	m.inputMode = ""
	m.showStatusModal = false
	m.showDeleteConfirm = false
	m.deleteIssueKey = ""
	m.deleteIssueSummary = ""
}

// IsVisible returns whether the modal is visible
func (m *SubtasksModal) IsVisible() bool {
	return m.visible
}

// GetParentKey returns the parent issue key for this subtasks modal
func (m *SubtasksModal) GetParentKey() string {
	return m.parentKey
}

// SetOperationLoading sets the loading state for an operation
func (m *SubtasksModal) SetOperationLoading(message string) tea.Cmd {
	m.operationInProgress = true
	m.operationMessage = message
	return m.operationSpinner.Tick
}

// ClearOperationLoading clears the loading state
func (m *SubtasksModal) ClearOperationLoading() {
	m.operationInProgress = false
	m.operationMessage = ""
}

// SetWidth sets the modal width
func (m *SubtasksModal) SetWidth(width int) {
	m.width = width
}

// SetSubtasks updates the subtasks data
func (m *SubtasksModal) SetSubtasks(subtasks []api.Issue) {
	m.subtasks = subtasks
	m.loading = false
}

// SetTransitions updates the transitions data
func (m *SubtasksModal) SetTransitions(transitions []api.Transition) {
	m.transitions = transitions
	m.loadingTransitions = false
	m.transitionCursor = 0
}

// UpdateSubtask updates a subtask after status change or assignment
func (m *SubtasksModal) UpdateSubtask(updatedIssue *api.Issue) {
	for idx, subtask := range m.subtasks {
		if subtask.Key == updatedIssue.Key {
			m.subtasks[idx] = *updatedIssue
			break
		}
	}
	m.showStatusModal = false
}

// AddSubtask adds a newly created subtask
func (m *SubtasksModal) AddSubtask(subtask *api.Issue) {
	m.subtasks = append(m.subtasks, *subtask)
}

// DeleteSubtask removes a subtask from the list
func (m *SubtasksModal) DeleteSubtask(issueKey string) {
	// Create a new slice to avoid issues with underlying array corruption
	newSubtasks := make([]api.Issue, 0, len(m.subtasks)-1)
	for _, subtask := range m.subtasks {
		if subtask.Key != issueKey {
			newSubtasks = append(newSubtasks, subtask)
		}
	}
	m.subtasks = newSubtasks

	// Adjust cursor if needed
	if m.cursor >= len(m.subtasks) {
		m.cursor = len(m.subtasks) - 1
		if m.cursor < 0 {
			m.cursor = 0
		}
	}
}

// UpdateWithMsg handles all message types (for autocomplete, etc.)
func (m *SubtasksModal) UpdateWithMsg(msg tea.Msg) tea.Cmd {
	// Handle spinner ticks when loading or operation is in progress
	if m.loading || m.operationInProgress {
		if _, ok := msg.(spinner.TickMsg); ok {
			var cmd tea.Cmd
			m.operationSpinner, cmd = m.operationSpinner.Update(msg)
			return cmd
		}
	}

	switch msg := msg.(type) {
	case AutocompleteSelectedMsg:
		// User selected a team member from autocomplete
		if m.selectedIssueKey != "" {
			return func() tea.Msg {
				return AssignSubtaskCmd{
					IssueKey: m.selectedIssueKey,
					Assignee: msg.Username,
				}
			}
		}
	case AutocompleteCancelledMsg:
		// User cancelled autocomplete (ESC)
		m.selectedIssueKey = ""
	case teamMembersLoadedMsg:
		// Forward to autocomplete
		return m.autocomplete.Update(msg)
	}
	return nil
}

// Update handles input and returns commands
func (m *SubtasksModal) Update(msg tea.KeyMsg) tea.Cmd {
	// Handle autocomplete (highest priority when visible)
	if m.autocomplete.IsVisible() {
		return m.autocomplete.Update(msg)
	}

	// Handle delete confirmation
	if m.showDeleteConfirm {
		return m.handleDeleteConfirmation(msg)
	}

	// Handle status modal input (but close the modal when transition starts)
	if m.showStatusModal && !m.operationInProgress {
		return m.handleStatusModalInput(msg)
	}

	// Handle input modes (create, assign)
	if m.inputMode != "" {
		return m.handleSubtaskInput(msg)
	}

	// Normal modal navigation
	switch msg.String() {
	case "esc", "q":
		m.Hide()
		// Return a no-op command to signal we handled the key
		// This prevents 'q' from quitting the app when modal is open
		return func() tea.Msg { return nil }
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		// +1 for "[+] Add new subtask" option
		maxCursor := len(m.subtasks)
		if m.cursor < maxCursor {
			m.cursor++
		}
	case "m":
		// Change status of selected subtask
		if m.cursor < len(m.subtasks) {
			subtask := m.subtasks[m.cursor]
			m.showStatusModal = true
			m.selectedIssueKey = subtask.Key
			m.loadingTransitions = true
			return func() tea.Msg {
				return LoadTransitionsCmd{IssueKey: subtask.Key}
			}
		}
	case "a":
		// Assign subtask - show autocomplete
		if m.cursor < len(m.subtasks) {
			m.selectedIssueKey = m.subtasks[m.cursor].Key
			return m.autocomplete.Show()
		}
	case "d":
		// Delete subtask - show confirmation first
		if m.cursor < len(m.subtasks) {
			subtask := m.subtasks[m.cursor]
			m.showDeleteConfirm = true
			m.deleteIssueKey = subtask.Key
			m.deleteIssueSummary = subtask.Summary
		}
	case "r":
		// Rename subtask - show rename input
		if m.cursor < len(m.subtasks) {
			subtask := m.subtasks[m.cursor]
			m.inputMode = "rename"
			m.renameIssueKey = subtask.Key
			m.renameInput.SetValue(subtask.Summary)
			return m.renameInput.Focus()
		}
	case "enter":
		// If on "[+] Add new subtask", enter create mode
		if m.cursor == len(m.subtasks) {
			m.inputMode = "create"
			return m.createInput.Focus()
		}
	}
	return nil
}

// handleSubtaskInput handles input for creating and renaming subtasks
func (m *SubtasksModal) handleSubtaskInput(msg tea.Msg) tea.Cmd {
	// Handle "create" mode
	if m.inputMode == "create" {
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			switch keyMsg.String() {
			case "esc":
				// Cancel create mode
				m.inputMode = ""
				m.createInput.Reset()
				return nil
			case "enter":
				// Submit new subtask
				if m.createInput.Value() != "" {
					summary := m.createInput.Value()
					m.inputMode = ""
					m.createInput.Reset()
					return func() tea.Msg {
						return CreateSubtaskCmd{
							ParentKey: m.parentKey,
							Summary:   summary,
						}
					}
				}
				return nil
			}
		}

		// Forward all messages to text input widget
		var cmd tea.Cmd
		m.createInput, cmd = m.createInput.Update(msg)
		return cmd
	}

	// Handle "rename" mode
	if m.inputMode == "rename" {
		// Check for special keys BEFORE forwarding to text input
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			switch keyMsg.String() {
			case "esc":
				// Cancel rename mode
				m.inputMode = ""
				m.renameInput.Reset()
				m.renameIssueKey = ""
				return nil
			case "enter", "ctrl+j", "ctrl+m":
				// Submit rename (check multiple Enter key variations)
				if m.renameInput.Value() != "" {
					newSummary := m.renameInput.Value()
					issueKey := m.renameIssueKey
					m.inputMode = ""
					m.renameInput.Reset()
					m.renameIssueKey = ""
					return func() tea.Msg {
						return RenameSubtaskCmd{
							IssueKey:   issueKey,
							NewSummary: newSummary,
						}
					}
				}
				// If input is empty, just cancel
				m.inputMode = ""
				m.renameInput.Reset()
				m.renameIssueKey = ""
				return nil
			default:
				// Forward all other keys to rename input widget
				var cmd tea.Cmd
				m.renameInput, cmd = m.renameInput.Update(msg)
				return cmd
			}
		}

		// If not a key message, forward to input
		var cmd tea.Cmd
		m.renameInput, cmd = m.renameInput.Update(msg)
		return cmd
	}

	return nil
}

// handleStatusModalInput handles keyboard input for the status modal
func (m *SubtasksModal) handleStatusModalInput(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc", "q":
		m.showStatusModal = false
		// Return a no-op command to signal we handled the key
		return func() tea.Msg { return nil }
	case "up", "k":
		if m.transitionCursor > 0 {
			m.transitionCursor--
		}
	case "down", "j":
		if m.transitionCursor < len(m.transitions)-1 {
			m.transitionCursor++
		}
	case "enter":
		if m.transitionCursor < len(m.transitions) {
			transition := m.transitions[m.transitionCursor]
			// Hide status modal so spinner becomes visible
			m.showStatusModal = false
			return func() tea.Msg {
				return TransitionIssueCmd{
					IssueKey:     m.selectedIssueKey,
					TransitionID: transition.ID,
				}
			}
		}
	}
	return nil
}

// handleDeleteConfirmation handles y/n input for delete confirmation
func (m *SubtasksModal) handleDeleteConfirmation(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "y", "Y":
		// Confirm deletion
		issueKey := m.deleteIssueKey
		m.showDeleteConfirm = false
		m.deleteIssueKey = ""
		m.deleteIssueSummary = ""
		return func() tea.Msg {
			return DeleteSubtaskCmd{IssueKey: issueKey}
		}
	case "n", "N", "esc":
		// Cancel deletion
		m.showDeleteConfirm = false
		m.deleteIssueKey = ""
		m.deleteIssueSummary = ""
		return nil
	}
	return nil
}

// View renders the modal
func (m *SubtasksModal) View() string {
	m.operationSpinner.Style = lipgloss.NewStyle().Foreground(styles.ColorYellow)
	if !m.visible {
		return ""
	}

	// Show autocomplete on top if active
	if m.autocomplete.IsVisible() {
		return lipgloss.JoinVertical(lipgloss.Center,
			m.renderSubtasksModal(),
			"",
			m.autocomplete.View(),
		)
	}

	// Show delete confirmation dialog on top if active
	if m.showDeleteConfirm {
		return lipgloss.JoinVertical(lipgloss.Center,
			m.renderSubtasksModal(),
			"",
			m.renderDeleteConfirmation(),
		)
	}

	// Show status modal on top if active
	if m.showStatusModal {
		return lipgloss.JoinVertical(lipgloss.Center,
			m.renderSubtasksModal(),
			"",
			m.renderStatusModal(),
		)
	}

	return m.renderSubtasksModal()
}

func (m *SubtasksModal) renderSubtasksModal() string {
	// Modal width
	modalWidth := 95

	// Modal styling
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(modalWidth).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Title
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(styles.ColorMauve).
		Render(fmt.Sprintf("Subtasks for %s", m.parentKey))

	var content string

	// Parent issue info
	content += styles.Subtle.Render(truncate(m.parentSummary, 85)) + "\n\n"

	// Show loading state with spinner
	if m.loading {
		content += m.operationSpinner.View() + " " + styles.Subtle.Render("Loading subtasks...") + "\n"
		return modalStyle.Render(title + "\n\n" + content)
	}

	// Show operation in progress (assigning, deleting)
	if m.operationInProgress {
		content += m.operationSpinner.View() + " " + m.operationMessage + "\n\n"
	}

	// Handle input modes
	if m.inputMode == "create" {
		content += lipgloss.NewStyle().Foreground(styles.ColorGreen).Render("Create new subtask:") + "\n\n"
		content += m.createInput.View() + "\n\n"
		content += RenderModalHints([]ModalHint{{Key: "Enter", Description: "Create"}, {Key: "Esc", Description: "Cancel"}})
		return modalStyle.Render(title + "\n\n" + content)
	}

	if m.inputMode == "rename" {
		content += lipgloss.NewStyle().Foreground(styles.ColorTeal).Render("Rename subtask:") + "\n\n"
		content += m.renameInput.View() + "\n\n"
		content += RenderModalHints([]ModalHint{{Key: "Enter", Description: "Confirm"}, {Key: "Esc", Description: "Cancel"}})
		return modalStyle.Render(title + "\n\n" + content)
	}

	// Note: "assign" mode now uses autocomplete widget, not manual input

	// Show subtasks
	if len(m.subtasks) == 0 {
		content += styles.Subtle.Render("No subtasks found") + "\n\n"
	} else {
		for idx, subtask := range m.subtasks {
			// Status indicator with color
			statusIcon := "⭘"
			statusColor := styles.ColorSubtext
			switch {
			case subtask.Status.IsDoneLike():
				statusIcon = "✓"
				statusColor = styles.ColorGreen
			case subtask.Status.IsInProgressLike():
				statusIcon = "◐"
				statusColor = styles.ColorYellow
			case subtask.Status.IsInReviewLike():
				statusIcon = "◎"
				statusColor = styles.ColorTeal
			}

			// Key styling
			keyStyle := lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true)

			// Assignee with color
			assignee := "Unassigned"
			assigneeColor := styles.ColorSubtext
			if subtask.Assignee != nil {
				assignee = "@" + subtask.Assignee.DisplayName
				if len(assignee) > 20 {
					assignee = assignee[:20] + "..."
				}
				assigneeColor = styles.ColorTeal
			}

			// Status name with color
			statusNameStyle := lipgloss.NewStyle().Foreground(statusColor)

			// Build index with highlighting if selected
			indexText := fmt.Sprintf("[%d]", idx+1)
			indexStyle := lipgloss.NewStyle().Foreground(styles.ColorSubtext)
			if idx == m.cursor {
				// Highlight only the index when selected with bright green
				indexStyle = lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true)
			}

			// Build left part (index, icon, key, status, summary)
			leftPart := fmt.Sprintf("%s %s %s  %s  %s",
				indexStyle.Render(indexText),
				lipgloss.NewStyle().Foreground(statusColor).Render(statusIcon),
				keyStyle.Render(subtask.Key),
				statusNameStyle.Render(subtask.Status.Name),
				truncate(subtask.Summary, 45),
			)

			// Build right part (assignee) - right aligned
			rightPart := lipgloss.NewStyle().Foreground(assigneeColor).Render(assignee)

			// Calculate available width: modal is 90, minus padding (4), minus 2 for line prefix
			availableWidth := 84
			leftPartLen := lipgloss.Width(leftPart)
			rightPartLen := lipgloss.Width(rightPart)

			// Add spacing to push assignee to the right
			spacing := availableWidth - leftPartLen - rightPartLen
			if spacing < 2 {
				spacing = 2 // Minimum spacing
			}

			line := leftPart + strings.Repeat(" ", spacing) + rightPart

			content += "  " + line + "\n"
		}
		content += "\n"
	}

	// Add new subtask option
	addIcon := "[+]"
	addIconStyle := lipgloss.NewStyle().Foreground(styles.ColorSubtext).Bold(true)
	if m.cursor == len(m.subtasks) {
		// Highlight only the [+] when selected with bright green
		addIconStyle = lipgloss.NewStyle().Foreground(styles.ColorGreen).Bold(true)
	}
	addText := addIconStyle.Render(addIcon) + " Add new subtask"
	content += "  " + addText + "\n\n"

	// Controls with colors
	keyStyle := lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true)
	descStyle := lipgloss.NewStyle().Foreground(styles.ColorSubtext)

	controls := fmt.Sprintf("%s %s • %s %s • %s %s • %s %s • %s %s • %s %s • %s %s",
		keyStyle.Render("↑↓/j/k"), descStyle.Render("Navigate"),
		keyStyle.Render("m"), descStyle.Render("Status"),
		keyStyle.Render("a"), descStyle.Render("Assign"),
		keyStyle.Render("r"), descStyle.Render("Rename"),
		keyStyle.Render("d"), descStyle.Render("Delete"),
		keyStyle.Render("Enter"), descStyle.Render("Add"),
		keyStyle.Render("Esc"), descStyle.Render("Close"),
	)
	content += controls

	return modalStyle.Render(title + "\n\n" + content)
}

func (m *SubtasksModal) renderStatusModal() string {
	modalWidth := 50

	// Modal styling
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(modalWidth).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Title
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(styles.ColorBlue).
		Render(fmt.Sprintf("Change Status for %s", m.selectedIssueKey))

	var content string

	// Show loading state
	if m.loadingTransitions {
		content += styles.Subtle.Render("Loading transitions...") + "\n"
		return modalStyle.Render(title + "\n\n" + content)
	}

	// Show transitions
	if len(m.transitions) == 0 {
		content += styles.Error.Render("No transitions available") + "\n"
	} else {
		for idx, transition := range m.transitions {
			itemStyle := lipgloss.NewStyle().Padding(0, 1)
			if idx == m.transitionCursor {
				itemStyle = itemStyle.Background(styles.ColorMantle).Bold(true)
			}

			line := fmt.Sprintf("%s → %s", transition.Name, transition.To.Name)
			content += itemStyle.Render(line) + "\n"
		}
	}

	content += "\n" + RenderModalHints([]ModalHint{
		{Key: "↑↓/j/k", Description: "Select"},
		{Key: "Enter", Description: "Confirm"},
		{Key: "Esc", Description: "Cancel"},
	})

	return modalStyle.Render(title + "\n\n" + content)
}

func (m *SubtasksModal) renderDeleteConfirmation() string {
	modalWidth := 60

	// Modal styling
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorYellow).
		Padding(1, 2).
		Width(modalWidth).
		Background(styles.ColorBase).Foreground(styles.ColorText).BorderBackground(styles.ColorBase)

	// Title
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(styles.ColorYellow).
		Render("⚠ Confirmation Required")

	// Message
	message := fmt.Sprintf("Are you sure you want to delete this subtask?\n\n%s: %s\n\nThis action cannot be undone.",
		m.deleteIssueKey,
		truncate(m.deleteIssueSummary, 70),
	)

	// Options
	options := lipgloss.NewStyle().
		Foreground(styles.ColorGreen).
		Bold(true).
		Render("Y = Yes  •  N = No  •  ESC = Cancel")

	content := title + "\n\n" + message + "\n\n" + options

	return modalStyle.Render(content)
}
