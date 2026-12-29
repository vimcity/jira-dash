package screens

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/notify"
	"github.com/vimcity/jira-dash/internal/sprintscope"
	"github.com/vimcity/jira-dash/internal/ui/keybindings"
	"github.com/vimcity/jira-dash/internal/ui/messages"
	"github.com/vimcity/jira-dash/internal/ui/screens/issue_detail"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

type userLoadedMsg struct {
	user *api.User
	err  error
}

type dashboardCacheLoadedMsg struct {
	cache dashboardCache
	err   error
}

type dashboardCacheSavedMsg struct{ err error }

type cachedDashboardProfile struct {
	JQL    string      `json:"jql"`
	Issues []api.Issue `json:"issues"`
}

type dashboardProfileLoadedMsg struct {
	id         string
	generation int
	issues     []api.Issue
	err        error
}

type dashboardAdhocLoadedMsg struct {
	generation int
	issues     []api.Issue
	err        error
}

type dashboardJQLSubmittedMsg struct {
	jql string
}

type dashboardJQLUsersLoadedMsg struct {
	members []api.TeamMember
	err     error
}

type dashboardQueryNameSubmittedMsg struct {
	name string
}

type dashboardSprintScopeLoadedMsg struct {
	sprints    []api.Sprint
	currentIDs []string
	err        error
}

