package screens

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rgaur/jira-tui/internal/api"
	"github.com/rgaur/jira-tui/internal/config"
	"github.com/rgaur/jira-tui/internal/sprintscope"
	"github.com/rgaur/jira-tui/internal/ui/keybindings"
	"github.com/rgaur/jira-tui/internal/ui/messages"
	"github.com/rgaur/jira-tui/internal/ui/screens/issue_detail"
	"github.com/rgaur/jira-tui/internal/ui/styles"
	"github.com/rgaur/jira-tui/internal/ui/widgets"
)

type userLoadedMsg struct {
	user *api.User
	err  error
}

type dashboardCacheLoadedMsg struct {
	cache dashboardCache
	err   error
}

// Three separate messages — one per parallel JQL query.
// The dashboard merges them when all three have arrived.
type assignedIssuesLoadedMsg struct {
	issues   []api.Issue
	sprint   *api.Sprint
	siblings []api.Sprint
	err      error
}

type createdIssuesLoadedMsg struct {
	issues []api.Issue
	err    error
}

type reviewIssuesLoadedMsg struct {
	issues []api.Issue
	err    error
}

type dashboardProfileLoadedMsg struct {
	id     string
	issues []api.Issue
	err    error
}

type activeSprintLoadedMsg struct {
	sprint   *api.Sprint
	siblings []api.Sprint
	err      error
}

type Dashboard struct {
	width     int
	height    int
	apiClient *api.Client
	spinner   spinner.Model

	// State
	loading        bool
	dataLoaded     bool // Track if data has been loaded at least once
	err            error
	currentUser    *api.User
	activeSprint   *api.Sprint  // Primary active sprint from API (source of truth)
	siblingSprints []api.Sprint // Numbered sibling sprint lanes alongside the primary sprint
	myIssues       []api.Issue
	sprintIssues   []api.Issue // Issues assigned to me in active sprint
	createdByMe    []api.Issue // Issues created by me, updated in last 42 days
	reviewIssues   []api.Issue // Parent issues assigned to others with a current-sprint subtask assigned to me
	reviewLoading  bool

	// Issue fetch tracking — merge only after both JQL queries complete.
	createdFetchDone   bool
	assignedFetchDone  bool
	reviewFetchDone    bool
	reviewFetchStarted bool
	partialAssigned    []api.Issue
	partialCreated     []api.Issue
	partialReview      []api.Issue

	// Raw "assignee = me AND sprint in openSprints()" results. JQL already scopes sprint work;
	// we must not require SprintName on the model (sprint custom field IDs differ per Jira site).
	assignedSprintJQL []api.Issue
	// True after a fresh merge (or cache load with split) so categorizeIssues uses assignedSprintJQL.
	sprintAssignTrustsJQL bool

	// Named dashboard views
	viewMode          string
	dashboardProfiles []config.DashboardProfile
	profileIssues     map[string][]api.Issue
	profileLoading    map[string]bool
	dashboardSelector *widgets.SelectorModal
	profileLoadError  error

	// Bubble-table for unified issue display
	issuesTable *widgets.BubbleDashboardTable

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

	// Table sorting (maintained for 'S' key toggle)
	sortColumn widgets.ColumnType
	sortDesc   bool

	// Filter modal
	showFilterModal  bool
	filterMode       string // "summary", "status", "issueType"
	filterInputValue string // Temporary value being typed
	filterValue      string // Applied summary/key filter
	statusFilter     string // Applied status filter
	issueTypeFilter  string // Applied issue type filter

	// Assignee autocomplete (for 'a' key on table rows)
	assignAutocomplete   *widgets.Autocomplete
	assignIssueKey       string
	assignmentInProgress bool // Track if assignment operation is in progress
}

func NewDashboard() *Dashboard {
	return NewDashboardWithClient(api.DefaultClient())
}

// NewDashboardWithClient creates a Dashboard with a specific API client (for connection pooling)
func NewDashboardWithClient(client *api.Client) *Dashboard {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(styles.ColorBase).Bold(true)

	profiles, profileErr := config.LoadDashboardProfiles()
	if len(profiles) == 0 {
		profiles = config.DefaultDashboardProfiles()
	}
	viewMode := "assigned"
	for _, profile := range profiles {
		if profile.Enabled {
			viewMode = profile.ID
			break
		}
	}

	d := &Dashboard{
		apiClient:          client,
		loading:            true,
		spinner:            s,
		issuesTable:        widgets.NewBubbleDashboardTable(100, 20, "󰸗 My Issues"), // Will be resized on WindowSizeMsg
		subtasksModal:      widgets.NewSubtasksModalWithClient(client),
		transitionModal:    widgets.NewTransitionModalWithClient(client),
		resolveDefectModal: widgets.NewResolveDefectModal(),
		notification:       widgets.NewNotification(),
		sortColumn:         widgets.ColUpdated,
		sortDesc:           true,
		viewMode:           viewMode,
		dashboardProfiles:  profiles,
		profileIssues:      make(map[string][]api.Issue),
		profileLoading:     make(map[string]bool),
		dashboardSelector: widgets.NewSelectorModal(widgets.SelectorConfig{
			Title:       "Dashboards",
			Icon:        "󰕮",
			Color:       styles.ColorBlue,
			Width:       64,
			Placeholder: "Search dashboards...",
		}),
		profileLoadError: profileErr,
	}
	d.assignAutocomplete = widgets.NewAutocomplete(client)
	return d
}

func (d *Dashboard) dashboardProfile(id string) (config.DashboardProfile, bool) {
	for _, profile := range d.dashboardProfiles {
		if profile.ID == id {
			return profile, true
		}
	}
	return config.DashboardProfile{}, false
}

func (d *Dashboard) enabledDashboardProfiles() []config.DashboardProfile {
	profiles := make([]config.DashboardProfile, 0, len(d.dashboardProfiles))
	for _, profile := range d.dashboardProfiles {
		if profile.Enabled {
			profiles = append(profiles, profile)
		}
	}
	return profiles
}

func (d *Dashboard) openDashboardSelector() tea.Cmd {
	items := make([]widgets.SelectorItem, 0, len(d.enabledDashboardProfiles()))
	for _, profile := range d.enabledDashboardProfiles() {
		items = append(items, widgets.SelectorItem{
			ID:          profile.ID,
			DisplayText: profile.Name,
			Metadata:    profile.ID,
			IsSelected:  profile.ID == d.viewMode,
		})
	}
	d.dashboardSelector.SetWidth(d.width)
	return d.dashboardSelector.Show("dashboard", items)
}

