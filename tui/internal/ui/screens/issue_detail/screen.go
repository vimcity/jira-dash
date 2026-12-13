package issue_detail

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/cache"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

// IssueDetail displays detailed information about a single Jira issue
// Supports viewing and editing issue details, comments, and subtasks
type IssueDetail struct {
	width     int
	height    int
	apiClient *api.Client
	spinner   spinner.Model

	// State
	loading         bool
	loadingComments bool
	err             error
	issue           *api.Issue
	comments        []api.Comment
	issueHistory    []string
	wantsClose      bool // Set to true when viewer wants to be closed

	// Subtasks state
	subtasksData       []api.Issue
	subtasksLoading    bool
	subtasksErr        error
	subtasksCursor     int
	subtaskInputMode   string // "", "create", "assign"
	subtaskCreateInput *widgets.TextInput

	// Linked issues state
	linkedIssuesData   []api.IssueLink
	linkedIssuesErr    error
	linkedIssuesCursor int
	showLinkModal      bool
	linkModalFocus     int // 0 = issue key, 1 = link type picker
	linkInput          *widgets.TextInput
	linkTypePicker     *widgets.InlinePicker

	// Attachments state
	attachmentsData          []api.Attachment
	attachmentsCursor        int
	attachmentPreview        []byte
	attachmentPreviewName    string
	attachmentPreviewLoading bool
	attachmentCache          *cache.AttachmentCache
	attachmentCachePaths     map[int]string // attachment index → cache file path

	// Subtasks modal
	subtasksModal *widgets.SubtasksModal

	// Transition modal widget
	transitionModal *widgets.TransitionModal

	// Fix versions modal widget
	fixVersionsModal *widgets.FixVersionsModal

	// Labels modal widget
	labelsModal *widgets.LabelsModal

	// Components modal widget
	componentsModal *widgets.ComponentsModal

	// Sprint selector modal widget
	sprintModal *widgets.SprintSelectorModal

	// Epic link modal (Epic Link field)
	epicModal *widgets.EpicModal

	// Dynamic Jira field editor
	editableFields       []api.EditableField
	fieldsLoading        bool
	fieldsVisible        bool
	fieldsCursor         int
	fieldSearch          string
	fieldEditing         bool
	fieldOptionCursor    int
	fieldSelectedOptions map[string]bool
	fieldInput           *widgets.TextInput
	selectedField        *api.EditableField
	requestedField       string
	pendingFieldName     string
	fieldSaving          bool

	// Autocomplete widget for assignee selection
	autocomplete          *widgets.Autocomplete
	pendingAssigneeUpdate bool

	// Notification widget
	notification *widgets.Notification

	// UI state
	activeTab      string // "details", "linked", "attachments"
	editMode       string // "", "title", "description", "points", "labels"
	editInputValue string

	// confirmDiscardEdit is set when the user presses Esc while editing;
	// the edit is only cancelled after they confirm in the dialog.
	confirmDiscardEdit bool
	showCommentInput   bool
	scrollOffset       int
	commentsCursor     int

	// focusCommentID marks the comment opened from the inbox: we scroll to it
	// and bar it until the user scrolls away.
	focusCommentID    string
	focusScrollDone   bool
	commentLineStarts map[string]int

	// Shortcuts overlay (see helpkeys.ContextHelpKey, default "?")
	showShortcutsOverlay bool
	shortcutsScroll      int

	// Description editor
	descriptionEditor textarea.Model

	// Title editor (single-line rich input)
	titleEditor *widgets.TextInput

	// Comment input
	commentInput *widgets.TextInput
}

// NewIssueDetail creates a new IssueDetail with default API client
func NewIssueDetail() *IssueDetail {
	return NewIssueDetailWithClient(api.DefaultClient())
}