type Dashboard struct {
	width             int
	height            int
	apiClient         *api.Client
	spinner           spinner.Model
	spinnerRunning    bool
	cacheSaveMu       sync.Mutex
	cacheSaveRevision atomic.Uint64

	// State
	dataLoaded  bool // Track if data has been loaded at least once
	err         error
	currentUser *api.User
	// Named dashboard views
	viewMode           string
	dashboardProfiles  []config.DashboardProfile
	profileIssues      map[string][]api.Issue
	profileLoading     map[string]bool
	profileFresh       map[string]bool
	profileGeneration  map[string]int
	adhocGeneration    int
	adhocLoading       bool
	dashboardSelector  *widgets.SelectorModal
	jqlHistoryDropdown *widgets.RecentQueryDropdown
	adhocViewName      string // Custom name for ad-hoc JQL view
	confirmDeleteView  bool
	deleteViewID       string
	jqlUsers           []api.TeamMember
	jqlUsersLoaded     bool
	jqlUsersLoading    bool
	profileLoadError   error
	resultsLimit       int
	jqlHistory         *widgets.SearchHistoryInput
	adhocJQL           string
	pendingViewJQL     string
	pendingViewID      string
	pendingViewAction  string
	jqlModal           *widgets.InputModal
	viewNameModal      *widgets.InputModal
	sprintScopeModal   *widgets.SprintSelectorModal
	sprintScopeIDs     []string
	sprintScope        []api.Sprint

	// Bubble-table for unified issue display
	issuesTable *widgets.BubbleDashboardTable

	// Subtasks modal widget
	subtasksModal *widgets.SubtasksModal
	inboxModal    *widgets.InboxModal
	inboxUnread   int   // unread inbox events, for the dashboard badge
	inboxLastRun  int64 // unix time of the last inbox refresh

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

	// Find modal (replaces old filter modal)
	findModal *widgets.FindModal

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
	s.Style = lipgloss.NewStyle().Foreground(styles.ColorLavender).Bold(true)

	profiles, profileErr := config.LoadDashboardProfiles()
	if len(profiles) == 0 {
		profiles = config.DefaultDashboardProfiles()
	}
	viewMode := "project-issues"
	for _, profile := range profiles {
		if profile.Enabled && profile.DefaultView {
			viewMode = profile.ID
			break
		}
	}
	viewExists := false
	for _, profile := range profiles {
		if profile.ID == viewMode && profile.Enabled {
			viewExists = true
			break
		}
	}
	if !viewExists {
		for _, profile := range profiles {
			if profile.Enabled {
				viewMode = profile.ID
				break
			}
		}
	}

	d := &Dashboard{
		apiClient:          client,
		spinner:            s,
		issuesTable:        widgets.NewBubbleDashboardTable(100, 20), // Will be resized on WindowSizeMsg
		subtasksModal:      widgets.NewSubtasksModalWithClient(client),
		inboxModal:         widgets.NewInboxModal(),
		transitionModal:    widgets.NewTransitionModalWithClient(client),
		resolveDefectModal: widgets.NewResolveDefectModal(),
		notification:       widgets.NewNotification(),
		sortColumn:         widgets.ColUpdated,
		sortDesc:           true,
		viewMode:           viewMode,
		dashboardProfiles:  profiles,
		profileIssues:      make(map[string][]api.Issue),
		profileLoading:     make(map[string]bool),
		profileFresh:       make(map[string]bool),
		profileGeneration:  make(map[string]int),
		resultsLimit:       150,
		jqlHistory:         widgets.NewSearchHistoryInput("dashboard-jql"),
		jqlHistoryDropdown: widgets.NewRecentQueryDropdown(),
		dashboardSelector: widgets.NewSelectorModal(widgets.SelectorConfig{
			Title:       "Saved Views",
			Icon:        "󰕮",
			ThemeAccent: func() lipgloss.Color { return styles.ColorBlue },
			Width:       64,
			Placeholder: "Search saved views...",
		}),
		profileLoadError: profileErr,
		sprintScopeModal: widgets.NewSprintSelectorModalWithClient(client, nil),
		findModal:        widgets.NewFindModal(),
	}
	// Inbox modal: opening an issue reuses the same detail view as the "v" key.
	// Comment events hand off the comment ID so the detail view can scroll to
	// and highlight the exact comment the user came from.
	d.inboxModal.OnOpen = func(key, eventID string) tea.Cmd {
		d.issueDetail = issue_detail.NewIssueDetailWithClient(d.apiClient)
		d.showIssueDetail = true
		d.issueDetail.Update(tea.WindowSizeMsg{Width: d.width, Height: d.height})
		if commentID := strings.TrimPrefix(eventID, "comment:"); commentID != eventID {
			return d.issueDetail.OpenIssueFocusedComment(key, commentID)
		}
		return d.issueDetail.LoadIssue(key)
	}
	d.inboxModal.OnRefresh = d.refreshInboxCmd
	d.inboxModal.OnInboxChanged = func(unread int) { d.inboxUnread = unread }
	d.jqlModal = widgets.NewInputModal(widgets.InputModalConfig{
		Title:            "JQL",
		ThemeAccent:      func() lipgloss.Color { return styles.ColorBlue },
		Width:            100,
		InputPlaceholder: "Enter a JQL query...",
		OnSubmit: func(jql string) tea.Cmd {
			return func() tea.Msg { return dashboardJQLSubmittedMsg{jql: jql} }
		},
	})
	d.viewNameModal = widgets.NewInputModal(widgets.InputModalConfig{
		Title:       "Name Saved View",
		ThemeAccent: func() lipgloss.Color { return styles.ColorBlue },
		Width:       60,
		InputLabel:  "View name",
		InputHint:   "e.g. PROJ-123",
		OnSubmit: func(name string) tea.Cmd {
			return func() tea.Msg { return dashboardQueryNameSubmittedMsg{name: name} }
		},
	})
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

func (d *Dashboard) dashboardProfileJQL(profile config.DashboardProfile) string {
	jql := profile.JQL
	if jql == "" {
		switch profile.Resolver {
		case "assigned_sprint":
			jql = "project = {{project}} AND assignee = currentUser() AND {{sprint_scope}} AND " + api.ExcludeSubtasksJQLClause + " ORDER BY updated DESC"
		case "created":
			jql = "project = {{project}} AND reporter = currentUser() AND " + api.ExcludeSubtasksJQLClause + " ORDER BY updated DESC"
		}
	}
	return config.ExpandDashboardJQLWithScope(jql, d.apiClient.JiraProjectKey, d.dashboardSprintClause())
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

func (d *Dashboard) pinnedDashboardProfiles() []config.DashboardProfile {
	profiles := make([]config.DashboardProfile, 0, 10)
	for _, profile := range d.dashboardProfiles {
		if profile.Enabled && profile.Pinned && len(profiles) < 10 {
			profiles = append(profiles, profile)
		}
	}
	return profiles
}

func dashboardSelectorWidth(terminalWidth int) int {
	width := terminalWidth - 8
	if width > 72 {
		return 72
	}
	if width < 40 {
		return 40
	}
	return width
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
	d.dashboardSelector.SetWidth(dashboardSelectorWidth(d.width))
	return d.dashboardSelector.Show("dashboard", items)
}

func (d *Dashboard) selectDashboard(id string) tea.Cmd {
	profile, ok := d.dashboardProfile(id)
	if !ok || !profile.Enabled {
		return nil
	}
	if d.viewMode != id {
		d.resultsLimit = 150
		if loadedCount := len(d.profileIssues[id]); loadedCount > d.resultsLimit {
			d.resultsLimit = loadedCount
		}
	}
	d.viewMode = id
	if d.profileLoading[id] {
		return nil
	}
	if _, loaded := d.profileIssues[id]; !loaded {
		d.profileLoading[id] = true
		d.profileLoadError = nil
		return tea.Batch(d.startSpinner(), d.loadDashboardProfile(profile))
	}
	d.refreshCombinedIssuesTable()
	return nil
}

func (d *Dashboard) cycleDashboard() tea.Cmd {
	return d.cycleDashboardBy(1)
}

func (d *Dashboard) cycleDashboardBy(direction int) tea.Cmd {
	profiles := d.enabledDashboardProfiles()
	if len(profiles) == 0 {
		return nil
	}
	current := -1
	for index, profile := range profiles {
		if profile.ID == d.viewMode {
			current = index
			break
		}
	}
	if current < 0 && direction < 0 {
		current = 0
	}
	next := (current + direction + len(profiles)) % len(profiles)
	return d.selectDashboard(profiles[next].ID)
}

func (d *Dashboard) dashboardSprintClause() string {
	if len(d.sprintScopeIDs) == 0 {
		return sprintscope.SprintInClause(nil)
	}
	return sprintscope.SprintInClause(d.sprintScopeIDs)
}

func (d *Dashboard) loadDashboardSprintScope() tea.Cmd {
	return func() tea.Msg {
		all, err := d.apiClient.ListSprints("")
		if err != nil {
			return dashboardSprintScopeLoadedMsg{err: err}
		}
		_, currentIDs, scopeErr := sprintscope.ResolveCurrentScope(d.apiClient)
		if scopeErr != nil {
			return dashboardSprintScopeLoadedMsg{err: scopeErr}
		}
		return dashboardSprintScopeLoadedMsg{sprints: sprintscope.NearbySprints(all, currentIDs), currentIDs: currentIDs}
	}
}

func (d *Dashboard) applyDashboardSprintScope(sprints []api.Sprint) tea.Cmd {
	d.sprintScope = append([]api.Sprint(nil), sprints...)
	d.sprintScopeIDs = make([]string, 0, len(sprints))
	for _, sprint := range sprints {
		d.sprintScopeIDs = append(d.sprintScopeIDs, sprint.ID)
	}
	for _, profile := range d.dashboardProfiles {
		if strings.Contains(profile.JQL, "{{sprint_scope}}") || profile.Resolver == "assigned_sprint" {
			delete(d.profileIssues, profile.ID)
			d.profileLoading[profile.ID] = false
		}
	}
	if d.viewMode == "adhoc" && strings.Contains(d.adhocJQL, "{{sprint_scope}}") {
		return d.reloadCurrentView()
	}
	profile, ok := d.dashboardProfile(d.viewMode)
	if !ok || (!strings.Contains(profile.JQL, "{{sprint_scope}}") && profile.Resolver != "assigned_sprint") {
		return nil
	}
	return d.selectDashboard(profile.ID)
}

func (d *Dashboard) loadDashboardProfile(profile config.DashboardProfile) tea.Cmd {
	jql := d.dashboardProfileJQL(profile)
	limit := d.resultsLimit
	d.profileGeneration[profile.ID]++
	generation := d.profileGeneration[profile.ID]
	return func() tea.Msg {
		issues, err := d.apiClient.SearchIssuesJQL(jql, limit)
		return dashboardProfileLoadedMsg{id: profile.ID, generation: generation, issues: issues, err: err}
	}
}

func (d *Dashboard) loadAdhocQuery() tea.Cmd {
	jql := config.ExpandDashboardJQLWithScope(d.adhocJQL, d.apiClient.JiraProjectKey, d.dashboardSprintClause())
	limit := d.resultsLimit
	d.adhocGeneration++
	generation := d.adhocGeneration
	return func() tea.Msg {
		issues, err := d.apiClient.SearchIssuesJQL(jql, limit)
		return dashboardAdhocLoadedMsg{generation: generation, issues: issues, err: err}
	}
}

func (d *Dashboard) reloadCurrentView() tea.Cmd {
	d.profileLoadError = nil
	if d.viewMode == "adhoc" {
		d.adhocLoading = true
		return tea.Batch(d.startSpinner(), d.loadAdhocQuery())
	}
	if profile, ok := d.dashboardProfile(d.viewMode); ok {
		d.profileLoading[profile.ID] = true
		return tea.Batch(d.startSpinner(), d.loadDashboardProfile(profile))
	}
	return nil
}

func (d *Dashboard) loadMoreResults() tea.Cmd {
	if d.viewMode == "adhoc" {
		d.resultsLimit += 100
		d.adhocLoading = true
		return tea.Batch(d.startSpinner(), d.loadAdhocQuery())
	}
	if profile, ok := d.dashboardProfile(d.viewMode); ok && !d.profileLoading[profile.ID] {
		d.resultsLimit += 100
		d.profileLoading[profile.ID] = true
		return tea.Batch(d.startSpinner(), d.loadDashboardProfile(profile))
	}
	return nil
}

func (d *Dashboard) submitAdhocQuery(jql string) tea.Cmd {
	d.adhocJQL = config.ExpandDashboardJQLWithScope(
		strings.TrimSpace(jql),
		d.apiClient.JiraProjectKey,
		d.dashboardSprintClause(),
	)
	if d.adhocJQL == "" {
		return nil
	}
	d.viewMode = "adhoc"
	d.resultsLimit = 150
	d.adhocLoading = true
	d.profileLoadError = nil
	d.jqlHistory.SetValue(d.adhocJQL)
	d.jqlHistory.HandleEnter()
	return tea.Batch(d.startSpinner(), d.loadAdhocQuery())
}

func dashboardViewSlug(name string) string {
	var slug strings.Builder
	lastHyphen := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			slug.WriteRune(r)
			lastHyphen = false
		} else if !lastHyphen && slug.Len() > 0 {
			slug.WriteByte('-')
			lastHyphen = true
		}
	}
	return strings.Trim(slug.String(), "-")
}