func (d *Dashboard) selectDashboard(id string) tea.Cmd {
	profile, ok := d.dashboardProfile(id)
	if !ok || !profile.Enabled {
		return nil
	}
	d.viewMode = id
	if profile.Resolver == "" && profile.JQL != "" {
		if d.profileLoading[id] {
			return nil
		}
		if _, loaded := d.profileIssues[id]; !loaded {
			d.profileLoading[id] = true
			d.profileLoadError = nil
			return tea.Batch(d.spinner.Tick, d.loadDashboardProfile(profile))
		}
	}
	d.refreshCombinedIssuesTable()
	return nil
}

func (d *Dashboard) cycleDashboard() tea.Cmd {
	profiles := d.enabledDashboardProfiles()
	if len(profiles) == 0 {
		return nil
	}
	current := 0
	for index, profile := range profiles {
		if profile.ID == d.viewMode {
			current = index
			break
		}
	}
	return d.selectDashboard(profiles[(current+1)%len(profiles)].ID)
}

func (d *Dashboard) loadDashboardProfile(profile config.DashboardProfile) tea.Cmd {
	return func() tea.Msg {
		jql := config.ExpandDashboardJQL(profile.JQL, d.apiClient.JiraProjectKey)
		issues, err := d.apiClient.SearchIssuesJQL(jql, 200)
		return dashboardProfileLoadedMsg{id: profile.ID, issues: issues, err: err}
	}
}

func (d *Dashboard) Init() tea.Cmd {
	// Cache I/O is a command so Bubble Tea can paint the shell before disk work.
	// Created issues do not depend on sprint scope. Assigned issues must wait until
	// loadActiveSprint resolves sibling lanes that Jira may report in "future" —
	// firing both ResolveCurrentScope calls in parallel on cold start can otherwise
	// leave assigned JQL scoped to one lane while the stats panel shows both lanes.
	d.loading = true
	d.resetIssueFetchTracking()

	cmds := []tea.Cmd{d.spinner.Tick, d.loadCache(), d.loadUser(), d.loadActiveSprint(), d.loadCreatedIssues()}
	if profile, ok := d.dashboardProfile(d.viewMode); ok && profile.Resolver == "" && profile.JQL != "" {
		d.profileLoading[profile.ID] = true
		cmds = append(cmds, d.loadDashboardProfile(profile))
	}
	return tea.Batch(cmds...)
}

// Bump when on-disk shape or categorize semantics change so we never rehydrate stale rows.
const dashboardCacheSchemaVersion = 10

// dashboardCache is the structure we save to/load from disk
type dashboardCache struct {
	SchemaVersion  int          `json:"schema_version,omitempty"`
	User           *api.User    `json:"user"`
	ActiveSprint   *api.Sprint  `json:"active_sprint,omitempty"`
	SiblingSprints []api.Sprint `json:"sibling_sprints,omitempty"`
	Issues         []api.Issue  `json:"issues"`
	ReviewIssues   []api.Issue  `json:"review_issues,omitempty"`
	// AssignedSprintSplit + AssignedSprint preserve all current-sprint rows when sprint_name is empty
	// in API payloads (unmapped custom field), including teammates for compact workload stats.
	AssignedSprintSplit bool        `json:"assigned_sprint_split,omitempty"`
	AssignedSprint      []api.Issue `json:"assigned_sprint,omitempty"`
}

// loadCache reads cached data off the Bubble Tea update loop so the shell can paint first.
func (d *Dashboard) loadCache() tea.Cmd {
	return func() tea.Msg {
		var cache dashboardCache
		_, err := api.LoadCache("dashboard", &cache)
		return dashboardCacheLoadedMsg{cache: cache, err: err}
	}
}

func (d *Dashboard) applyCache(cache dashboardCache) {
	if cache.SchemaVersion != dashboardCacheSchemaVersion {
		_ = api.ClearCache("dashboard")
		return
	}

	d.currentUser = cache.User
	d.reviewIssues = append([]api.Issue(nil), cache.ReviewIssues...)
	d.activeSprint = cache.ActiveSprint
	d.siblingSprints = append([]api.Sprint(nil), cache.SiblingSprints...)
	d.myIssues = cache.Issues
	if cache.AssignedSprintSplit {
		d.assignedSprintJQL = cache.AssignedSprint
		d.sprintAssignTrustsJQL = true
	} else {
		d.assignedSprintJQL = nil
		d.sprintAssignTrustsJQL = false
	}
	d.categorizeIssues()
	d.dataLoaded = true
}

// saveToCache saves current data to disk cache for next startup
func (d *Dashboard) saveToCache() {
	cache := dashboardCache{
		SchemaVersion:  dashboardCacheSchemaVersion,
		User:           d.currentUser,
		ActiveSprint:   d.activeSprint,
		SiblingSprints: append([]api.Sprint(nil), d.siblingSprints...),
		Issues:         d.myIssues,
		ReviewIssues:   append([]api.Issue(nil), d.reviewIssues...),
	}
	if d.sprintAssignTrustsJQL {
		cache.AssignedSprintSplit = true
		cache.AssignedSprint = append([]api.Issue(nil), d.assignedSprintJQL...)
	}

	// Save asynchronously - we don't care if it fails
	// (it's just a performance optimization, not critical)
	_ = api.SaveCache("dashboard", cache)
}

func (d *Dashboard) loadUser() tea.Cmd {
	return func() tea.Msg {
		user, err := d.apiClient.GetCurrentUser()
		return userLoadedMsg{user: user, err: err}
	}
}

// loadIssuesParallel fires both JQL queries in parallel via tea.Batch.
// Results arrive as assignedIssuesLoadedMsg and createdIssuesLoadedMsg.
// maybeMergeIssues runs categorize once both have arrived.
func (d *Dashboard) loadIssuesParallel() tea.Cmd {
	d.resetIssueFetchTracking()
	return tea.Batch(
		d.loadAssignedIssues(true),
		d.loadCreatedIssues(),
		d.loadReviewIssues(true),
	)
}

func (d *Dashboard) resetIssueFetchTracking() {
	d.createdFetchDone = false
	d.assignedFetchDone = false
	d.reviewFetchDone = false
	d.reviewFetchStarted = false
	d.partialAssigned = nil
	d.partialCreated = nil
	d.partialReview = nil
}

