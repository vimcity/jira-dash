package widgets

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
)

func TestIsIssueKey(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"PROJ-123", true},
		{"ABC-DEF-456", true},
		{"A-1", true},
		{"proj-123", true}, // case-insensitive key detection
		{"PROJECT 123", false},
		{"PROJ-abc", false},
		{"", false},
	}

	for _, tt := range tests {
		got := IsIssueKey(tt.input)
		if got != tt.want {
			t.Errorf("IsIssueKey(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestIssueMatchesFind(t *testing.T) {
	issue := api.Issue{
		Key:       "PAY-123",
		Summary:   "Fix payment retry flow",
		Status:    api.Status{Name: "In Progress"},
		IssueType: api.IssueType{Name: "Bug"},
		Assignee:  &api.User{DisplayName: "Alice"},
		Reporter:  api.User{DisplayName: "Bob"},
		Labels:    []string{"urgent", "backend"},
	}

	tests := []struct {
		query string
		want  bool
		desc  string
	}{
		{"PAY-123", true, "exact issue key match"},
		{"pay-123", true, "lowercase key matches (case-insensitive)"},
		{"fix payment", true, "summary substring"},
		{"retry", true, "summary word match"},
		{"in progress", true, "status match"},
		{"bug", true, "issue type match"},
		{"alice", true, "assignee match"},
		{"bob", true, "reporter match"},
		{"urgent", true, "label match"},
		{"xyz123", false, "no match anywhere"},
		{"", true, "empty query matches all"},
	}

	for _, tt := range tests {
		got := IssueMatchesFind(issue, tt.query)
		if got != tt.want {
			t.Errorf("IssueMatchesFind(%q): %v, want %v (%s)", tt.query, got, tt.want, tt.desc)
		}
	}
}

func TestIssueMatchesFindUnassigned(t *testing.T) {
	issue := api.Issue{
		Key:       "PAY-999",
		Summary:   "Something broken",
		Status:    api.Status{Name: "Open"},
		IssueType: api.IssueType{Name: "Story"},
		Assignee:  nil, // unassigned
	}

	if IssueMatchesFind(issue, "PAY-999") != true {
		t.Error("should match key")
	}
	if IssueMatchesFind(issue, "something") != true {
		t.Error("should match summary")
	}
	if IssueMatchesFind(issue, "alice") != false {
		t.Error("should not match when assignee is nil")
	}
}

func TestFindModalFetchIssueCmdOnKeyEnter(t *testing.T) {
	m := NewFindModal()
	m.Show()

	// Type a Jira key and press Enter
	m.textInput.SetValue("PROJ-42")
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if m.visible {
		t.Fatal("modal should close after Enter on issue key")
	}
	if m.query != "" {
		t.Fatal("query should be empty after issue key fetch")
	}

	// The cmd should return a FetchIssueCmd
	if cmd == nil {
		t.Fatal("expected a Cmd to fetch the issue")
	}

	msg := cmd()
	fetchCmd, ok := msg.(FetchIssueCmd)
	if !ok {
		t.Fatalf("expected FetchIssueCmd, got %T", msg)
	}
	if fetchCmd.IssueKey != "PROJ-42" {
		t.Errorf("IssueKey = %q, want PROJ-42", fetchCmd.IssueKey)
	}
}

func TestFindModalLocalFilterOnNonKeyEnter(t *testing.T) {
	m := NewFindModal()
	m.Show()

	// Type a non-key and press Enter
	m.textInput.SetValue("fix payment")
	m, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if m.visible {
		t.Fatal("modal should close after local filter")
	}
	if m.query != "fix payment" {
		t.Errorf("query = %q, want fix payment", m.query)
	}

	// The cmd should return an ApplyLocalFilterCmd
	if cmd == nil {
		t.Fatal("expected a Cmd to apply the filter")
	}

	msg := cmd()
	filterCmd, ok := msg.(ApplyLocalFilterCmd)
	if !ok {
		t.Fatalf("expected ApplyLocalFilterCmd, got %T", msg)
	}
	if filterCmd.Query != "fix payment" {
		t.Errorf("Query = %q, want fix payment", filterCmd.Query)
	}
}

func TestFindSubstringOnly(t *testing.T) {
	issue := api.Issue{Summary: "Duplicate payment", Reporter: api.User{DisplayName: "Alice"}}
	for _, tc := range []struct {
		query string
		want  bool
	}{
		{"dup", true}, {"DUPLICATE", true}, {"dupe", false}, {"duplciate", false},
		{"alice", true}, {"alcie", false}, {"", true},
	} {
		t.Run(tc.query, func(t *testing.T) {
			if got := IssueMatchesFind(issue, tc.query); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
	if IssueMatchesFind(api.Issue{Key: "PROJ-123"}, "PROJ-124") {
		t.Fatal("keys must remain exact")
	}
}