func (d *Dashboard) openJQLModal() tea.Cmd {
	value := ""
	if d.viewMode == "adhoc" {
		value = config.ExpandDashboardJQLWithScope(d.adhocJQL, d.apiClient.JiraProjectKey, d.dashboardSprintClause())
	}
	d.jqlModal.Show(value)
	d.updateJQLSuggestions()
	if d.jqlUsersLoaded || d.jqlUsersLoading {
		return nil
	}
	d.jqlUsersLoading = true
	return func() tea.Msg {
		members, err := d.apiClient.GetTeamMembers()
		return dashboardJQLUsersLoadedMsg{members: members, err: err}
	}
}

func (d *Dashboard) updateJQLSuggestions() []string {
	suggestions := dashboardJQLCompletionsWithUsers(d.jqlModal.Value(), d.jqlUsers)
	d.jqlModal.SetSuggestions(suggestions)
	return suggestions
}

func (d *Dashboard) openJQLHistoryDropdown() tea.Cmd {
	items := d.jqlHistory.GetRecentItems(100)
	if len(items) == 0 {
		return d.notification.Show("No recent queries", widgets.NotificationInfo)
	}
	queries := make([]string, 0, len(items))
	for index := len(items) - 1; index >= 0; index-- {
		queries = append(queries, config.ExpandDashboardJQLWithScope(
			items[index].Query,
			d.apiClient.JiraProjectKey,
			d.dashboardSprintClause(),
		))
	}
	d.jqlModal.SetSuggestions(nil)
	d.jqlHistoryDropdown.Open(queries)
	return nil
}

func (d *Dashboard) saveNamedView(name string) tea.Cmd {
	name = strings.TrimSpace(name)
	if name == "" {
		return d.notification.Show("View name cannot be empty", widgets.NotificationError)
	}
	if d.pendingViewAction == "rename-adhoc" {
		d.adhocViewName = name
		d.pendingViewAction = ""
		d.refreshCombinedIssuesTable()
		return d.notification.Show("JQL view renamed", widgets.NotificationSuccess)
	}

	if d.pendingViewAction == "rename" {
		originalName := ""
		for index := range d.dashboardProfiles {
			if d.dashboardProfiles[index].ID == d.pendingViewID {
				originalName = d.dashboardProfiles[index].Name
				d.dashboardProfiles[index].Name = name
			}
		}
		if err := config.SaveDashboardProfiles(d.dashboardProfiles); err != nil {
			for index := range d.dashboardProfiles {
				if d.dashboardProfiles[index].ID == d.pendingViewID {
					d.dashboardProfiles[index].Name = originalName
				}
			}
			return d.notification.Show("Failed to save dashboard views: "+err.Error(), widgets.NotificationError)
		}
		d.pendingViewAction = ""
		d.pendingViewID = ""
		d.refreshCombinedIssuesTable()
		return d.notification.Show("Dashboard view renamed", widgets.NotificationSuccess)
	}

	jql := strings.TrimSpace(d.pendingViewJQL)
	if jql == "" {
		return d.notification.Show("No JQL query to save", widgets.NotificationError)
	}
	id := dashboardViewSlug(name)
	if id == "" {
		return d.notification.Show("View name must contain a letter or number", widgets.NotificationError)
	}
	baseID := "saved-" + id
	id = baseID
	for suffix := 2; d.dashboardProfileExists(id); suffix++ {
		id = fmt.Sprintf("%s-%d", baseID, suffix)
	}
	pinned := len(d.pinnedDashboardProfiles()) < 10
	d.dashboardProfiles = append(d.dashboardProfiles, config.DashboardProfile{
		ID: id, Name: name, JQL: jql, Enabled: true, Pinned: pinned,
	})
	if err := config.SaveDashboardProfiles(d.dashboardProfiles); err != nil {
		d.dashboardProfiles = d.dashboardProfiles[:len(d.dashboardProfiles)-1]
		return d.notification.Show("Failed to save dashboard view: "+err.Error(), widgets.NotificationError)
	}
	d.pendingViewAction = ""
	d.pendingViewJQL = ""
	return tea.Batch(d.notification.Show("Dashboard view saved", widgets.NotificationSuccess), d.selectDashboard(id))
}