func (d *Dashboard) maybeMergeIssues() {
	if !d.createdFetchDone || !d.assignedFetchDone {
		return
	}
	d.mergeIssues()
}

func (d *Dashboard) loadAssignedIssues(resolveScope bool) tea.Cmd {
	return func() tea.Msg {
		var primary *api.Sprint
		var siblings []api.Sprint
		var sprintIDs []string
		var scopeErr error

		if resolveScope || d.activeSprint == nil {
			primary, siblings, sprintIDs, scopeErr = sprintscope.ResolveCurrentScope(d.apiClient)
		} else {
			primary = d.activeSprint
			siblings = append([]api.Sprint(nil), d.siblingSprints...)
			sprintIDs = sprintscope.SprintIDs(primary, siblings)
		}

		jql := ""
		if profile, ok := d.dashboardProfile("assigned"); ok && profile.JQL != "" {
			jql = config.ExpandDashboardJQL(profile.JQL, d.apiClient.JiraProjectKey)
		} else {
			jql = fmt.Sprintf(
				"assignee = currentUser() AND %s AND %s ORDER BY updated DESC",
				sprintscope.SprintInClause(sprintIDs),
				api.ExcludeSubtasksJQLClause,
			)
		}
		issues, err := d.apiClient.SearchIssuesJQL(jql, 200)
		if scopeErr != nil && err == nil {
			err = scopeErr
		}
		return assignedIssuesLoadedMsg{
			issues:   issues,
			sprint:   primary,
			siblings: siblings,
			err:      err,
		}
	}
}

func (d *Dashboard) loadPreviousSprintIssueKeys(current *api.Sprint, siblings []api.Sprint) (map[string]struct{}, error) {
	keys := make(map[string]struct{})
	if d.apiClient == nil || current == nil {
		return keys, nil
	}

	closed, err := d.apiClient.ListSprints("closed")
	if err != nil {
		return keys, err
	}

	currentSprints := append([]api.Sprint{*current}, siblings...)
	selected := make(map[string]struct{})
	for _, active := range currentSprints {
		lane := sprintLaneKey(active.Name)
		var previous *api.Sprint
		for index := range closed {
			candidate := &closed[index]
			if _, alreadySelected := selected[candidate.ID]; alreadySelected {
				continue
			}
			if active.StartDate != nil && sprintEnd(candidate).After(*active.StartDate) {
				continue
			}
			if lane != "" && sprintLaneKey(candidate.Name) != lane {
				continue
			}
			if previous == nil || sprintEnd(candidate).After(sprintEnd(previous)) {
				previous = candidate
			}
		}
		if previous == nil {
			continue
		}
		selected[previous.ID] = struct{}{}
		issues, fetchErr := d.apiClient.GetSprintIssues(previous.ID)
		if fetchErr != nil {
			return keys, fetchErr
		}
		for _, issue := range issues {
			keys[issue.Key] = struct{}{}
		}
	}
	return keys, nil
}

func sprintLaneKey(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return ""
	}
	token := parts[0]
	dash := strings.LastIndex(token, "-")
	if dash < 0 {
		return token
	}
	if _, err := strconv.Atoi(token[dash+1:]); err != nil {
		return token
	}
	return token
}

func sprintEnd(sprint *api.Sprint) time.Time {
	if sprint == nil {
		return time.Time{}
	}
	if sprint.EndDate != nil {
		return *sprint.EndDate
	}
	if sprint.StartDate != nil {
		return *sprint.StartDate
	}
	return time.Time{}
}

func issueKeySet(keys []string) map[string]struct{} {
	set := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		set[key] = struct{}{}
	}
	return set
}

func issueKeys(set map[string]struct{}) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	return keys
}

func (d *Dashboard) loadReviewIssues(resolveScope bool) tea.Cmd {
	d.reviewFetchStarted = true
	d.reviewLoading = true
	return func() tea.Msg {
		profile, enabled := d.dashboardProfile("code-review")
		if !enabled || !profile.Enabled {
			return reviewIssuesLoadedMsg{}
		}
		// Code reviews optionally include an additional configured review project.
		var sprintIDs []string
		var err error
		if resolveScope || d.activeSprint == nil {
			// A personal-sprint lookup failure must not prevent review issues
			// from loading, so deliberately ignore the scope error here.
			_, _, sprintIDs, _ = sprintscope.ResolveCurrentScope(d.apiClient)
		} else {
			sprintIDs = sprintscope.SprintIDs(d.activeSprint, d.siblingSprints)
		}
		reviewer := d.currentUser
		if reviewer == nil {
			reviewer, err = d.apiClient.GetCurrentUser()
			if err != nil {
				return reviewIssuesLoadedMsg{err: err}
			}
		}
		// Jira often does not put the sprint value on subtasks, so query parent
		// issues first and inspect their subtasks instead.
		reviewProject := strings.TrimSpace(os.Getenv("JIRA_REVIEW_PROJECT_KEY"))
		var reviewScopes []string
		if len(sprintIDs) > 0 {
			reviewScopes = append(reviewScopes, sprintscope.SprintInClause(sprintIDs))
		}
		if reviewProject != "" {
			reviewScopes = append(reviewScopes, fmt.Sprintf("project = %s AND sprint in openSprints()", config.MustQuoteJQLProject(reviewProject)))
		}
		if len(reviewScopes) == 0 {
			return reviewIssuesLoadedMsg{}
		}
		jql := fmt.Sprintf("(%s) AND %s ORDER BY updated DESC", strings.Join(reviewScopes, " OR "), api.ExcludeSubtasksJQLClause)
		candidateParents, searchErr := d.apiClient.SearchIssuesJQL(jql, 200)
		if searchErr != nil {
			return reviewIssuesLoadedMsg{err: searchErr}
		}
		parents := make([]api.Issue, 0, len(candidateParents))
		for _, parent := range candidateParents {
			if parent.Assignee == nil || sameDashboardUser(*parent.Assignee, *reviewer) {
				continue
			}
			subtasks, subtasksErr := d.apiClient.GetSubtasks(parent.Key)
			if subtasksErr != nil {
				continue
			}
			for _, subtask := range subtasks {
				if subtask.Assignee != nil && sameDashboardUser(*subtask.Assignee, *reviewer) {
					parents = append(parents, parent)
					break
				}
			}
		}
		return reviewIssuesLoadedMsg{issues: parents}
	}
}

