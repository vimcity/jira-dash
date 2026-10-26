package issues

import "testing"

func TestOpenSprintJQLUsesSelectedSprintIDs(t *testing.T) {
	got := openSprintJQL("EXAMPLE", []string{"101", "102"})
	want := "project = EXAMPLE AND sprint in (101, 102) AND issuetype not in subTaskIssueTypes() ORDER BY updated DESC"
	if got != want {
		t.Fatalf("openSprintJQL() = %q, want %q", got, want)
	}
}

func TestOpenSprintJQLFallsBackToOpenSprints(t *testing.T) {
	got := openSprintJQL("MYPROJ", nil)
	want := "project = MYPROJ AND sprint in openSprints() AND issuetype not in subTaskIssueTypes() ORDER BY updated DESC"
	if got != want {
		t.Fatalf("openSprintJQL() = %q, want %q", got, want)
	}
}

func TestOpenSprintJQLQuotesProjectKeyWithSpaces(t *testing.T) {
	got := openSprintJQL("MY PROJ", []string{"1"})
	want := "project = 'MY PROJ' AND sprint in (1) AND issuetype not in subTaskIssueTypes() ORDER BY updated DESC"
	if got != want {
		t.Fatalf("openSprintJQL() = %q, want %q", got, want)
	}
}
