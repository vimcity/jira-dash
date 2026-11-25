package sprintscope

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
)

func TestResolveCurrentScopeIncludesEveryActiveSprint(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", filepath.Join(t.TempDir(), "cache"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/sprints/" || r.URL.Query().Get("state") != "active" {
			t.Errorf("unexpected sprint request: %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`[{"id":"101","name":"Sprint 1"},{"id":"102","name":"Sprint 2"}]`))
	}))
	defer server.Close()

	primary, ids, err := ResolveCurrentScope(api.NewClient(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if primary == nil || primary.ID != "101" {
		t.Fatalf("primary sprint = %#v, want 101", primary)
	}
	if !reflect.DeepEqual(ids, []string{"101", "102"}) {
		t.Fatalf("sprint IDs = %v, want both active sprints", ids)
	}
}

func TestSprintInClauseUsesSelectedSprintIDs(t *testing.T) {
	got := SprintInClause([]string{"101", "102"})
	want := "sprint in (101, 102)"
	if got != want {
		t.Fatalf("SprintInClause() = %q, want %q", got, want)
	}
}

func TestSprintInClauseFallsBackToOpenSprints(t *testing.T) {
	got := SprintInClause(nil)
	if got != "sprint in openSprints()" {
		t.Fatalf("SprintInClause() = %q, want openSprints fallback", got)
	}
}

func TestSprintInClauseUsedInProjectJQL(t *testing.T) {
	clause := SprintInClause([]string{"101", "102"})
	jql := "project = EXAMPLE AND " + clause + " AND " + api.ExcludeSubtasksJQLClause
	if jql != "project = EXAMPLE AND sprint in (101, 102) AND issuetype not in subTaskIssueTypes()" {
		t.Fatalf("unexpected JQL: %q", jql)
	}
}