func sameDashboardUser(left, right api.User) bool {
	return (left.Key != "" && left.Key == right.Key) || (left.Name != "" && left.Name == right.Name) || (left.Email != "" && left.Email == right.Email)
}

func (d *Dashboard) loadCreatedIssues() tea.Cmd {
	return func() tea.Msg {
		jql := ""
		if profile, ok := d.dashboardProfile("created"); ok && profile.JQL != "" {
			jql = config.ExpandDashboardJQL(profile.JQL, d.apiClient.JiraProjectKey)
		} else {
			clauses := []string{"reporter = currentUser()"}
			if days := config.CreatedIssueLookbackDays(); days > 0 {
				clauses = append(clauses, fmt.Sprintf("created >= -%dd", days))
			}
			clauses = append(clauses, api.ExcludeSubtasksJQLClause)
			jql = strings.Join(clauses, " AND ") + " ORDER BY updated DESC"
		}
		issues, err := d.apiClient.SearchIssuesJQL(jql, 200)
		return createdIssuesLoadedMsg{issues: issues, err: err}
	}
}

// mergeIssues combines the partial result sets once both JQL queries have finished.
func (d *Dashboard) mergeIssues() {
	seen := make(map[string]bool)
	allIssues := make([]api.Issue, 0, len(d.partialAssigned)+len(d.partialCreated))

	for _, issue := range d.partialAssigned {
		if !seen[issue.Key] {
			allIssues = append(allIssues, issue)
			seen[issue.Key] = true
		}
	}
	for _, issue := range d.partialCreated {
		if !seen[issue.Key] {
			allIssues = append(allIssues, issue)
			seen[issue.Key] = true
		}
	}

	d.myIssues = allIssues
	d.assignedSprintJQL = append([]api.Issue(nil), d.partialAssigned...)
	d.sprintAssignTrustsJQL = true
	d.loading = false
	d.dataLoaded = true
	d.categorizeIssues()
	d.saveToCache()
}

func (d *Dashboard) loadActiveSprint() tea.Cmd {
	return func() tea.Msg {
		primary, siblings, _, err := sprintscope.ResolveCurrentScope(d.apiClient)
		return activeSprintLoadedMsg{sprint: primary, siblings: siblings, err: err}
	}
}

