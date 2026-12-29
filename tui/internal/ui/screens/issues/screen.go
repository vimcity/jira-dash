package issues

import (
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/screens/issue_detail"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

// Issues is the main issues screen that displays and manages Jira issues
type Issues struct {
	width               int
	height              int
	issues              []api.Issue
	filtered            []api.Issue
	cachedStartupIssues []api.Issue // Original issues from startup, restored when clearing JQL
	loading             bool
	dataLoaded          bool // Track if data has been loaded at least once
	err                 error
	apiClient           *api.Client
	spinner             spinner.Model

	// Bubble-table for issue display
	issueTable *widgets.BubbleIssueTable

	// Filtering
	showFilterModal       bool
	filterMode            string // "", "summary", "status", "assignee", "reporter", "labels", "issueType"
	filterInputValue      string // Temporary input value in modal
	filterValue           string // Actual summary filter
	statusFilter          string
	assigneeFilter        string
	reporterFilter        string
	labelsFilter          string
	issueTypeFilter       string      // Filter by issue type name (Bug, Story, Spike, etc.)
	openSprintsOnly       bool        // Whether a sprint scope is active
	sprintScopeIDs        []string    // Selected sprint IDs
	preSprintFilterIssues []api.Issue // Snapshot before sprint scope replaces the list

	// Search history
	searchHistory *widgets.SearchHistoryInput
	jqlHistory    *widgets.SearchHistoryInput

	// Pagination
	currentPage   int
	pageSize      int
	totalIssues   int
	hasMore       bool
	isLoadingMore bool // Track if we're loading more (pagination) vs filtering

	// Subtasks modal widget
	subtasksModal *widgets.SubtasksModal

	// Transition modal widget
	transitionModal    *widgets.TransitionModal
	resolveDefectModal *widgets.ResolveDefectModal

	// Notification widget
	notification *widgets.Notification

	// Issue detail view
	showIssueDetail bool
	issueDetail     *issue_detail.IssueDetail

	// Search by issue ID modal
	searchModal *widgets.InputModal

	// Sprint scope selector
	sprintScopeModal *widgets.SprintSelectorModal

	// Assign issue autocomplete
	assignAutocomplete   *widgets.Autocomplete
	assignIssueKey       string // Track which issue to assign
	assignmentInProgress bool   // Track if assignment operation is in progress
	assignmentSpinner    spinner.Model

	// JQL query modal
	showJQLModal  bool
	jqlInput      *widgets.TextInput
	jqlInputValue string
	jqlCursorPos  int // Cursor position in JQL input (0 = start of string)
	jqlLoading    bool
	currentJQL    string // Track the active JQL query for persistent display
	projectKey    string // Jira project key fetched from backend

	// JQL autocomplete
	jqlSuggestions     []string
	jqlSuggestionIndex int
	showJQLSuggestions bool

	// Inline history dropdown for JQL and filter inputs
	historyDropdown     *widgets.RecentQueryDropdown
	historyDropdownMode string

	// Table sorting (maintained for 'S' key toggle)
	sortColumn widgets.ColumnType
	sortDesc   bool
}

// NewIssues creates a new Issues screen with default API client
func NewIssues() *Issues {
	return NewIssuesWithClient(api.DefaultClient())
}

// NewIssuesWithClient creates an Issues screen with a specific API client (for connection pooling)
func NewIssuesWithClient(client *api.Client) *Issues {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(styles.ColorMauve)

	// Create assignment spinner
	assignSpinner := spinner.New()
	assignSpinner.Spinner = spinner.Dot
	assignSpinner.Style = lipgloss.NewStyle().Foreground(styles.ColorYellow)

	i := &Issues{
		apiClient:          client,
		loading:            true,
		spinner:            s,
		assignmentSpinner:  assignSpinner,
		issueTable:         widgets.NewBubbleIssueTable(100, 20), // Will be resized on WindowSizeMsg
		subtasksModal:      widgets.NewSubtasksModalWithClient(client),
		transitionModal:    widgets.NewTransitionModalWithClient(client),
		resolveDefectModal: widgets.NewResolveDefectModal(),
		notification:       widgets.NewNotification(),
		searchHistory:      widgets.NewSearchHistoryInput("issues-filter"),
		jqlHistory:         widgets.NewSearchHistoryInput("issues-jql"),
		sprintScopeModal:   widgets.NewSprintSelectorModalWithClient(client, nil),
		jqlInput:           widgets.NewTextInput(widgets.SingleLine, "Enter JQL query..."),
		historyDropdown:    widgets.NewRecentQueryDropdown(),
		pageSize:           150,
		currentPage:        1,
		sortColumn:         widgets.ColUpdated,
		sortDesc:           true, // Default: newest first
	}
	i.jqlInput.SetWidth(140)
	i.jqlHistory.SetMaxItems(100)

	// Create search modal
	i.searchModal = widgets.NewInputModal(widgets.InputModalConfig{
		Title:        "🔍 Search by Issue ID",
		ThemeAccent:  func() lipgloss.Color { return styles.ColorGreen },
		Width:        50,
		InputLabel:   "Enter issue ID (e.g., ABC-123):",
		TransformKey: strings.ToUpper, // Auto-uppercase for issue keys
		OnSubmit: func(issueKey string) tea.Cmd {
			return i.searchIssue(issueKey)
		},
	})

	// Create assign autocomplete
	i.assignAutocomplete = widgets.NewAutocomplete(client)

	return i
}

// IsIssueDetailVisible reports whether the inline issue viewer has focus (for app-level key routing).
func (i *Issues) IsIssueDetailVisible() bool {
	return i.showIssueDetail && i.issueDetail != nil
}

// IsTabLoading reports whether the issues screen is loading or refreshing data.
func (i *Issues) IsTabLoading() bool {
	return i.loading
}

// TabSpinnerFrame returns the current spinner frame without its own styling so
// the tab style (including the active blue background) applies cleanly.
func (i *Issues) TabSpinnerFrame() string {
	old := i.spinner.Style
	i.spinner.Style = lipgloss.NewStyle()
	frame := i.spinner.View()
	i.spinner.Style = old
	return frame
}