func (d *Dashboard) dashboardProfileExists(id string) bool {
	_, ok := d.dashboardProfile(id)
	return ok
}

func (d *Dashboard) toggleCurrentViewPin() tea.Cmd {
	if d.viewMode == "adhoc" {
		return d.notification.Show("Save this JQL as a view before pinning it", widgets.NotificationError)
	}
	profile, ok := d.dashboardProfile(d.viewMode)
	if !ok {
		return nil
	}
	pinnedCount := len(d.pinnedDashboardProfiles())
	if !profile.Pinned && pinnedCount >= 10 {
		return d.notification.Show("Maximum of 10 pinned views reached", widgets.NotificationError)
	}
	for index := range d.dashboardProfiles {
		if d.dashboardProfiles[index].ID == profile.ID {
			d.dashboardProfiles[index].Pinned = !profile.Pinned
		}
	}
	if err := config.SaveDashboardProfiles(d.dashboardProfiles); err != nil {
		for index := range d.dashboardProfiles {
			if d.dashboardProfiles[index].ID == profile.ID {
				d.dashboardProfiles[index].Pinned = profile.Pinned
			}
		}
		return d.notification.Show("Failed to update pinned views: "+err.Error(), widgets.NotificationError)
	}
	return d.notification.Show("Pinned views updated", widgets.NotificationSuccess)
}

func (d *Dashboard) requestDeleteSavedView() tea.Cmd {
	profile, ok := d.dashboardProfile(d.viewMode)
	if !ok {
		return d.notification.Show("Select a saved JQL view to delete", widgets.NotificationInfo)
	}
	if profile.ID == "project-issues" || profile.ID == "assigned-current-sprints" || profile.ID == "created-by-me" {
		return d.notification.Show("Default views cannot be deleted", widgets.NotificationInfo)
	}
	if strings.TrimSpace(profile.JQL) == "" {
		return d.notification.Show("Only saved JQL views can be deleted", widgets.NotificationInfo)
	}
	d.confirmDeleteView = true
	d.deleteViewID = profile.ID
	return nil
}

func (d *Dashboard) deleteCurrentSavedView() tea.Cmd {
	d.confirmDeleteView = false
	id := d.deleteViewID
	d.deleteViewID = ""
	oldProfiles := append([]config.DashboardProfile(nil), d.dashboardProfiles...)
	profiles := make([]config.DashboardProfile, 0, len(oldProfiles)-1)
	for _, profile := range oldProfiles {
		if profile.ID != id {
			profiles = append(profiles, profile)
		}
	}
	if len(profiles) == len(oldProfiles) {
		return d.notification.Show("Saved view no longer exists", widgets.NotificationError)
	}
	d.dashboardProfiles = profiles
	if err := config.SaveDashboardProfiles(profiles); err != nil {
		d.dashboardProfiles = oldProfiles
		return d.notification.Show("Failed to delete saved view: "+err.Error(), widgets.NotificationError)
	}
	delete(d.profileIssues, id)
	delete(d.profileLoading, id)
	if d.viewMode == id {
		fallback := ""
		for _, profile := range d.enabledDashboardProfiles() {
			if profile.ID == "project-issues" {
				fallback = profile.ID
				break
			}
		}
		if fallback == "" {
			profiles := d.enabledDashboardProfiles()
			if len(profiles) == 0 {
				d.viewMode = ""
				d.refreshCombinedIssuesTable()
				return d.notification.Show("Saved view deleted", widgets.NotificationSuccess)
			}
			fallback = profiles[0].ID
		}
		return tea.Batch(d.notification.Show("Saved view deleted", widgets.NotificationSuccess), d.selectDashboard(fallback))
	}
	return d.notification.Show("Saved view deleted", widgets.NotificationSuccess)
}

func (d *Dashboard) renameCurrentView() tea.Cmd {
	if d.viewMode == "adhoc" {
		d.pendingViewAction = "rename-adhoc"
		d.viewNameModal.SetTitle("Rename JQL View")
		d.viewNameModal.Show(d.adhocViewName)
		return nil
	}
	profile, ok := d.dashboardProfile(d.viewMode)
	if !ok {
		return nil
	}
	d.pendingViewAction = "rename"
	d.pendingViewID = profile.ID
	d.viewNameModal.SetTitle("Rename View")
	d.viewNameModal.Show(profile.Name)
	return nil
}

// OpenIssueByKey deep-links straight into an issue's detail view, mirroring
// the "v" key handler. Used by the jira-tui --open KEY entry point.
func (d *Dashboard) OpenIssueByKey(key string) tea.Cmd {
	d.issueDetail = issue_detail.NewIssueDetailWithClient(d.apiClient)
	d.showIssueDetail = true
	d.issueDetail.Update(tea.WindowSizeMsg{Width: d.width, Height: d.height})
	return d.issueDetail.LoadIssue(key)
}

type inboxRefreshedMsg struct {
	lastRun int64
	unread  int
	err     error
}

// refreshInboxCmd updates the notify cache in the background. The inbox has
// no daemon: opening the TUI (or pressing r inside the modal) is the trigger.
func (d *Dashboard) refreshInboxCmd() tea.Cmd {
	if notify.PersonalMachine() {
		return nil
	}
	return func() tea.Msg {
		lastRun, unread, err := notify.Refresh(d.apiClient)
		return inboxRefreshedMsg{lastRun: lastRun, unread: unread, err: err}
	}
}

func (d *Dashboard) Init() tea.Cmd {
	cmds := []tea.Cmd{d.loadCache(), d.loadUser(), d.refreshInboxCmd()}
	for _, profile := range d.enabledDashboardProfiles() {
		d.profileLoading[profile.ID] = true
		cmds = append(cmds, d.loadDashboardProfile(profile))
	}
	if d.hasPendingQueries() {
		cmds = append(cmds, d.startSpinner())
	}
	return tea.Batch(cmds...)
}

