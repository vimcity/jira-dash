package screens

import (
	"testing"

	"github.com/vimcity/jira-dash/internal/api"
)

func TestDashboardJQLCompletionSuggestsFieldsAndValues(t *testing.T) {
	fields := dashboardJQLCompletions("pro")
	if len(fields) == 0 || fields[0] != "project" {
		t.Fatalf("field completions = %v, want project first", fields)
	}
	values := dashboardJQLCompletions("assignee = ")
	if len(values) == 0 || values[0] != "currentUser()" {
		t.Fatalf("value completions = %v, want currentUser() first", values)
	}
}

func TestDashboardJQLCompletionsSuggestUsersForAssigneeAndReporter(t *testing.T) {
	users := []api.TeamMember{
		{Username: "alex.smith", DisplayName: "Alex Smith"},
		{Username: "jordan.lee", DisplayName: "Jordan Lee"},
	}

	for _, query := range []string{"assignee = alex", "reporter = alex"} {
		got := dashboardJQLCompletionsWithUsers(query, users)
		if len(got) != 1 || got[0] != "alex.smith" {
			t.Errorf("completions for %q = %v, want [alex.smith]", query, got)
		}
	}
}

func TestDashboardJQLCompletionsAreHiddenForEmptyQuery(t *testing.T) {
	if got := dashboardJQLCompletions(""); len(got) != 0 {
		t.Fatalf("empty-query completions = %v, want none", got)
	}
}

func TestDashboardJQLCompletionsDoNotSuggestFieldsAfterOrderBy(t *testing.T) {
	if got := dashboardJQLCompletions("project = EXAMPLE ORDER BY updated DESC"); len(got) != 0 {
		t.Fatalf("completions after ORDER BY = %v, want none", got)
	}
}

func TestDashboardJQLCompletionsKeepCurrentUserSuggestion(t *testing.T) {
	got := dashboardJQLCompletionsWithUsers("assignee = ", nil)
	if len(got) == 0 || got[0] != "currentUser()" {
		t.Fatalf("completions = %v, want currentUser() first", got)
	}
}

func TestCompleteDashboardJQLReplacesCurrentToken(t *testing.T) {
	if got, want := completeDashboardJQL("pro", "project"), "project "; got != want {
		t.Fatalf("completion = %q, want %q", got, want)
	}
	if got, want := completeDashboardJQL("assignee = ", "currentUser()"), "assignee = currentUser() "; got != want {
		t.Fatalf("completion = %q, want %q", got, want)
	}
}
