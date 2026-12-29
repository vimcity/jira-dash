package issues

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

// jqlModalOuterWidthCols matches renderJQLModal outer lipgloss width.
const jqlModalOuterWidthCols = 146

// jqlModalInnerFillWidthCols approximates usable width inside that modal for inactive fillers.
const jqlModalInnerFillWidthCols = jqlModalOuterWidthCols - 8

var jqlSyntaxTokenPattern = regexp.MustCompile(`(?i)(>=|<=|!=|=|~|>|<|\b(?:AND|OR|NOT|IN|IS|EMPTY|ORDER|BY|ASC|DESC)\b|"(?:\\.|[^"])*"|\bcurrentUser\(\)|\b\d+[a-zA-Z]*\b)`)

// jqlSuggestionSlotVisualLines is the rendered height (in terminal rows) of the bordered suggestion
// dropdown plus its leading newline — measured once so an inactive spacer matches without drawing UI chrome.
var jqlSuggestionSlotVisualLines int

func init() {
	jqlSuggestionSlotVisualLines = measureJQLSuggestionSlotLines()
}

func measureJQLSuggestionSlotLines() int {
	suggestionStyle := lipgloss.NewStyle().
		Foreground(styles.ColorText).
		PaddingLeft(1).
		PaddingRight(1)
	var suggestionLines []string
	for len(suggestionLines) < jqlSuggestionMaxLines {
		suggestionLines = append(suggestionLines, suggestionStyle.Render(" "))
	}
	suggestionsContent := lipgloss.JoinVertical(lipgloss.Left, suggestionLines...)
	dropdownStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(0, 1)
	ref := "\n" + dropdownStyle.Render(suggestionsContent)
	return strings.Count(ref, "\n") + 1
}

// View renders the Issues screen
// This is the main view function that implements tea.Model interface
func (i *Issues) View() string {
	i.spinner.Style = lipgloss.NewStyle().Foreground(styles.ColorMauve)
	i.assignmentSpinner.Style = lipgloss.NewStyle().Foreground(styles.ColorYellow)
	if i.width == 0 {
		return "Loading..."
	}

	var content string

	// Show active JQL query if present (persistent display)
	if i.currentJQL != "" {
		jqlStyle := lipgloss.NewStyle().
			Foreground(styles.ColorBlue).
			Italic(true)
		content += styles.Subtle.Render("JQL: ") + jqlStyle.Render(i.currentJQL) + "\n\n"
	}

	// Cold start with no cached data — skeleton only; spinner lives in the tab.
	if i.loading && !i.dataLoaded {
		content += widgets.SkeletonTable(8, i.width-4)
		return content
	}

	// Show error if any (and we don't have cached data to show)
	if i.err != nil && !i.dataLoaded {
		content += styles.Error.Render(fmt.Sprintf("Error loading Issues: %v", i.err)) + "\n"
		content += styles.Subtle.Render("Press 'r' to retry") + "\n"
		return content
	}

	// Render main content (table or empty state)
	var mainContent string
	if len(i.filtered) == 0 {
		mainContent = i.renderEmptyState()
	} else {
		// Render issue table
		mainContent = i.renderIssueTable()
	}

	// Build base view
	baseView := content + mainContent

	// Show notification if active (at the top)
	if i.notification.IsVisible() {
		notificationView := i.notification.View()
		baseView = lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.Place(i.width, 1, lipgloss.Center, lipgloss.Top, notificationView),
			"",
			baseView,
		)
	}

	// Show assignment loading spinner (at the top, below notification)
	if i.assignmentInProgress {
		spinnerView := i.assignmentSpinner.View() + " " + styles.Subtle.Render("Assigning issue...")
		baseView = lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.Place(i.width, 1, lipgloss.Center, lipgloss.Top, spinnerView),
			"",
			baseView,
		)
	}

	// Build the full view with modals overlaid
	return i.renderWithModals(baseView)
}