func (d *Dashboard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case dashboardCacheLoadedMsg:
		if msg.err == nil && !d.dataLoaded {
			d.applyCache(msg.cache)
		}
		return d, nil

	case dashboardProfileLoadedMsg:
		d.profileLoading[msg.id] = false
		d.profileLoadError = msg.err
		if msg.err == nil {
			d.profileIssues[msg.id] = append([]api.Issue(nil), msg.issues...)
			d.refreshCombinedIssuesTable()
		}
		return d, nil

	case widgets.SelectItemCmd:
		if msg.Context == "dashboard" {
			d.dashboardSelector.Hide()
			return d, d.selectDashboard(msg.ItemID)
		}

	case tea.WindowSizeMsg:
		d.width = msg.Width
		d.height = msg.Height
		// Update bubble-table size
		d.issuesTable.SetWidth(msg.Width)
		d.dashboardSelector.SetWidth(msg.Width)
		maxRows := d.getMaxVisibleRows()
		d.issuesTable.SetPageSize(maxRows)
		// Update issue detail size if showing
		if d.showIssueDetail && d.issueDetail != nil {
			d.issueDetail.Update(msg)
		}

	case tea.KeyMsg:
		// Handle assignee autocomplete before normal dashboard key bindings.
		if d.assignAutocomplete.IsVisible() {
			return d, d.assignAutocomplete.Update(msg)
		}
		if d.dashboardSelector.IsVisible() {
			return d, d.dashboardSelector.Update(msg)
		}

		// Handle filter modal input (highest priority when open)
		if d.showFilterModal {
			return d, d.handleFilterModalInput(msg)
		}

		// Handle transition modal input (highest priority after issue detail)
		if d.transitionModal.IsVisible() {
			cmd := d.transitionModal.Update(msg)
			return d, cmd
		}

		if d.resolveDefectModal.IsVisible() {
			cmd := d.resolveDefectModal.Update(msg)
			return d, cmd
		}

		// Handle subtasks modal input
		if d.subtasksModal.IsVisible() {
			cmd := d.subtasksModal.Update(msg)
			return d, cmd
		}

		// Handle issue detail view
		if d.showIssueDetail && d.issueDetail != nil {
			// Always delegate to issue detail first
			_, cmd := d.issueDetail.Update(msg)
			// Check if issue detail wants to be closed
			if d.issueDetail.WantsClose() {
				d.showIssueDetail = false
			}
			return d, cmd
		}

		bindings := keybindings.Current()
		if issue := d.issuesTable.GetSelectedIssue(); issue != nil {
			switch {
			case keybindings.Is(msg.String(), bindings.CopyKey):
				return d, CopyToClipboard(issue.Key)
			case keybindings.Is(msg.String(), bindings.CopyLink):
				return d, CopyToClipboard(d.apiClient.IssueURL(issue.Key))
			case keybindings.Is(msg.String(), bindings.CopyTitle):
				return d, CopyToClipboard(issue.Summary)
			case keybindings.Is(msg.String(), bindings.CopyDesc):
				return d, CopyToClipboard(issue.Description)
			}
		}
		switch msg.String() {
		case "T":
			return d, d.openDashboardSelector()
		case "up", "k", "down", "j", "g", "pgup", "pgdown":
			// Forward standard navigation keys to unified issues table
			d.issuesTable.Update(msg)
			return d, nil
		case "d", "ctrl+d":
			// Jump down 10 rows
			d.issuesTable.JumpRows(10)
			return d, nil
		case "u", "ctrl+u":
			// Jump up 10 rows
			d.issuesTable.JumpRows(-10)
			return d, nil
		case "G":
			// Go to last row in entire dataset
			total := d.issuesTable.GetTotalRows()
			if total > 0 {
				d.issuesTable.SetCurrentRow(total - 1)
			}
			return d, nil

		case "h":
			// Scroll columns left (show earlier columns)
			d.issuesTable.ScrollLeft()
			return d, nil
		case "l":
			// Scroll columns right (show later columns)
			d.issuesTable.ScrollRight()
			return d, nil

		case "enter":
			// Open issue in browser
			issue := d.issuesTable.GetSelectedIssue()
			if issue != nil {
				return d, OpenInBrowser(d.apiClient.IssueURL(issue.Key))
			}

		case "c":
			// Copy issue key to clipboard
			issue := d.issuesTable.GetSelectedIssue()
			if issue != nil {
				return d, CopyToClipboard(issue.Key)
			}

		case "C":
			// Copy issue link to clipboard (Shift+C)
			issue := d.issuesTable.GetSelectedIssue()
			if issue != nil {
				return d, CopyToClipboard(d.apiClient.IssueURL(issue.Key))
			}

		case "v":
			// View issue details
			issue := d.issuesTable.GetSelectedIssue()
			if issue != nil {
				// Always create a fresh instance to avoid stale data
				d.issueDetail = issue_detail.NewIssueDetailWithClient(d.apiClient)
				d.showIssueDetail = true
				// Set size before loading so spinner renders properly
				d.issueDetail.Update(tea.WindowSizeMsg{Width: d.width, Height: d.height})
				return d, d.issueDetail.LoadIssue(issue.Key)
			}

		case "s":
			// Open subtasks modal
			issue := d.issuesTable.GetSelectedIssue()
			if issue != nil {
				// Always create a fresh instance to avoid stale data
				d.subtasksModal = widgets.NewSubtasksModalWithClient(d.apiClient)
				d.subtasksModal.SetWidth(d.width)
				return d, d.subtasksModal.Show(issue.Key, issue.Summary)
			}

		case "S":
			// Cycle through sort columns (matches visual column order left-to-right)
			sortColumns := []widgets.ColumnType{
				widgets.ColSection,
				widgets.ColKey,
				widgets.ColSummary,
				widgets.ColStatus,
				widgets.ColAssignee,
				widgets.ColReporter,
				widgets.ColUpdated,
			}
			// Find current column in list
			currentIdx := 0
			for idx, col := range sortColumns {
				if d.sortColumn == col {
					currentIdx = idx
					break
				}
			}
			// Move to next column (wrap around)
			nextIdx := (currentIdx + 1) % len(sortColumns)
			nextCol := sortColumns[nextIdx]

			// Toggle sort on the new column
			d.issuesTable.ToggleSort(nextCol)
			d.sortColumn = nextCol
			return d, nil

		case "R":
			// Reverse/toggle sort direction on current column
			d.issuesTable.ToggleSort(d.sortColumn)
			return d, nil

		case "m":
			// Open status change modal for current issue
			issue := d.issuesTable.GetSelectedIssue()
			if issue != nil {
				d.transitionModal.SetWidth(d.width)
				return d, d.transitionModal.Show(issue.Key)
			}
		case "r":
			// Explicit reload — keep existing data visible while spinner runs.
			// Skip re-fetching the user (we have it); fire all three JQL queries in parallel.
			d.loading = true
			return d, tea.Batch(d.spinner.Tick, d.loadIssuesParallel())
		case "t":
			return d, d.cycleDashboard()
		case "/":
			// Open filter modal
			d.showFilterModal = true
			if d.filterMode == "" {
				d.filterMode = "summary"
			}
			// Pre-populate input with active value for current mode
			switch d.filterMode {
			case "summary":
				d.filterInputValue = d.filterValue
			case "status":
				d.filterInputValue = d.statusFilter
			case "issueType":
				d.filterInputValue = d.issueTypeFilter
			}
			return d, nil
		case "F":
			issue := d.issuesTable.GetSelectedIssue()
			if issue != nil {
				nextFlagged := !issue.Flagged
				return d, func() tea.Msg {
					updated, err := d.apiClient.UpdateIssueFlagged(issue.Key, nextFlagged)
					return messages.IssueFlaggedMsg{
						Issue: updated,
						Err:   err,
					}
				}
			}
			return d, nil
		case "x":
			// Clear all filters
			d.filterValue = ""
			d.statusFilter = ""
			d.issueTypeFilter = ""
			d.filterMode = ""
			d.filterInputValue = ""
			d.refreshCombinedIssuesTable()
			return d, nil
		case "a":
			// Assign issue - show autocomplete
			issue := d.issuesTable.GetSelectedIssue()
			if issue != nil {
				d.assignIssueKey = issue.Key
				d.assignAutocomplete.SetWidth(d.width)
				return d, d.assignAutocomplete.Show()
			}
			return d, nil
		case "K":
			// Clone issue (Shift+K)
			issue := d.issuesTable.GetSelectedIssue()
			if issue != nil {
				return d, func() tea.Msg {
					clonedIssue, err := d.apiClient.CloneIssue(issue.Key, nil)
					return messages.IssueClonedMsg{
						Issue: clonedIssue,
						Err:   err,
					}
				}
			}
			return d, nil
		}

	case userLoadedMsg:
		if msg.err != nil {
			if d.currentUser == nil {
				d.err = msg.err
			}
		} else {
			d.currentUser = msg.user
		}
		// Created-by-me rows need currentUser; assigned rows already came from JQL.
		if d.createdFetchDone && d.assignedFetchDone && len(d.myIssues) > 0 {
			d.categorizeIssues()
		}

	case assignedIssuesLoadedMsg:
		d.partialAssigned = msg.issues
		if msg.sprint != nil {
			d.activeSprint = msg.sprint
			d.siblingSprints = append([]api.Sprint(nil), msg.siblings...)
		}
		if msg.err != nil {
			d.err = msg.err
		}
		d.assignedFetchDone = true
		d.maybeMergeIssues()

	case reviewIssuesLoadedMsg:
		d.partialReview = msg.issues
		d.reviewFetchDone = true
		d.reviewLoading = false
		if msg.err == nil {
			d.reviewIssues = append([]api.Issue(nil), msg.issues...)
			d.saveToCache()
			d.refreshCombinedIssuesTable()
		}

	case createdIssuesLoadedMsg:
		d.partialCreated = msg.issues
		if msg.err != nil {
			d.err = msg.err
		}
		d.createdFetchDone = true
		d.maybeMergeIssues()

	case activeSprintLoadedMsg:
		if msg.err != nil {
			// Non-critical error - just log it, don't show error to user
			// (dashboard still works without sprint info)
		} else {
			d.activeSprint = msg.sprint
			d.siblingSprints = append([]api.Sprint(nil), msg.siblings...)
			if d.dataLoaded {
				d.saveToCache()
			}
		}
		// Always load assigned issues after sprint scope is known. Do not start this from
		// Init/cache — stale sprint IDs in cache caused empty assigned rows until manual refresh.
		resolveScope := msg.err != nil || d.activeSprint == nil
		return d, tea.Batch(d.loadAssignedIssues(resolveScope), d.loadReviewIssues(resolveScope))

	case messages.ScheduledRefreshMsg:
		// Scheduled refresh at the configured weekday refresh time - reload all data
		d.loading = true
		return d, tea.Batch(d.spinner.Tick, d.loadIssuesParallel())

	// Widget command messages - delegate to API then update widget
	case widgets.LoadSubtasksCmd:
		return d, CmdLoadSubtasks(d.apiClient, msg.ParentKey)

	case widgets.CreateSubtaskCmd:
		return d, CmdCreateSubtask(d.apiClient, d.subtasksModal, msg.ParentKey, msg.Summary)

	case widgets.AutocompleteSelectedMsg:
		if d.assignAutocomplete.IsVisible() == false && d.assignIssueKey != "" {
			// Forward selections from the subtasks modal.
			return d, d.subtasksModal.UpdateWithMsg(msg)
		}
		if d.assignIssueKey == "" {
			return d, d.subtasksModal.UpdateWithMsg(msg)
		}
		issueKey := d.assignIssueKey
		d.assignIssueKey = ""
		d.assignmentInProgress = true
		return d, func() tea.Msg {
			issue, err := d.apiClient.UpdateIssueAssignee(issueKey, msg.Username)
			return messages.IssueAssignedMsg{Issue: issue, Err: err}
		}

	case widgets.AutocompleteCancelledMsg:
		if d.assignIssueKey == "" {
			return d, d.subtasksModal.UpdateWithMsg(msg)
		}
		d.assignIssueKey = ""
		return d, nil

	case widgets.AssignSubtaskCmd:
		return d, CmdAssignSubtask(d.apiClient, d.subtasksModal, msg.IssueKey, msg.Assignee)

	case widgets.DeleteSubtaskCmd:
		return d, CmdDeleteSubtask(d.apiClient, d.subtasksModal, msg.IssueKey)

	case widgets.LoadTransitionsCmd:
		return d, CmdLoadTransitions(d.apiClient, msg.IssueKey)

	case widgets.TransitionIssueCmd:
		return d, CmdTransitionIssue(d.apiClient, d.subtasksModal, msg.IssueKey, msg.TransitionID)

	case widgets.LoadTransitionsForModalCmd:
		return d, CmdLoadTransitions(d.apiClient, msg.IssueKey)

	case widgets.TransitionIssueFromModalCmd:
		return d, CmdTransitionIssueFromModal(d.widgetEnv(), msg)

	case widgets.LoadResolveDefectMetadataCmd:
		return d, CmdLoadResolveDefectMetadata(d.apiClient, msg.IssueKey)

	case ResolveDefectVersionsLoadedMsg:
		return d, HandleResolveDefectVersionsLoaded(d.resolveDefectModal, d.notification, msg)

	case ResolveDefectResolutionsLoadedMsg:
		return d, HandleResolveDefectResolutionsLoaded(d.resolveDefectModal, d.notification, msg)

	case widgets.ResolveDefectFromModalCmd:
		return d, CmdResolveDefectFromModal(d.apiClient, d.resolveDefectModal, msg)

	case messages.SubtasksLoadedMsg:
		HandleSubtasksLoaded(d.subtasksModal, msg)

	case messages.SubtaskCreatedMsg:
		return d, HandleSubtaskCreated(d.subtasksModal, d.notification, msg)

	case messages.SubtaskAssignedMsg:
		return d, HandleSubtaskAssigned(d.subtasksModal, d.notification, msg, false)

	case messages.SubtaskDeletedMsg:
		return d, HandleSubtaskDeleted(d.subtasksModal, d.notification, msg)

	case messages.TransitionsLoadedMsg:
		// Forward to issue_detail if it's visible (issue_detail creates the LoadTransitionsForModalCmd)
		if d.showIssueDetail && d.issueDetail != nil {
			_, cmd := d.issueDetail.Update(msg)
			return d, cmd
		}

		if msg.Err == nil {
			HandleTransitionsLoaded(d.subtasksModal, d.transitionModal, msg)
		}

	case messages.IssueUpdatedMsg:
		// An issue was edited in the issue detail view — update it in all local
		// lists so the table reflects the change without a full reload.
		if msg.Issue != nil {
			d.updateIssueInLocalLists(msg.Issue)
			d.categorizeIssues()
		}

	case messages.IssueAssignedMsg:
		d.assignmentInProgress = false
		if msg.Err != nil {
			return d, d.notification.Show("Assign failed: "+msg.Err.Error(), widgets.NotificationError)
		}
		if msg.Issue != nil {
			d.updateIssueInLocalLists(msg.Issue)
			d.categorizeIssues()
			d.saveToCache()
			return d, d.notification.Show("Issue assigned successfully", widgets.NotificationSuccess)
		}
		return d, nil

	case messages.IssueFlaggedMsg:
		if msg.Err != nil {
			return d, d.notification.Show("Failed to update flag: "+msg.Err.Error(), widgets.NotificationError)
		}
		if msg.Issue != nil {
			d.updateIssueInLocalLists(msg.Issue)
			d.categorizeIssues()
			d.saveToCache()
			if msg.Issue.Flagged {
				return d, d.notification.Show("Issue flagged", widgets.NotificationSuccess)
			}
			return d, d.notification.Show("Issue unflagged", widgets.NotificationSuccess)
		}

	case messages.IssueTransitionedMsg:
		// A subtask transition uses the modal operation spinner. Stop it as soon
		// as the API result arrives, including failed transitions.
		d.subtasksModal.ClearOperationLoading()

		// Forward to issue_detail if it's visible
		if d.showIssueDetail && d.issueDetail != nil {
			_, cmd := d.issueDetail.Update(msg)
			return d, cmd
		}

		if msg.Err != nil {
			return d, d.notification.Show("Failed to transition issue: "+msg.Err.Error(), widgets.NotificationError)
		}
		if msg.Issue != nil {
			// Update in subtasks modal if open
			if d.subtasksModal.IsVisible() {
				d.subtasksModal.UpdateSubtask(msg.Issue)
			} else {
				for idx, issue := range d.myIssues {
					if issue.Key == msg.Issue.Key {
						d.myIssues[idx] = *msg.Issue
						break
					}
				}
				for idx, issue := range d.assignedSprintJQL {
					if issue.Key == msg.Issue.Key {
						d.assignedSprintJQL[idx] = *msg.Issue
						break
					}
				}
				d.categorizeIssues()
			}
			return d, d.notification.Show("Issue status updated", widgets.NotificationSuccess)
		}

	case messages.IssueResolvedMsg:
		cmd := HandleIssueResolved(d.resolveDefectModal, d.notification, msg, "Failed to transition issue")
		if msg.Err == nil && msg.Issue != nil {
			d.updateIssueInLocalLists(msg.Issue)
			d.categorizeIssues()
		}
		return d, cmd

	case messages.IssueClonedMsg:
		if msg.Err != nil {
			// Show error notification
			return d, d.notification.Show("Clone failed: "+msg.Err.Error(), widgets.NotificationError)
		}
		if msg.Issue != nil {
			d.myIssues = append(d.myIssues, *msg.Issue)
			// Keep JQL-assigned slice in sync when we can tell the clone is sprint-scoped work.
			if d.sprintAssignTrustsJQL && msg.Issue.Assignee != nil && d.currentUser != nil &&
				msg.Issue.IssueType.ShowInIssueTable() {
				isMine := msg.Issue.Assignee.Name == d.currentUser.Name ||
					msg.Issue.Assignee.Email == d.currentUser.Email ||
					msg.Issue.Assignee.Key == d.currentUser.Key
				if isMine && (msg.Issue.SprintID != "" || msg.Issue.SprintName != "") {
					d.assignedSprintJQL = append(d.assignedSprintJQL, *msg.Issue)
				}
			}
			d.categorizeIssues()

			return d, d.notification.Show(fmt.Sprintf("Issue cloned: %s", msg.Issue.Key), widgets.NotificationSuccess)
		}

	case widgets.NotificationMsg:
		if d.showIssueDetail && d.issueDetail != nil {
			_, cmd := d.issueDetail.Update(msg)
			return d, cmd
		}
		cmd := d.notification.Update(msg)
		return d, cmd

	case tea.MouseMsg:
		// Forward mouse events to unified issues table
		d.issuesTable.Update(msg)

	default:
		// Delegate to issue detail if showing
		if d.showIssueDetail && d.issueDetail != nil {
			_, cmd := d.issueDetail.Update(msg)
			return d, cmd
		}

		// Forward unhandled messages to subtasks modal if it's visible
		// This ensures autocomplete and spinner messages get routed properly
		if d.subtasksModal.IsVisible() {
			if cmd := d.subtasksModal.UpdateWithMsg(msg); cmd != nil {
				return d, cmd
			}
		}

		// Update assign autocomplete if visible (for team members loading)
		if d.assignAutocomplete.IsVisible() {
			cmd := d.assignAutocomplete.Update(msg)
			if cmd != nil {
				return d, cmd
			}
		}

		// Update spinner
		var cmd tea.Cmd
		d.spinner, cmd = d.spinner.Update(msg)
		return d, cmd
	}

	return d, nil
}

