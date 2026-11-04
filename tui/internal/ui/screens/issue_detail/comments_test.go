package issue_detail

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
)

func TestHandleCommentInputAllowsQ(t *testing.T) {
	d := NewIssueDetailWithClient(nil)
	d.issue = &api.Issue{Key: "EXAMPLE-1"}
	d.showCommentInput = true
	d.commentInput.Focus()

	updated, _ := d.handleCommentInput(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	detail := updated.(*IssueDetail)

	if !detail.showCommentInput {
		t.Fatal("expected comment input to stay open while typing q")
	}
	if detail.commentInput.Value() != "q" {
		t.Fatalf("expected comment field to contain q, got %q", detail.commentInput.Value())
	}
}
