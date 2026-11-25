package widgets

import (
	"strings"
	"testing"
)

func TestDashboardTableDoesNotRepeatViewNameOrRenderSectionColumn(t *testing.T) {
	table := NewBubbleDashboardTable(100, 10)
	view := table.View()
	if strings.Contains(view, "SECTION") {
		t.Fatal("dashboard table should not render a redundant SECTION column")
	}
	if strings.Contains(view, "My Issues") {
		t.Fatal("dashboard table should not render a redundant view heading")
	}
}