func (d *Dashboard) getMaxVisibleRows() int {
	// Top row (stats + banner), welcome line, table header, and borders.
	totalOverhead := 16
	availableHeight := d.height - totalOverhead

	if availableHeight < 5 {
		return 5 // Minimum visible rows
	}

	return availableHeight
}

func (d *Dashboard) categorizeIssues() {
	d.sprintIssues = []api.Issue{}
	d.createdByMe = []api.Issue{}

	// Use maps to track seen issues and prevent duplicates
	seenSprint := make(map[string]bool)
	seenCreated := make(map[string]bool)

	addSprintAssigned := func(issue api.Issue, trustJQLAssignee bool) {
		if seenSprint[issue.Key] {
			return
		}
		if !issue.IssueType.ShowInIssueTable() {
			return
		}
		if d.currentUser == nil || issue.Assignee == nil {
			return
		}
		isMyIssue := issue.Assignee.Name == d.currentUser.Name ||
			issue.Assignee.Email == d.currentUser.Email ||
			issue.Assignee.Key == d.currentUser.Key ||
			(issue.Assignee.DisplayName != "" && issue.Assignee.DisplayName == d.currentUser.DisplayName)
		if !isMyIssue {
			return
		}
		d.sprintIssues = append(d.sprintIssues, issue)
		seenSprint[issue.Key] = true
	}

	// Assigned sprint list: prefer the dedicated JQL result (correct even when sprint_name is empty).
	if d.sprintAssignTrustsJQL {
		for _, issue := range d.assignedSprintJQL {
			addSprintAssigned(issue, true)
		}
	} else {
		// Older cache / pre-split: only rows with parsed sprint metadata.
		for _, issue := range d.myIssues {
			if issue.SprintName == "" || !issue.IssueType.ShowInIssueTable() {
				continue
			}
			addSprintAssigned(issue, false)
		}
	}

	for _, issue := range d.myIssues {
		// The Created profile's JQL controls its time window and other filters.
		if d.currentUser != nil && issue.IssueType.ShowInIssueTable() {
			isMyReport := issue.Reporter.Name == d.currentUser.Name ||
				issue.Reporter.Email == d.currentUser.Email ||
				issue.Reporter.Key == d.currentUser.Key

			if isMyReport {
				// Don't add if it's already in sprint issues (avoid duplicates between views)
				if !seenSprint[issue.Key] && !seenCreated[issue.Key] {
					d.createdByMe = append(d.createdByMe, issue)
					seenCreated[issue.Key] = true
				}
			}
		}
	}

	// Refresh the combined issues table
	d.refreshCombinedIssuesTable()
}