// Bump when the cached dashboard shape changes.
const dashboardCacheSchemaVersion = 12

// dashboardCache holds the last successful results for each saved query.
type dashboardCache struct {
	SchemaVersion int                               `json:"schema_version,omitempty"`
	JiraBaseURL   string                            `json:"jira_base_url"`
	ProjectKey    string                            `json:"project_key"`
	User          *api.User                         `json:"user"`
	Profiles      map[string]cachedDashboardProfile `json:"profiles,omitempty"`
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
	if cache.JiraBaseURL != d.apiClient.JiraBaseURL || cache.ProjectKey != d.apiClient.JiraProjectKey {
		return
	}

	if d.currentUser == nil {
		d.currentUser = cache.User
	}
	for id, cached := range cache.Profiles {
		if d.profileFresh[id] {
			continue
		}
		profile, ok := d.dashboardProfile(id)
		if !ok || !profile.Enabled || d.dashboardProfileJQL(profile) != cached.JQL {
			continue
		}
		d.profileIssues[id] = append([]api.Issue(nil), cached.Issues...)
		d.dataLoaded = true
	}
	d.refreshCombinedIssuesTable()
}

// saveToCache persists a snapshot outside the update loop for the next startup.
func (d *Dashboard) saveToCache() tea.Cmd {
	cache := dashboardCache{
		SchemaVersion: dashboardCacheSchemaVersion,
		JiraBaseURL:   d.apiClient.JiraBaseURL,
		ProjectKey:    d.apiClient.JiraProjectKey,
		User:          d.currentUser,
		Profiles:      make(map[string]cachedDashboardProfile),
	}
	for id, issues := range d.profileIssues {
		profile, ok := d.dashboardProfile(id)
		if !ok || len(issues) == 0 {
			continue
		}
		cache.Profiles[id] = cachedDashboardProfile{
			JQL:    d.dashboardProfileJQL(profile),
			Issues: append([]api.Issue(nil), issues...),
		}
	}
	revision := d.cacheSaveRevision.Add(1)
	return func() tea.Msg {
		d.cacheSaveMu.Lock()
		defer d.cacheSaveMu.Unlock()
		if revision != d.cacheSaveRevision.Load() {
			return dashboardCacheSavedMsg{}
		}
		return dashboardCacheSavedMsg{err: api.SaveCache("dashboard", cache)}
	}
}

func (d *Dashboard) loadUser() tea.Cmd {
	return func() tea.Msg {
		user, err := d.apiClient.GetCurrentUser()
		return userLoadedMsg{user: user, err: err}
	}
}