// NewIssueDetailWithClient creates an IssueDetail with a specific API client (for connection pooling)
func NewIssueDetailWithClient(apiClient *api.Client) *IssueDetail {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(styles.ColorMauve)

	// Initialize textarea for description editing
	ta := textarea.New()
	ta.Placeholder = "Enter description..."
	ta.ShowLineNumbers = false
	ta.CharLimit = 0 // No limit
	ta.SetWidth(76)  // Width within modal (accounting for padding/borders)
	ta.SetHeight(15) // Allow scrolling for longer descriptions
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ta.FocusedStyle.Base = lipgloss.NewStyle()
	ta.FocusedStyle.Prompt = lipgloss.NewStyle().Foreground(styles.ColorYellow)
	ta.FocusedStyle.Text = lipgloss.NewStyle().Foreground(styles.ColorText)
	ta.BlurredStyle.Prompt = lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	ta.BlurredStyle.Text = lipgloss.NewStyle().Foreground(styles.ColorSubtext)
	ta.KeyMap.InsertNewline.SetEnabled(true)
	ta.Blur() // Start blurred

	// Create title editor (single-line rich input)
	titleInput := widgets.NewTextInput(widgets.SingleLine, "Enter title...")

	// Create comment input (multi-line with Ctrl+S to submit)
	commentInput := widgets.NewTextInput(widgets.MultiLine, "Enter comment...")
	commentInput.SetHeight(5)
	fieldInput := widgets.NewTextInput(widgets.SingleLine, "Enter field value...")

	// Create subtask input (single-line with Enter to submit)
	subtaskInput := widgets.NewTextInput(widgets.SingleLine, "Enter subtask summary...")
	subtaskInput.SetWidth(50)

	// Create link input (single-line for issue key)
	linkInput := widgets.NewTextInput(widgets.SingleLine, "Issue key (e.g., ABC-123)")
	linkInput.SetWidth(50)

	linkTypePicker := widgets.NewInlinePicker("Type to search link types...")
	linkTypePicker.SetWidth(50)

	return &IssueDetail{
		apiClient:            apiClient,
		loading:              true,
		spinner:              s,
		activeTab:            "details",
		attachmentCache:      cache.New(""),
		attachmentCachePaths: make(map[int]string),
		subtasksModal:        widgets.NewSubtasksModalWithClient(apiClient),
		transitionModal:      widgets.NewTransitionModalWithClient(apiClient),
		fixVersionsModal:     widgets.NewFixVersionsModalWithClient(apiClient),
		labelsModal:          widgets.NewLabelsModalWithClient(apiClient),
		componentsModal:      widgets.NewComponentsModalWithClient(apiClient),
		sprintModal:          widgets.NewSprintSelectorModalWithClient(apiClient, nil),
		epicModal:            widgets.NewEpicModalWithClient(apiClient),
		autocomplete:         widgets.NewAutocomplete(apiClient),
		notification:         widgets.NewNotification(),
		descriptionEditor:    ta,
		titleEditor:          titleInput,
		commentInput:         commentInput,
		fieldInput:           fieldInput,
		subtaskCreateInput:   subtaskInput,
		linkInput:            linkInput,
		linkTypePicker:       linkTypePicker,
	}
}

// LoadIssue loads a specific issue by key and starts a new navigation history.
func (d *IssueDetail) LoadIssue(issueKey string) tea.Cmd {
	d.issueHistory = nil
	return d.prepareIssueLoad(issueKey)
}

// OpenIssueFocusedComment opens an issue and, once comments arrive, scrolls to
// and highlights the given comment. Used by the inbox modal hand-off.
func (d *IssueDetail) OpenIssueFocusedComment(issueKey, commentID string) tea.Cmd {
	cmd := d.LoadIssue(issueKey)
	d.focusCommentID = commentID
	d.focusScrollDone = false
	d.commentLineStarts = nil
	return cmd
}

// LoadLinkedIssue opens a linked issue while preserving the current issue for Back.
func (d *IssueDetail) LoadLinkedIssue(issueKey string) tea.Cmd {
	if d.issue != nil && d.issue.Key != "" {
		d.issueHistory = append(d.issueHistory, d.issue.Key)
	}
	return d.prepareIssueLoad(issueKey)
}

func (d *IssueDetail) prepareIssueLoad(issueKey string) tea.Cmd {
	d.loading = true
	d.loadingComments = true // Set comments loading flag
	d.issue = nil            // Clear old issue data immediately
	d.comments = nil         // Clear old comments
	d.subtasksData = nil     // Clear old subtasks (for modal)
	d.linkedIssuesData = nil // Clear old linked issues
	d.attachmentsData = nil  // Clear old attachments
	d.attachmentPreview = nil
	d.attachmentPreviewName = ""
	d.attachmentPreviewLoading = false
	d.attachmentCachePaths = make(map[int]string)
	d.scrollOffset = 0    // Reset scroll position
	d.focusCommentID = "" // Clear any inbox focus hand-off
	d.focusScrollDone = false
	d.commentLineStarts = nil
	d.wantsClose = false // Reset close flag when loading new issue
	d.activeTab = "details"
	d.linkedIssuesCursor = 0
	d.attachmentsCursor = 0
	d.showShortcutsOverlay = false
	d.shortcutsScroll = 0
	// Load issue, comments, linked issues, and load subtasks for modal in parallel
	return tea.Batch(d.spinner.Tick, d.loadIssue(issueKey), d.loadComments(issueKey), d.loadSubtasks(issueKey), d.loadLinkedIssues(issueKey))
}

// WantsClose returns true if the viewer wants to be closed
func (d *IssueDetail) WantsClose() bool {
	return d.wantsClose
}

// Init initializes the IssueDetail screen
func (d *IssueDetail) Init() tea.Cmd {
	return d.spinner.Tick
}
