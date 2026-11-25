package widgets

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestRecentQueryDropdownFiltersAndSelectsFullQuery(t *testing.T) {
	dropdown := NewRecentQueryDropdown()
	longQuery := "project = EXAMPLE AND assignee = someone@example.com ORDER BY updated DESC"
	if !dropdown.Open([]string{longQuery, "project = OTHER"}) {
		t.Fatal("expected dropdown to open")
	}

	if got := lipgloss.Width(dropdown.View(80)); got != 80 {
		t.Fatalf("dropdown width = %d, want 80", got)
	}

	dropdown.filter.SetValue("other")
	query, selected, _ := dropdown.Update(tea.KeyMsg{Type: tea.KeyTab})
	if !selected || query != "project = OTHER" {
		t.Fatalf("selected query = %q, selected = %v", query, selected)
	}
}

func TestRecentQueryDropdownEscClosesWithoutSelection(t *testing.T) {
	dropdown := NewRecentQueryDropdown()
	dropdown.Open([]string{"project = EXAMPLE"})

	query, selected, _ := dropdown.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if query != "" || selected || dropdown.IsOpen() {
		t.Fatalf("esc result = (%q, %v, open=%v), want closed without selection", query, selected, dropdown.IsOpen())
	}
}