// renderEmptyState renders the empty state when no issues are found
func (i *Issues) renderEmptyState() string {
	var content string

	// Show empty state
	content += styles.Error.Render("No issues found") + "\n\n"

	// Show active filters or JQL if any
	hasFiltersOrJQL := i.filterValue != "" || i.statusFilter != "" || i.assigneeFilter != "" || i.reporterFilter != "" || i.openSprintsOnly || i.currentJQL != ""

	if hasFiltersOrJQL {
		// Show active filters if any
		if i.filterValue != "" || i.statusFilter != "" || i.assigneeFilter != "" || i.reporterFilter != "" {
			content += styles.Info.Render("Active filters:") + "\n"
			if i.filterValue != "" {
				content += fmt.Sprintf("  Summary/Key: \"%s\"\n", i.filterValue)
			}
			if i.statusFilter != "" {
				content += fmt.Sprintf("  Status: \"%s\"\n", i.statusFilter)
			}
			if i.assigneeFilter != "" {
				content += fmt.Sprintf("  Assignee: \"%s\"\n", i.assigneeFilter)
			}
			if i.reporterFilter != "" {
				content += fmt.Sprintf("  Reporter: \"%s\"\n", i.reporterFilter)
			}
			content += "\n"
		}

		// Show help text
		if i.currentJQL != "" {
			content += styles.Subtle.Render("Press 'x' to clear JQL and restore default view, 'e' to edit query, or 'r' to reload") + "\n"
		} else {
			content += styles.Subtle.Render("Press 'x' to clear all filters or 'f' to adjust filters") + "\n"
		}
	} else {
		content += styles.Subtle.Render("Press 'r' to reload") + "\n"
	}

	return content
}

// renderIssueTable renders the issue table. Full keybindings are available via ?.
func (i *Issues) renderIssueTable() string {
	return i.issueTable.View()
}

// renderWithModals renders the base view with appropriate modal overlays
func (i *Issues) renderWithModals(baseView string) string {
	// Check modals in priority order (most specific first)
	if i.showIssueDetail && i.issueDetail != nil {
		// Issue detail view (full screen overlay)
		return i.issueDetail.View()
	} else if i.sprintScopeModal.IsVisible() {
		return widgets.OverlayModal(i.sprintScopeModal.View(), baseView, i.width, i.height)
	} else if i.showFilterModal {
		// Filter modal as centered overlay on top of base view
		modal := i.renderFilterModal()
		return widgets.OverlayModal(modal, baseView, i.width, i.height)
	} else if i.searchModal.IsVisible() {
		// Search modal as centered overlay on top of base view
		return i.searchModal.Overlay(baseView)
	} else if i.assignAutocomplete.IsVisible() {
		// Assign autocomplete as centered overlay on top of base view
		modal := i.assignAutocomplete.View()
		return widgets.OverlayModal(modal, baseView, i.width, i.height)
	} else if i.showJQLModal {
		modal := i.renderJQLModal()
		return widgets.OverlayModal(modal, baseView, i.width, i.height)
	} else if i.transitionModal.IsVisible() {
		// Transition modal as centered overlay on top of base view
		modal := i.transitionModal.View()
		return widgets.OverlayModal(modal, baseView, i.width, i.height)
	} else if i.resolveDefectModal.IsVisible() {
		modal := i.resolveDefectModal.View()
		return widgets.OverlayModal(modal, baseView, i.width, i.height)
	} else if i.subtasksModal.IsVisible() {
		// Subtasks modal as centered overlay on top of base view
		modal := i.subtasksModal.View()
		return widgets.OverlayModal(modal, baseView, i.width, i.height)
	}

	return baseView
}

// renderFilterModal renders the filter modal UI
func (i *Issues) renderFilterModal() string {
	var content string

	// Modal styling
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(1, 2).
		Width(50).
		Background(styles.ColorBase)

	// Title
	content += lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBlue).Render("Filter Issues") + "\n\n"

	// Show current filter mode with highlighting and current values
	modes := []struct {
		name    string
		value   string
		current string
	}{
		{"Summary/Key", "summary", i.filterValue},
		{"Status", "status", i.statusFilter},
		{"Issue Type", "issueType", i.issueTypeFilter},
		{"Assignee", "assignee", i.assigneeFilter},
		{"Reporter", "reporter", i.reporterFilter},
		{"Labels", "labels", i.labelsFilter},
	}

	for _, mode := range modes {
		displayText := mode.name
		if mode.current != "" && mode.value != i.filterMode {
			displayText += fmt.Sprintf(": \"%s\"", mode.current)
		}

		if mode.value == i.filterMode {
			content += lipgloss.NewStyle().
				Background(styles.ColorMantle).
				Bold(true).
				Padding(0, 1).
				Render("→ "+displayText) + "\n"
		} else {
			style := lipgloss.NewStyle().Padding(0, 1)
			if mode.current != "" {
				style = style.Foreground(styles.ColorGreen)
			}
			content += style.Render("  "+displayText) + "\n"
		}
	}

	content += "\n"

	// Input field - show label based on current mode, but keep visible for consistency
	var inputLabel string
	switch i.filterMode {
	case "issueType":
		inputLabel = "Issue Type"
	default:
		inputLabel = i.filterMode
	}

	content += lipgloss.NewStyle().Foreground(styles.ColorYellow).Render(
		fmt.Sprintf("Enter %s: ", inputLabel),
	) + "\n"
	content += fmt.Sprintf("> %s_\n", i.filterInputValue)
	content += "\n"

	// Modal actions use the same emphasized key hint treatment as other dialogs.
	if i.searchHistory.IsNavigatingHistory() {
		content += styles.Info.Render("[Browsing history]") + "  •  "
	}
	if i.historyDropdown.IsOpen() && i.historyDropdownMode == "filter" {
		content += "\n" + i.historyDropdown.View(44) + "\n"
	}
	content += widgets.RenderModalHints([]widgets.ModalHint{
		{Key: "↑↓/Tab", Description: "Switch"},
		{Key: "Ctrl+↑", Description: "Query history"},
		{Key: "Enter", Description: "Apply"},
		{Key: "Esc", Description: "Cancel"},
	})

	return modalStyle.Render(content)
}

