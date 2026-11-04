package widgets

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
)

func TestBuildFixedInBuildSuggestions(t *testing.T) {
	suggestions := buildFixedInBuildSuggestions("EXAMPLE-123", "v2.4.0")
	want := []string{"EXAMPLE-123", "PR-EXAMPLE-123/", "main-v123", "hotfix-v123", "v2.4.0", "main-v2.4.0"}
	for _, expected := range want {
		found := false
		for _, suggestion := range suggestions {
			if suggestion == expected {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing suggestion %q in %v", expected, suggestions)
		}
	}
}

func TestResolveDefectModalQTypesInCommentField(t *testing.T) {
	modal := NewResolveDefectModal()
	modal.SetWidth(80)
	modal.Show(&api.Issue{Key: "EXAMPLE-1"}, "1", "Resolve", config.TransitionFormProfile{})
	modal.focusIndex = 3
	modal.commentInput.Focus()

	_ = modal.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if !modal.IsVisible() {
		t.Fatal("expected modal to stay open while typing q in comment field")
	}
	if modal.commentInput.Value() != "q" {
		t.Fatalf("expected comment field to contain q, got %q", modal.commentInput.Value())
	}
}
