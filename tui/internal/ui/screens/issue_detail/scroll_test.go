package issue_detail

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
)

func sendKey(t *testing.T, d *IssueDetail, keyType tea.KeyType) *IssueDetail {
	t.Helper()
	updated, _ := d.Update(tea.KeyMsg{Type: keyType})
	return updated.(*IssueDetail)
}

func TestHalfPageScrollKeysMoveMoreThanSingleLines(t *testing.T) {
	d := NewIssueDetailWithClient(nil)
	d.issue = &api.Issue{Key: "EXAMPLE-1"}
	d.height = 40
	d.width = 100

	jStep := d.halfPageScrollStep()
	if jStep <= 3 {
		t.Fatalf("expected half-page step to exceed the 3-line j/k step, got %d", jStep)
	}

	after := sendKey(t, d, tea.KeyCtrlD)
	if after.scrollOffset != jStep {
		t.Fatalf("ctrl+d: expected scrollOffset %d, got %d", jStep, after.scrollOffset)
	}

	before := after.scrollOffset
	after = sendKey(t, after, tea.KeyCtrlU)
	if after.scrollOffset != before-jStep {
		t.Fatalf("ctrl+u: expected scrollOffset %d, got %d", before-jStep, after.scrollOffset)
	}
}

func TestCtrlUAtTopClampsToZero(t *testing.T) {
	d := NewIssueDetailWithClient(nil)
	d.issue = &api.Issue{Key: "EXAMPLE-1"}
	d.height = 40
	d.scrollOffset = 2

	after := sendKey(t, d, tea.KeyCtrlU)
	if after.scrollOffset != 0 {
		t.Fatalf("expected scrollOffset clamped to 0, got %d", after.scrollOffset)
	}
}
