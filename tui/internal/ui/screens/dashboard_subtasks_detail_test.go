package screens

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/ui/messages"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

func newDashboardSubtasksFixture(t *testing.T) (*Dashboard, <-chan string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	t.Setenv("JIRA_TUI_DASHBOARDS_FILE", filepath.Join(home, "dashboards.json"))
	profile := config.DashboardProfile{ID: "local", Name: "Local saved view", JQL: "project = LOCAL", Enabled: true, DefaultView: true}
	if err := config.SaveDashboardProfiles([]config.DashboardProfile{profile}); err != nil {
		t.Fatal(err)
	}
	parent := api.Issue{Key: "LOCAL-1", Summary: "Synthetic parent", IssueType: api.IssueType{Name: "Task"}, Status: api.Status{Name: "Open"}}
	child := api.Issue{Key: "LOCAL-2", ParentKey: parent.Key, Summary: "Seeded child", IssueType: api.IssueType{Name: "Sub-task"}, Status: api.Status{Name: "Open"}}
	mutations := make(chan string, 10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var response any
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/issues/":
			if r.URL.Query().Get("jql") != profile.JQL {
				t.Errorf("saved-view JQL = %q", r.URL.Query().Get("jql"))
			}
			response = []api.Issue{parent}
		case r.Method == http.MethodGet && r.URL.Path == "/api/issues/LOCAL-1":
			response = parent
		case r.Method == http.MethodGet && r.URL.Path == "/api/issues/LOCAL-1/comments":
			response = []api.Comment{}
		case r.Method == http.MethodGet && r.URL.Path == "/api/issues/LOCAL-1/links":
			response = []api.IssueLink{}
		case r.Method == http.MethodGet && r.URL.Path == "/api/issues/LOCAL-1/subtasks":
			response = []api.Issue{child}
		case r.Method == http.MethodGet && r.URL.Path == "/api/team/members":
			response = []api.TeamMember{{Username: "alex", DisplayName: "Alex Chen"}, {Username: "morgan", DisplayName: "Morgan Bell"}}
		case (r.Method == http.MethodPut && r.URL.Path == "/api/issues/LOCAL-2") ||
			(r.Method == http.MethodPost && r.URL.Path == "/api/issues/LOCAL-1/subtasks"):
			var payload struct {
				Summary  string `json:"summary"`
				Assignee string `json:"assignee"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("decode subtask mutation: %v", err)
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			updated := child
			if payload.Assignee != "" {
				mutations <- r.Method + " " + r.URL.Path + " " + payload.Assignee
				updated.Assignee = &api.User{Name: payload.Assignee, DisplayName: "Morgan Bell"}
			} else {
				mutations <- r.Method + " " + r.URL.Path + " " + payload.Summary
				updated.Summary = payload.Summary
			}
			if r.Method == http.MethodPost {
				updated.Key = "LOCAL-3"
			}
			response = updated
		default:
			t.Errorf("unexpected local API request: %s %s", r.Method, r.URL)
			http.NotFound(w, r)
			return
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("encode local API response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	d := NewDashboardWithClient(api.NewClient(server.URL))
	d.Update(tea.WindowSizeMsg{Width: 130, Height: 45})
	runDashboardSubtasksCommands(t, d, d.selectDashboard(profile.ID))
	if issue := d.issuesTable.GetSelectedIssue(); issue == nil || issue.Key != parent.Key {
		t.Fatalf("saved view selection = %#v, want synthetic parent", issue)
	}
	return d, mutations
}

// Execute the real asynchronous command/result chain, stopping animation timers
// rather than scheduling their endless follow-up ticks.
func runDashboardSubtasksCommands(t *testing.T, d *Dashboard, cmd tea.Cmd) {
	t.Helper()
	queue := []tea.Cmd{cmd}
	for steps := 0; len(queue) > 0; steps++ {
		if steps > 100 {
			t.Fatal("subtask command chain did not settle")
		}
		cmd, queue = queue[0], queue[1:]
		if cmd == nil {
			continue
		}
		msg := cmd()
		switch msg := msg.(type) {
		case nil, spinner.TickMsg, cursor.BlinkMsg:
			continue
		case tea.BatchMsg:
			queue = append(queue, msg...)
			continue
		case messages.SubtasksLoadedMsg:
			if msg.Err != nil {
				t.Fatal(msg.Err)
			}
		case messages.SubtaskCreatedMsg:
			if msg.Err != nil {
				t.Fatal(msg.Err)
			}
		case messages.SubtaskRenamedMsg:
			if msg.Err != nil {
				t.Fatal(msg.Err)
			}
		}
		_, next := d.Update(msg)
		queue = append(queue, next)
	}
}

func dashboardSubtasksKey(t *testing.T, d *Dashboard, key tea.KeyMsg) {
	t.Helper()
	_, cmd := d.Update(key)
	runDashboardSubtasksCommands(t, d, cmd)
}

func dashboardSubtasksText(t *testing.T, d *Dashboard, text string) {
	t.Helper()
	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)})
}

func requireDashboardSubtasksView(t *testing.T, view string, present, absent []string) {
	t.Helper()
	view = ansi.Strip(view)
	for _, text := range present {
		if !strings.Contains(view, text) {
			t.Fatalf("visible subtasks missing %q:\n%s", text, view)
		}
	}
	for _, text := range absent {
		if strings.Contains(view, text) {
			t.Fatalf("visible subtasks unexpectedly contains %q:\n%s", text, view)
		}
	}
}

func TestDashboardSubtasksDetailLoadsRenamesAndCreatesInVisibleModal(t *testing.T) {
	d, mutations := newDashboardSubtasksFixture(t)
	dashboardSubtasksText(t, d, "v")
	if !d.showIssueDetail || d.issueDetail == nil {
		t.Fatal("v did not open issue detail")
	}
	// Leave Show's LoadSubtasksCmd pending long enough to observe the real
	// loading state, then send every command/result back through Dashboard.
	_, load := d.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
	if !d.issueDetail.HasSubtasksModal() || d.subtasksModal.IsVisible() {
		t.Fatal("s should open only the detail-owned modal")
	}
	d.Update(messages.SubtasksLoadedMsg{ParentKey: "OTHER-1", Subtasks: []api.Issue{{Key: "OTHER-2"}}})
	requireDashboardSubtasksView(t, d.View(), []string{"Subtasks for LOCAL-1", "Loading subtasks..."}, []string{"OTHER-2"})
	runDashboardSubtasksCommands(t, d, load)
	requireDashboardSubtasksView(t, d.View(), []string{"LOCAL-2", "Seeded child"}, []string{"Loading subtasks..."})

	dashboardSubtasksText(t, d, "r")
	requireDashboardSubtasksView(t, d.View(), []string{"Rename subtask:"}, nil)
	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyCtrlA})
	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyCtrlK})
	dashboardSubtasksText(t, d, "Renamed child")
	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyEnter})
	select {
	case got := <-mutations:
		if got != "PUT /api/issues/LOCAL-2 Renamed child" {
			t.Fatalf("rename request = %q", got)
		}
	default:
		t.Fatal("rename did not send PUT")
	}
	requireDashboardSubtasksView(t, d.View(), []string{"LOCAL-2", "Renamed child"}, []string{"Seeded child", "Rename subtask:"})

	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyDown})
	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyEnter})
	dashboardSubtasksText(t, d, "Created child")
	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyEnter})
	select {
	case got := <-mutations:
		if got != "POST /api/issues/LOCAL-1/subtasks Created child" {
			t.Fatalf("create request = %q", got)
		}
	default:
		t.Fatal("create did not send POST")
	}
	requireDashboardSubtasksView(t, d.View(), []string{"LOCAL-2", "Renamed child", "LOCAL-3", "Created child"}, []string{"Loading subtasks..."})
}

func TestDashboardSubtasksDetailAssignsViaAutocomplete(t *testing.T) {
	d, mutations := newDashboardSubtasksFixture(t)
	dashboardSubtasksText(t, d, "v")
	dashboardSubtasksText(t, d, "s")
	dashboardSubtasksText(t, d, "a")
	requireDashboardSubtasksView(t, d.View(), []string{"Alex Chen", "Morgan Bell"}, []string{"Loading team members"})
	dashboardSubtasksText(t, d, "morg")
	requireDashboardSubtasksView(t, d.View(), []string{"Morgan Bell"}, []string{"Alex Chen"})
	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyTab})
	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyEnter})
	select {
	case got := <-mutations:
		if got != "PUT /api/issues/LOCAL-2 morgan" {
			t.Fatalf("assign request = %q", got)
		}
	default:
		t.Fatal("assignee selection did not send PUT")
	}
	requireDashboardSubtasksView(t, d.View(), []string{"LOCAL-2", "@Morgan Bell"}, []string{"Assign Team Member"})
}

func TestDashboardSubtasksDetailIgnoresWrongParentAndPreservesOtherMessages(t *testing.T) {
	d, mutations := newDashboardSubtasksFixture(t)
	dashboardSubtasksText(t, d, "v")
	dashboardSubtasksText(t, d, "s")
	stale := api.Issue{Key: "OTHER-2", ParentKey: "OTHER-1", Summary: "Stale child"}
	for _, msg := range []tea.Msg{
		widgets.LoadSubtasksCmd{ParentKey: "OTHER-1"},
		widgets.CreateSubtaskCmd{ParentKey: "OTHER-1", Summary: "Stale create"},
		messages.SubtasksLoadedMsg{ParentKey: "OTHER-1", Subtasks: []api.Issue{stale}},
		messages.SubtaskCreatedMsg{Subtask: &stale},
	} {
		if _, cmd := d.Update(msg); cmd != nil {
			t.Fatalf("wrong-parent %T unexpectedly returned a command", msg)
		}
	}
	select {
	case got := <-mutations:
		t.Fatalf("wrong-parent message sent mutation: %s", got)
	default:
	}
	requireDashboardSubtasksView(t, d.View(), []string{"LOCAL-2", "Seeded child"}, []string{"OTHER-2", "Stale child", "Loading subtasks..."})
	updated := api.Issue{Key: "LOCAL-1", Summary: "Updated parent"}
	d.Update(messages.IssueUpdatedMsg{Issue: &updated})
	if got := d.profileIssues["local"][0].Summary; got != updated.Summary {
		t.Fatalf("unrelated issue update was swallowed: summary = %q", got)
	}
}

func TestDashboardSubtasksDashboardOwnedModalStillLoadsAndCreates(t *testing.T) {
	d, mutations := newDashboardSubtasksFixture(t)
	dashboardSubtasksText(t, d, "s")
	if d.showIssueDetail || !d.subtasksModal.IsVisible() {
		t.Fatal("dashboard s should open its own modal")
	}
	requireDashboardSubtasksView(t, d.subtasksModal.View(), []string{"LOCAL-2", "Seeded child"}, []string{"Loading subtasks..."})
	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyDown})
	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyEnter})
	dashboardSubtasksText(t, d, "Dashboard child")
	dashboardSubtasksKey(t, d, tea.KeyMsg{Type: tea.KeyEnter})
	select {
	case got := <-mutations:
		if got != "POST /api/issues/LOCAL-1/subtasks Dashboard child" {
			t.Fatalf("dashboard create request = %q", got)
		}
	default:
		t.Fatal("dashboard create did not send POST")
	}
	requireDashboardSubtasksView(t, d.subtasksModal.View(), []string{"LOCAL-2", "LOCAL-3", "Dashboard child"}, []string{"Loading subtasks..."})
}