func (d *Dashboard) widgetEnv() IssueWidgetEnv {
	return IssueWidgetEnv{
		Client:             d.apiClient,
		SubtasksModal:      d.subtasksModal,
		TransitionModal:    d.transitionModal,
		ResolveDefectModal: d.resolveDefectModal,
		Notification:       d.notification,
		Width:              d.width,
		SelectedIssue:      d.issuesTable.GetSelectedIssue,
	}
}

func (d *Dashboard) updateIssueInLocalLists(updated *api.Issue) {
	if updated == nil {
		return
	}
	key := updated.Key
	for idx, issue := range d.myIssues {
		if issue.Key == key {
			d.myIssues[idx] = *updated
			break
		}
	}
	for idx, issue := range d.assignedSprintJQL {
		if issue.Key == key {
			d.assignedSprintJQL[idx] = *updated
			break
		}
	}
	for id, issues := range d.profileIssues {
		for idx, issue := range issues {
			if issue.Key == key {
				d.profileIssues[id][idx] = *updated
				break
			}
		}
	}
}

// refreshCombinedIssuesTable rebuilds and displays the issues table
// Based on viewMode, shows either assigned or created issues
// This is called when data is loaded, when an issue is updated, or when view mode toggles
func (d *Dashboard) refreshCombinedIssuesTable() {
	profile, _ := d.dashboardProfile(d.viewMode)
	sectionLabel := profile.Name
	if sectionLabel == "" {
		sectionLabel = d.viewMode
	}

	var issues []api.Issue
	switch profile.Resolver {
	case "assigned_sprint":
		issues = d.sprintIssues
	case "created":
		issues = d.createdByMe
	case "code_review":
		issues = d.reviewIssues
	default:
		issues = d.profileIssues[d.viewMode]
	}

	combinedIssues := make([]widgets.DashboardIssue, 0, len(issues))
	for _, issue := range issues {
		if !d.issueMatchesFilters(issue) {
			continue
		}
		combinedIssues = append(combinedIssues, widgets.DashboardIssue{Issue: issue, Section: sectionLabel})
	}

	// Update the shared issue table for the selected dashboard profile.
	d.issuesTable.SetSectionLabel(sectionLabel)
	d.issuesTable.SetIssues(combinedIssues)
	d.issuesTable.SetActive(true)
}