func (d *Dashboard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if d.showIssueDetail && d.issueDetail != nil {
		if cmd, handled := d.issueDetail.HandleSubtasksMessage(msg); handled {
			return d, cmd
		}
	}

	switch msg := msg.(type) {
	case dashboardCacheLoadedMsg:
		if msg.err == nil {
			d.applyCache(msg.cache)
		}
		return d, nil

	case dashboardCacheSavedMsg:
		return d, nil

	case inboxRefreshedMsg:
		if msg.err == nil {
			d.inboxLastRun = msg.lastRun
			d.inboxUnread = msg.unread
			if d.inboxModal.IsVisible() {
				d.inboxModal.Reload()
			}
		}
		return d, nil

	case dashboardProfileLoadedMsg:
		if msg.generation != d.profileGeneration[msg.id] {
			return d, nil
		}
		d.profileLoading[msg.id] = false
		if msg.id == d.viewMode {
			d.profileLoadError = msg.err
		}
		if msg.err == nil {
			d.profileIssues[msg.id] = append([]api.Issue(nil), msg.issues...)
			d.profileFresh[msg.id] = true
			d.dataLoaded = true
			d.refreshCombinedIssuesTable()
		}
		if !d.hasPendingQueries() {
			return d, d.saveToCache()
		}
		return d, nil

	case dashboardAdhocLoadedMsg:
		if msg.generation != d.adhocGeneration {
			return d, nil
		}
		d.adhocLoading = false
		if d.viewMode == "adhoc" {
			d.profileLoadError = msg.err
		}
		if msg.err == nil {
			d.profileIssues["adhoc"] = append([]api.Issue(nil), msg.issues...)
			d.dataLoaded = true
			d.refreshCombinedIssuesTable()
		}
		return d, nil

	case widgets.FetchIssueCmd:
		issue, err := d.apiClient.GetIssue(msg.IssueKey)
		if err != nil {
			return d, d.notification.Show("Could not find issue: "+err.Error(), widgets.NotificationError)
		}
		d.findModal.SetQuery("")
		d.adhocJQL = "key = " + msg.IssueKey
		d.viewMode = "adhoc"
		d.profileIssues["adhoc"] = []api.Issue{*issue}
		d.refreshCombinedIssuesTable()
		return d, nil

	case widgets.ApplyLocalFilterCmd:
		d.findModal.SetQuery(msg.Query)
		d.refreshCombinedIssuesTable()
		return d, nil

	case widgets.LiveFilterCmd:
		d.findModal.SetQuery(msg.Query)
		d.refreshCombinedIssuesTable()
		return d, nil

	case dashboardJQLUsersLoadedMsg:
		d.jqlUsersLoading = false
		if msg.err != nil {
			return d, d.notification.Show("Could not load JQL user suggestions: "+msg.err.Error(), widgets.NotificationError)
		}
		d.jqlUsersLoaded = true
		d.jqlUsers = msg.members
		if d.jqlModal.IsVisible() {
			d.updateJQLSuggestions()
		}
		return d, nil

	case dashboardJQLSubmittedMsg:
		d.jqlModal.Hide()
		return d, d.submitAdhocQuery(msg.jql)

	case dashboardQueryNameSubmittedMsg:
		d.viewNameModal.Hide()
		return d, d.saveNamedView(msg.name)

	case dashboardSprintScopeLoadedMsg:
		if msg.err != nil {
			d.sprintScopeModal.ShowError(msg.err.Error())
			return d, nil
		}
		selectedIDs := d.sprintScopeIDs
		if len(selectedIDs) == 0 {
			selectedIDs = msg.currentIDs
		}
		d.sprintScopeModal.ShowMulti(msg.sprints, selectedIDs)
		return d, nil

	case widgets.SelectSprintsCmd:
		d.sprintScopeModal.Hide()
		return d, d.applyDashboardSprintScope(msg.Sprints)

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
		d.dashboardSelector.SetWidth(dashboardSelectorWidth(msg.Width))
		d.sprintScopeModal.SetWidth(msg.Width)
		d.jqlModal.SetScreenSize(msg.Width, msg.Height)
		d.viewNameModal.SetScreenSize(msg.Width, msg.Height)
		d.inboxModal.SetSize(msg.Width, msg.Height)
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
		if d.sprintScopeModal.IsVisible() {
			return d, d.sprintScopeModal.Update(msg)
		}
		if d.jqlHistoryDropdown.IsOpen() {
			query, selected, cmd := d.jqlHistoryDropdown.Update(msg)
			if selected {
				d.jqlModal.SetValue(query)
				d.updateJQLSuggestions()
			} else if !d.jqlHistoryDropdown.IsOpen() {
				d.updateJQLSuggestions()
			}
			return d, cmd
		}

		if d.jqlModal.IsVisible() {
			switch msg.String() {
			case "ctrl+up":
				return d, d.openJQLHistoryDropdown()
			case "tab":
				if suggestions := d.updateJQLSuggestions(); len(suggestions) > 0 {
					d.jqlModal.SetValue(completeDashboardJQL(d.jqlModal.Value(), suggestions[0]))
					d.updateJQLSuggestions()
					return d, nil
				}
			}
			cmd := d.jqlModal.Update(msg)
			d.updateJQLSuggestions()
			return d, cmd
		}
		if d.viewNameModal.IsVisible() {
			return d, d.viewNameModal.Update(msg)
		}

		// Route text-editing keys to Find; let dashboard actions pass through.
		if d.findModal.IsVisible() && d.findModal.HandlesKey(msg) {
			var cmd tea.Cmd
			d.findModal, cmd = d.findModal.Update(msg)
			return d, cmd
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

		// Handle notification inbox modal input
		if d.inboxModal.IsVisible() {
			return d, d.inboxModal.Update(msg)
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

		if d.confirmDeleteView {
			switch msg.String() {
			case "y", "enter":
				return d, d.deleteCurrentSavedView()
			case "n", "esc":
				d.confirmDeleteView = false
				d.deleteViewID = ""
			}
			return d, nil
		}

		bindings := keybindings.Current()
		if keybindings.Is(msg.String(), bindings.DeleteView) {
			return d, d.requestDeleteSavedView()
		}
		if keybindings.Is(msg.String(), bindings.ChooseSprintScope) {
			d.sprintScopeModal.ShowLoading("")
			return d, d.loadDashboardSprintScope()
		}
		if keybindings.Is(msg.String(), bindings.SearchViews) {
			return d, d.openDashboardSelector()
		}

		if keybindings.Is(msg.String(), bindings.JQL) {
			return d, d.openJQLModal()
		}
		if keybindings.Is(msg.String(), bindings.NextView) {
			return d, d.cycleDashboard()
		}
		if keybindings.Is(msg.String(), bindings.ToggleTab) {
			return d, d.cycleDashboard()
		}
		if msg.String() == "shift+tab" {
			return d, d.cycleDashboardBy(-1)
		}
		if keybindings.Is(msg.String(), bindings.ReverseSort) {
			d.issuesTable.ToggleSort(d.sortColumn)
			return d, nil
		}
		if keybindings.Is(msg.String(), bindings.Refresh) {
			return d, d.reloadCurrentView()
		}
		if keybindings.Is(msg.String(), bindings.LoadMore) {
			return d, d.loadMoreResults()
		}
		if keybindings.Is(msg.String(), bindings.Filter) {
			return d, d.findModal.Show()
		}
		if keybindings.Is(msg.String(), bindings.ClearFilters) {
			d.findModal.SetQuery("")
			d.refreshCombinedIssuesTable()
			return d, nil
		}
		if keybindings.Is(msg.String(), bindings.SaveView) {
			if d.viewMode == "adhoc" {
				d.pendingViewJQL = d.adhocJQL
				d.pendingViewAction = "save"
				d.viewNameModal.SetTitle("Save JQL as View")
				d.viewNameModal.Show("")
				return d, nil
			}
			// On a saved view: show its JQL query in the JQL modal
			if profile, ok := d.dashboardProfile(d.viewMode); ok {
				jql := d.dashboardProfileJQL(profile)
				d.jqlModal.SetValue(jql)
				d.updateJQLSuggestions()
				d.jqlModal.Show(jql)
				return d, nil
			}
		}
		if keybindings.Is(msg.String(), bindings.RenameView) {
			return d, d.renameCurrentView()
		}
		if keybindings.Is(msg.String(), bindings.TogglePin) {
			return d, d.toggleCurrentViewPin()
		}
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

		case "i":
			// Open the activity inbox (work-laptop feature)
			if notify.PersonalMachine() {
				return d, nil
			}
			d.inboxModal.SetSize(d.width, d.height)
			d.inboxModal.Show()
			return d, nil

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

		case "m":
			// Open status change modal for current issue
			issue := d.issuesTable.GetSelectedIssue()
			if issue != nil {
				d.transitionModal.SetWidth(d.width)
				return d, d.transitionModal.Show(issue.Key)
			}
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

	case messages.ScheduledRefreshMsg:
		if d.viewMode == "adhoc" {
			d.adhocLoading = true
			return d, tea.Batch(d.startSpinner(), d.loadAdhocQuery())
		}
		if profile, ok := d.dashboardProfile(d.viewMode); ok {
			d.profileLoading[profile.ID] = true
			return d, tea.Batch(d.startSpinner(), d.loadDashboardProfile(profile))
		}

	// Widget command messages - delegate to API then update widget
	case widgets.LoadSubtasksCmd:
		return d, CmdLoadSubtasks(d.apiClient, msg.ParentKey)

	case widgets.CreateSubtaskCmd:
		return d, CmdCreateSubtask(d.apiClient, d.subtasksModal, msg.ParentKey, msg.Summary)

	case widgets.AutocompleteSelectedMsg:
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
		if msg.Issue != nil {
			d.updateIssueInLocalLists(msg.Issue)
			d.refreshCombinedIssuesTable()
		}

	case messages.IssueAssignedMsg:
		d.assignmentInProgress = false
		if msg.Err != nil {
			return d, d.notification.Show("Assign failed: "+msg.Err.Error(), widgets.NotificationError)
		}
		if msg.Issue != nil {
			d.updateIssueInLocalLists(msg.Issue)
			d.refreshCombinedIssuesTable()
			return d, tea.Batch(d.saveToCache(), d.notification.Show("Issue assigned successfully", widgets.NotificationSuccess))
		}
		return d, nil

	case messages.IssueFlaggedMsg:
		if msg.Err != nil {
			return d, d.notification.Show("Failed to update flag: "+msg.Err.Error(), widgets.NotificationError)
		}
		if msg.Issue != nil {
			d.updateIssueInLocalLists(msg.Issue)
			d.refreshCombinedIssuesTable()
			cacheCmd := d.saveToCache()
			if msg.Issue.Flagged {
				return d, tea.Batch(cacheCmd, d.notification.Show("Issue flagged", widgets.NotificationSuccess))
			}
			return d, tea.Batch(cacheCmd, d.notification.Show("Issue unflagged", widgets.NotificationSuccess))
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
				d.updateIssueInLocalLists(msg.Issue)
				d.refreshCombinedIssuesTable()
			}
			return d, d.notification.Show("Issue status updated", widgets.NotificationSuccess)
		}

	case messages.IssueResolvedMsg:
		cmd := HandleIssueResolved(d.resolveDefectModal, d.notification, msg, "Failed to transition issue")
		if msg.Err == nil && msg.Issue != nil {
			d.updateIssueInLocalLists(msg.Issue)
			d.refreshCombinedIssuesTable()
		}
		return d, cmd

	case messages.IssueClonedMsg:
		if msg.Err != nil {
			// Show error notification
			return d, d.notification.Show("Clone failed: "+msg.Err.Error(), widgets.NotificationError)
		}
		if msg.Issue != nil {
			return d, tea.Batch(
				d.notification.Show(fmt.Sprintf("Issue cloned: %s", msg.Issue.Key), widgets.NotificationSuccess),
				d.reloadCurrentView(),
			)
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

		if _, isTick := msg.(spinner.TickMsg); !isTick {
			return d, nil
		}
		if !d.hasPendingQueries() {
			d.spinnerRunning = false
			return d, nil
		}
		var cmd tea.Cmd
		d.spinner, cmd = d.spinner.Update(msg)
		return d, cmd
	}

	return d, nil
}

func (d *Dashboard) getMaxVisibleRows() int {
	// Reserve space for the ASCII banner, tabs, table chrome, and footer hints.
	totalOverhead := 17
	availableHeight := d.height - totalOverhead

	if availableHeight < 5 {
		return 5 // Minimum visible rows
	}

	return availableHeight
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
	for id, issues := range d.profileIssues {
		for idx, issue := range issues {
			if issue.Key == key {
				d.profileIssues[id][idx] = *updated
				break
			}
		}
	}
}

// refreshCombinedIssuesTable rebuilds the shared table from the active JQL result.
func (d *Dashboard) visibleQueryIssues() []api.Issue {
	issues := d.profileIssues[d.viewMode]
	visible := make([]api.Issue, 0, len(issues))
	for _, issue := range issues {
		if d.issueMatchesFilters(issue) {
			visible = append(visible, issue)
		}
	}
	return visible
}

// issueMatchesFilters returns true when an issue passes the active find filter.
func (d *Dashboard) issueMatchesFilters(issue api.Issue) bool {
	return widgets.IssueMatchesFind(issue, d.findModal.Query())
}

func (d *Dashboard) refreshCombinedIssuesTable() {
	issues := d.visibleQueryIssues()
	combinedIssues := make([]widgets.DashboardIssue, 0, len(issues))
	for _, issue := range issues {
		combinedIssues = append(combinedIssues, widgets.DashboardIssue{Issue: issue})
	}

	// Update the shared issue table for the selected dashboard profile.
	d.issuesTable.SetIssues(combinedIssues)
	d.issuesTable.SetFindActive(d.findModal.Query() != "")
	d.issuesTable.SetActive(true)
}

func dashboardTabProfiles(profiles []config.DashboardProfile) []config.DashboardProfile {
	tabs := make([]config.DashboardProfile, 0, len(profiles))
	for _, profile := range profiles {
		if profile.Enabled {
			tabs = append(tabs, profile)
		}
	}
	return tabs
}

func renderDashboardTabs(profiles []config.DashboardProfile, viewMode, adhocName string, width int) string {
	return renderDashboardTabsWithSpinner(profiles, viewMode, adhocName, width, "")
}

func renderDashboardTabsWithSpinner(profiles []config.DashboardProfile, viewMode, adhocName string, width int, spinnerFrame string) string {
	type tab struct {
		label string
		style lipgloss.Style
	}

	tabs := make([]tab, 0, len(profiles)+1)
	for _, profile := range profiles {
		style := styles.InactiveTab
		label := profile.Name
		if profile.ID == viewMode {
			style = styles.ActiveTab
			if spinnerFrame != "" {
				label = spinnerFrame + " " + label
			}
		}
		tabs = append(tabs, tab{label: label, style: style})
	}
	if viewMode == "adhoc" {
		if adhocName == "" {
			adhocName = "Ad hoc JQL"
		}
		tabs = append(tabs, tab{label: adhocName, style: styles.AdhocTab})
	}
	if len(tabs) == 0 || width <= 0 {
		return ""
	}

	labelWidth := (width - 3*len(tabs)) / len(tabs)
	if labelWidth < 1 {
		labelWidth = 1
	}
	rendered := make([]string, 0, len(tabs))
	for _, item := range tabs {
		label := ansi.Truncate(item.label, labelWidth, "…")
		rendered = append(rendered, item.style.Render(label))
	}
	return ansi.Truncate(lipgloss.JoinHorizontal(lipgloss.Top, rendered...), width, "")
}

// inboxBadgeLine renders the top-right inbox summary: unread count plus how
// stale the cache is, so "do I need to look?" is answered without opening
// anything.
func (d *Dashboard) inboxBadgeLine(width int) string {
	if d.inboxLastRun == 0 {
		return ""
	}
	age := notify.RelativeAge(time.Unix(d.inboxLastRun, 0), time.Now())
	line := "inbox checked " + age
	if d.inboxUnread > 0 {
		line = fmt.Sprintf("%d unread (i) · checked %s", d.inboxUnread, age)
	}
	return ansi.Truncate(line, width, "…")
}

func (d *Dashboard) View() string {
	d.spinner.Style = lipgloss.NewStyle().Foreground(styles.ColorLavender).Bold(true)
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

	banner := widgets.RenderJiraDashBanner(d.width)
	if banner != "" {
		bannerHeight := lipgloss.Height(banner)
		welcome := strings.TrimSpace(d.currentUserName())
		if welcome != "" {
			welcome = "Welcome, " + welcome
		}
		bannerWidth := lipgloss.Width(banner)
		rightWidth := d.width - bannerWidth
		if rightWidth > 0 {
			rightLines := []string{}
			if welcome != "" {
				rightLines = append(rightLines, ansi.Truncate(welcome, rightWidth, "…"))
			}
			if line := d.inboxBadgeLine(rightWidth); line != "" {
				rightLines = append(rightLines, line)
			}
			for len(rightLines) < bannerHeight {
				rightLines = append(rightLines, "")
			}
			right := lipgloss.NewStyle().Width(rightWidth).Align(lipgloss.Right, lipgloss.Top).Foreground(styles.ColorMauve).
				Render(strings.Join(rightLines, "\n"))
			banner = lipgloss.JoinHorizontal(lipgloss.Top, banner, right)
		}
		content += "\n" + lipgloss.Place(d.width, bannerHeight, lipgloss.Left, lipgloss.Top, banner) + "\n"
	}

	tabs := dashboardTabProfiles(d.enabledDashboardProfiles())
	spinnerFrame := ""
	if d.isCurrentViewLoading() {
		spinnerFrame = ansi.Strip(d.spinner.View())
	}
	if tabBar := renderDashboardTabsWithSpinner(tabs, d.viewMode, d.adhocViewName, d.width, spinnerFrame); tabBar != "" {
		content += tabBar + "\n"
	}

	// Unified issues table
	mainContent := d.issuesTable.View()

	// Build base view; full keybindings live in the contextual help screen.
	baseView := content + mainContent
	if d.viewMode == "adhoc" {
		baseView += "\n" + widgets.RenderModalHints([]widgets.ModalHint{
			{Key: "L", Description: "Save as view"},
			{Key: "M", Description: "Rename"},
		})
	}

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

	if d.jqlModal.IsVisible() {
		d.jqlModal.SetAccessoryContent(d.jqlHistoryDropdown.View(d.jqlModal.ContentWidth()))
		return d.jqlModal.Overlay(baseView)
	}
	if d.viewNameModal.IsVisible() {
		return d.viewNameModal.Overlay(baseView)
	}
	if d.confirmDeleteView {
		return widgets.OverlayModal(widgets.RenderConfirmationDialog("Delete saved view? This cannot be undone.", 54), baseView, d.width, d.height)
	}
	if d.sprintScopeModal.IsVisible() {
		return widgets.OverlayModal(d.sprintScopeModal.View(), baseView, d.width, d.height)
	}

	// Show find modal if open
	if d.findModal.IsVisible() {
		modalView := d.findModal.View()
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

	// Show notification inbox modal if open
	if d.inboxModal.IsVisible() {
		modalView := d.inboxModal.View()
		return widgets.OverlayModal(modalView, baseView, d.width, d.height)
	}

	return baseView
}

func (d *Dashboard) renderStats() string {
	profile, _ := d.dashboardProfile(d.viewMode)
	name := profile.Name
	if d.viewMode == "adhoc" {
		if d.adhocViewName != "" {
			name = d.adhocViewName
		} else {
			name = "Ad hoc JQL"
		}
	}
	return renderDashboardStatsPanel(name, d.visibleQueryIssues())
}

// WelcomeName returns the current user's display name for the application header.
func (d *Dashboard) WelcomeName() string {
	return d.currentUserName()
}

func (d *Dashboard) currentUserName() string {
	if d.currentUser == nil {
		return ""
	}
	return strings.TrimSpace(d.currentUser.DisplayName)
}

// IsIssueDetailVisible reports whether the inline issue viewer has focus (for app-level key routing).
func (d *Dashboard) IsIssueDetailVisible() bool {
	return d.showIssueDetail && d.issueDetail != nil
}

// HasActiveModal returns true if any modal or overlay is currently open.
func (d *Dashboard) HasActiveModal() bool {
	return d.findModal.IsVisible() || d.transitionModal.IsVisible() ||
		d.resolveDefectModal.IsVisible() || d.subtasksModal.IsVisible() ||
		d.dashboardSelector.IsVisible() || d.sprintScopeModal.IsVisible() ||
		d.jqlModal.IsVisible() || d.viewNameModal.IsVisible() || d.showIssueDetail
}

// IsTabLoading reports whether the dashboard is loading or refreshing data.
func (d *Dashboard) IsTabLoading() bool {
	return d.isCurrentViewLoading()
}

func (d *Dashboard) startSpinner() tea.Cmd {
	if d.spinnerRunning {
		return nil
	}
	d.spinnerRunning = true
	return d.spinner.Tick
}

func (d *Dashboard) hasPendingQueries() bool {
	if d.adhocLoading {
		return true
	}
	for _, loading := range d.profileLoading {
		if loading {
			return true
		}
	}
	return false
}

func (d *Dashboard) isCurrentViewLoading() bool {
	if d.viewMode == "adhoc" {
		return d.adhocLoading
	}
	return d.profileLoading[d.viewMode]
}

// TabSpinnerFrame returns the current spinner frame without its own styling so
// the tab style (including the active blue background) applies cleanly.
func (d *Dashboard) TabSpinnerFrame() string {
	return ansi.Strip(d.spinner.View())
}

// CanOpenThemePicker limits theme shortcuts to the plain dashboard. Editors,
// nested overlays and the issue viewer keep ownership of their keymaps.
func (d *Dashboard) CanOpenThemePicker() bool {
	return !d.HasActiveModal() && !d.inboxModal.IsVisible() &&
		!d.assignAutocomplete.IsVisible() && !d.jqlHistoryDropdown.IsOpen() && !d.confirmDeleteView
}
