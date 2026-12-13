package issue_detail

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
)

func escMsg() tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyEsc} }
func runeMsg(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func TestEscDuringEditAsksForConfirmation(t *testing.T) {
	for _, mode := range []string{"points", "title", "description", "labels"} {
		d := NewIssueDetailWithClient(nil)
		d.issue = &api.Issue{Key: "EXAMPLE-1"}
		d.editMode = mode

		updated, _ := d.Update(escMsg())
		detail := updated.(*IssueDetail)

		if !detail.confirmDiscardEdit {
			t.Fatalf("mode %q: expected confirmation dialog on esc", mode)
		}
		if detail.editMode != mode {
			t.Fatalf("mode %q: expected edit mode preserved until confirmed", mode)
		}
	}
}

func TestConfirmDiscardEditYesCancelsEdit(t *testing.T) {
	d := NewIssueDetailWithClient(nil)
	d.issue = &api.Issue{Key: "EXAMPLE-1"}
	d.editMode = "points"
	d.editInputValue = "5"
	d.confirmDiscardEdit = true

	updated, _ := d.Update(runeMsg('y'))
	detail := updated.(*IssueDetail)

	if detail.editMode != "" || detail.editInputValue != "" || detail.confirmDiscardEdit {
		t.Fatalf("expected edit fully cancelled, got editMode=%q value=%q confirm=%v",
			detail.editMode, detail.editInputValue, detail.confirmDiscardEdit)
	}
}

func TestConfirmDiscardEditNoKeepsEditing(t *testing.T) {
	d := NewIssueDetailWithClient(nil)
	d.issue = &api.Issue{Key: "EXAMPLE-1"}
	d.editMode = "points"
	d.editInputValue = "5"
	d.confirmDiscardEdit = true

	updated, _ := d.Update(runeMsg('n'))
	detail := updated.(*IssueDetail)

	if detail.confirmDiscardEdit {
		t.Fatal("expected confirmation dialog dismissed")
	}
	if detail.editMode != "points" || detail.editInputValue != "5" {
		t.Fatalf("expected edit preserved, got editMode=%q value=%q", detail.editMode, detail.editInputValue)
	}

	// Typing continues to work after dismissing the dialog.
	updated, _ = detail.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	if detail.editInputValue != "53" {
		t.Fatalf("expected input to accept keys again, got %q", detail.editInputValue)
	}
}