func (d *Dashboard) View() string {
	if d.width == 0 {
		return "Loading..."
	}

	// Show issue detail view if active
	if d.showIssueDetail && d.issueDetail != nil {
		return d.issueDetail.View()
	}

	var content string

	// Show error if any (and we don't have cached data to show)
	if d.err != nil && !d.dataLoaded {
		content += styles.Error.Render(fmt.Sprintf("Error loading dashboard: %v", d.err)) + "\n"
		return content
	}
	if d.profileLoadError != nil {
		content += styles.Error.Render(fmt.Sprintf("Dashboard query error: %v", d.profileLoadError)) + "\n"
	}

	stats := d.renderStats()
	banner := widgets.RenderJiraTuiBanner(d.width)
	if d.width >= 100 {
		statsWidth := lipgloss.Width(stats)
		bannerWidth := d.width - statsWidth - 4
		if bannerWidth < 1 {
			bannerWidth = 1
		}
		bannerRight := lipgloss.NewStyle().Width(bannerWidth).Align(lipgloss.Center).Render(banner)
		content += lipgloss.JoinHorizontal(lipgloss.Center, stats, "  ", bannerRight) + "\n"
	} else {
		content += lipgloss.JoinVertical(lipgloss.Left, stats, banner) + "\n"
	}

	// User info
	if d.currentUser != nil {
		content += styles.Info.Render(fmt.Sprintf("Welcome, %s! (User: %s)", d.currentUser.DisplayName, d.currentUser.Name)) + "\n"
	}

	// Unified issues table
	mainContent := d.issuesTable.View()

	// Build base view; full keybindings live in the contextual help screen.
	baseView := content + mainContent

	// Show notification if active (at the top)
	if d.notification.IsVisible() {
		notificationView := d.notification.View()
		baseView = lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.Place(d.width, 1, lipgloss.Center, lipgloss.Top, notificationView),
			"",
			baseView,
		)
	}

	if d.assignAutocomplete.IsVisible() {
		return widgets.OverlayModal(d.assignAutocomplete.View(), baseView, d.width, d.height)
	}
	if d.dashboardSelector.IsVisible() {
		return widgets.OverlayModal(d.dashboardSelector.View(), baseView, d.width, d.height)
	}

	// Show filter modal if open
	if d.showFilterModal {
		modalView := d.renderFilterModal()
		return widgets.OverlayModal(modalView, baseView, d.width, d.height)
	}

	// Show transition modal if open
	if d.transitionModal.IsVisible() {
		modalView := d.transitionModal.View()
		return widgets.OverlayModal(modalView, baseView, d.width, d.height)
	}

	if d.resolveDefectModal.IsVisible() {
		modalView := d.resolveDefectModal.View()
		return widgets.OverlayModal(modalView, baseView, d.width, d.height)
	}

	// Show subtasks modal if open
	if d.subtasksModal.IsVisible() {
		modalView := d.subtasksModal.View()
		return widgets.OverlayModal(modalView, baseView, d.width, d.height)
	}

	return baseView
}

func (d *Dashboard) renderStats() string {
	profile, _ := d.dashboardProfile(d.viewMode)
	if profile.Resolver != "assigned_sprint" {
		return ""
	}

	sprintNames := make([]string, 0, 1+len(d.siblingSprints))
	if d.activeSprint != nil {
		sprintNames = append(sprintNames, d.activeSprint.Name)
	}
	for _, sibling := range d.siblingSprints {
		sprintNames = append(sprintNames, sibling.Name)
	}
	stats := countSprintAssignStats(d.sprintIssues, d.currentUser)

	return renderDashboardStatsPanel(d.width, sprintNames, stats)
}

// IsIssueDetailVisible reports whether the inline issue viewer has focus (for app-level key routing).
func (d *Dashboard) IsIssueDetailVisible() bool {
	return d.showIssueDetail && d.issueDetail != nil
}

// HasActiveModal returns true if any modal or overlay is currently open.
func (d *Dashboard) HasActiveModal() bool {
	return d.showFilterModal || d.transitionModal.IsVisible() ||
		d.resolveDefectModal.IsVisible() || d.subtasksModal.IsVisible() ||
		d.dashboardSelector.IsVisible() || d.showIssueDetail
}

// IsTabLoading reports whether the dashboard is loading or refreshing data.
func (d *Dashboard) IsTabLoading() bool {
	return d.loading
}

// TabSpinnerFrame returns the current spinner frame without its own styling so
// the tab style (including the active blue background) applies cleanly.
func (d *Dashboard) TabSpinnerFrame() string {
	old := d.spinner.Style
	d.spinner.Style = lipgloss.NewStyle()
	frame := d.spinner.View()
	d.spinner.Style = old
	return frame
}