// renderJQLModal renders the JQL query modal UI
func (i *Issues) renderJQLModal() string {
	var content string

	// Modal styling
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorMauve).
		Padding(1, 2).
		Width(jqlModalOuterWidthCols).
		Background(styles.ColorBase)

	content += lipgloss.NewStyle().Bold(true).Foreground(styles.ColorMauve).Render("JQL Query") + "\n\n"

	// Show loading state
	if i.jqlLoading {
		content += styles.Subtle.Render("Executing query...") + "\n"
		return modalStyle.Render(content)
	}

	// Help text with mode-specific examples
	content += i.renderJQLModeHelp()

	// Input field with cursor positioning
	content += i.renderJQLInput()

	if i.historyDropdown.IsOpen() && i.historyDropdownMode == "jql" {
		content += i.historyDropdown.View(jqlModalInnerFillWidthCols) + "\n"
	} else {
		// Fixed-height slot so centered overlay does not shift when suggestions appear.
		content += i.renderJQLSuggestionSlot()
	}

	content += "\n"

	// Help with mode toggle and new key bindings
	content += i.renderJQLHelpText()

	return modalStyle.Render(content)
}

// renderJQLModeHelp renders mode-specific help text
func (i *Issues) renderJQLModeHelp() string {
	var content string

	content += styles.Subtle.Render("Enter a JQL query to search for issues:") + "\n\n"
	content += styles.Info.Render("Examples:") + "\n"
	if i.projectKey != "" {
		content += fmt.Sprintf("  • project = %s AND status = \"In Progress\"\n", i.projectKey)
	} else {
		content += "  • status = \"In Progress\" ORDER BY updated DESC\n"
	}
	content += "  • assignee = currentUser() ORDER BY created DESC\n"
	content += "  • labels = frontend AND created >= -7d\n\n"

	return content
}

// renderJQLInput renders the JQL input field with cursor
func (i *Issues) renderJQLInput() string {
	content := lipgloss.NewStyle().Foreground(styles.ColorYellow).Render("JQL: ") + "\n"
	value := i.jqlInput.Value()
	if value == "" {
		return content + i.jqlInput.View() + "\n"
	}
	content += renderHighlightedJQL(value, i.jqlInput.CursorOffset(), i.jqlInput.Focused()) + "\n"
	return content
}

func renderHighlightedJQL(value string, cursor int, focused bool) string {
	if !focused {
		cursor = -1
	}
	baseStyle := lipgloss.NewStyle().Foreground(styles.ColorText)
	keywordStyle := lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true)
	operatorStyle := lipgloss.NewStyle().Foreground(styles.ColorYellow).Bold(true)
	stringStyle := lipgloss.NewStyle().Foreground(styles.ColorTeal)
	functionStyle := lipgloss.NewStyle().Foreground(styles.ColorTeal)
	numberStyle := lipgloss.NewStyle().Foreground(styles.ColorPeach)

	result := strings.Builder{}
	lastByte := 0
	lastRune := 0
	for _, match := range jqlSyntaxTokenPattern.FindAllStringIndex(value, -1) {
		gapRunes := utf8.RuneCountInString(value[lastByte:match[0]])
		gapCursor := cursor
		if cursor == lastRune+gapRunes {
			gapCursor = -1
		}
		result.WriteString(renderJQLChunk(value[lastByte:match[0]], baseStyle, gapCursor, lastRune))
		matchText := value[match[0]:match[1]]
		style := baseStyle
		switch {
		case strings.EqualFold(matchText, "currentUser()"):
			style = functionStyle
		case strings.HasPrefix(matchText, "\""):
			style = stringStyle
		case regexp.MustCompile(`^[0-9]`).MatchString(matchText):
			style = numberStyle
		case regexp.MustCompile(`(?i)^(AND|OR|NOT|IN|IS|EMPTY|ORDER|BY|ASC|DESC)$`).MatchString(matchText):
			style = keywordStyle
		default:
			style = operatorStyle
		}
		result.WriteString(renderJQLChunk(matchText, style, cursor, lastRune+gapRunes))
		lastByte = match[1]
		lastRune += gapRunes + utf8.RuneCountInString(matchText)
	}
	result.WriteString(renderJQLChunk(value[lastByte:], baseStyle, cursor, lastRune))
	return result.String()
}

