package sprintscope

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
)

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
