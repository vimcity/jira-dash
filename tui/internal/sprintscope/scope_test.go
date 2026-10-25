package sprintscope

import (
	"strings"
	"testing"
	"time"

	"github.com/rgaur/jira-tui/internal/api"
)

func TestSprintLaneNumberParsesNumberedTitles(t *testing.T) {
	prefix, num, ok := sprintLaneNumber("Team-1 Sprint 42 (1/1-1/14)")
	if !ok || prefix != "Team" || num != 1 {
		t.Fatalf("Team-1 parse = (%q, %d, %v), want (Team, 1, true)", prefix, num, ok)
	}

	prefix, num, ok = sprintLaneNumber("Team-2 Sprint 42 (1/1-1/14)")
	if !ok || prefix != "Team" || num != 2 {
		t.Fatalf("Team-2 parse = (%q, %d, %v), want (Team, 2, true)", prefix, num, ok)
	}
}

func TestIsSiblingSprintNumberedPair(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	primary := api.Sprint{ID: "101", Name: "Team-1 Sprint 42 (1/1-1/14)", StartDate: &start}
	sibling := api.Sprint{ID: "102", Name: "Team-2 Sprint 42 (1/1-1/14)", StartDate: &start}

	if !isSiblingSprint(primary, sibling) {
		t.Fatal("expected Team-2 to be sibling of Team-1")
	}
}

func TestSprintIDsIncludesPrimaryAndSiblings(t *testing.T) {
	primary := &api.Sprint{ID: "101"}
	siblings := []api.Sprint{{ID: "102"}, {ID: "101"}}
	got := SprintIDs(primary, siblings)
	want := []string{"101", "102"}
	if len(got) != len(want) {
		t.Fatalf("SprintIDs() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("SprintIDs() = %v, want %v", got, want)
		}
	}
}

func TestSprintInClauseUsesExplicitIDs(t *testing.T) {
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

func TestFormatScopeTitleIncludesSiblingCompactly(t *testing.T) {
	primary := &api.Sprint{Name: "Team-1 Sprint 42 (1/1-1/14)"}
	siblings := []api.Sprint{{Name: "Team-2 Sprint 42 (1/1-1/14)"}}
	got := FormatScopeTitle(primary, siblings)
	want := "Team-1 + Team-2 Sprint 42 (1/1-1/14)"
	if got != want {
		t.Fatalf("title = %q, want %q", got, want)
	}
}

func TestFindSiblingSprintsFromActiveList(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	primary := api.Sprint{ID: "101", Name: "Team-1 Sprint 42 (1/1-1/14)", StartDate: &start}
	active := []api.Sprint{
		primary,
		{ID: "102", Name: "Team-2 Sprint 42 (1/1-1/14)", StartDate: &start},
	}

	siblings := findSiblingSprints(primary, active)
	if len(siblings) != 1 || siblings[0].ID != "102" {
		t.Fatalf("siblings = %#v, want Team-2 id 102", siblings)
	}
}

func TestSprintInClauseUsedInProjectJQL(t *testing.T) {
	clause := SprintInClause([]string{"101", "102"})
	jql := "project = EXAMPLE AND " + clause + " AND " + api.ExcludeSubtasksJQLClause
	if !strings.Contains(jql, "101, 102") {
		t.Fatalf("expected paired sprint ids in jql, got %q", jql)
	}
}