func renderJQLChunk(text string, style lipgloss.Style, cursor, startRune int) string {
	runes := []rune(text)
	if cursor < startRune || cursor > startRune+len(runes) {
		return style.Render(text)
	}
	before := string(runes[:cursor-startRune])
	after := string(runes[cursor-startRune:])
	return style.Render(before) + jqlCursorStyle() + style.Render(after)
}

func jqlCursorStyle() string {
	return lipgloss.NewStyle().Reverse(true).Render(" ")
}

// renderJQLSuggestionSlot renders exactly jqlSuggestionMaxLines rows so modal height stays stable.
func (i *Issues) renderJQLSuggestionSlot() string {
	active := i.showJQLSuggestions && len(i.jqlSuggestions) > 0
	if !active {
		return i.renderJQLSuggestionInactivePlaceholder()
	}

	content := "\n"

	suggestionStyle := lipgloss.NewStyle().
		Foreground(styles.ColorText).
		PaddingLeft(1).
		PaddingRight(1)
	selectedStyle := lipgloss.NewStyle().
		Foreground(styles.ColorBase).
		Background(styles.ColorMauve).
		Bold(true).
		PaddingLeft(1).
		PaddingRight(1)

	var suggestionLines []string
	for idx, suggestion := range i.jqlSuggestions {
		if idx == i.jqlSuggestionIndex {
			suggestionLines = append(suggestionLines, selectedStyle.Render(fmt.Sprintf("→ %s", suggestion)))
		} else {
			suggestionLines = append(suggestionLines, suggestionStyle.Render(fmt.Sprintf("  %s", suggestion)))
		}
	}
	for len(suggestionLines) < jqlSuggestionMaxLines {
		suggestionLines = append(suggestionLines, suggestionStyle.Render(" "))
	}

	suggestionsContent := lipgloss.JoinVertical(lipgloss.Left, suggestionLines...)

	dropdownStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBlue).
		Padding(0, 1)

	content += dropdownStyle.Render(suggestionsContent)

	return content
}

// renderJQLSuggestionInactivePlaceholder reserves the same vertical space as the bordered dropdown
// without borders or styled cells (those drew a faint “ghost” box on many terminals).
func (i *Issues) renderJQLSuggestionInactivePlaceholder() string {
	w := jqlModalInnerFillWidthCols
	if i.width > 0 && i.width < w {
		w = i.width
	}
	raw := strings.Join(make([]string, jqlSuggestionSlotVisualLines), "\n")
	return lipgloss.NewStyle().
		Background(styles.ColorBase).
		Width(w).
		Render(raw)
}

// renderJQLHelpText renders help text based on current mode and state
func (i *Issues) renderJQLHelpText() string {
	if i.showJQLSuggestions {
		return widgets.RenderModalHints([]widgets.ModalHint{
			{Key: "Tab/Enter", Description: "Accept"},
			{Key: "↑↓", Description: "Navigate"},
			{Key: "Esc", Description: "Close suggestions"},
			{Key: "Ctrl+↑", Description: "Query history"},
			{Key: "Cmd/Ctrl+V", Description: "Paste"},
		})
	}
	return widgets.RenderModalHints([]widgets.ModalHint{
		{Key: "Tab", Description: "Suggestions"},
		{Key: "Ctrl+↑", Description: "Query history"},
		{Key: "Alt+←→", Description: "Jump word"},
		{Key: "←→", Description: "Move"},
		{Key: "Ctrl+U", Description: "Clear"},
		{Key: "Cmd/Ctrl+V", Description: "Paste"},
		{Key: "Enter", Description: "Execute"},
		{Key: "Esc", Description: "Cancel"},
	})
}
