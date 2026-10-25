package widgets

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	table "github.com/evertras/bubble-table/table"
)

func TestExpandFlexibleColumnsSummaryOnly(t *testing.T) {
	defs := []bubbleColumnDef{
		{"summary", "SUMMARY", 30, 9999, 1, lipgloss.NewStyle(), ColSummary},
		{"status", "STATUS", 12, 12, 0, lipgloss.NewStyle(), ColStatus},
	}
	cols := []table.Column{
		table.NewColumn("summary", "SUMMARY", 30),
		table.NewColumn("status", "STATUS", 12),
	}

	got := expandFlexibleColumns(defs, 0, cols, 40)
	if got[0].Width() != 70 {
		t.Fatalf("expected summary to absorb slack (70), got %d", got[0].Width())
	}
	if got[1].Width() != 12 {
		t.Fatalf("expected status to stay 12, got %d", got[1].Width())
	}
}

func TestExpandFlexibleColumnsIgnoresFixedColumns(t *testing.T) {
	defs := []bubbleColumnDef{
		{"key", "KEY", 14, 14, 0, lipgloss.NewStyle(), ColKey},
		{"summary", "SUMMARY", 30, 9999, 1, lipgloss.NewStyle(), ColSummary},
	}
	cols := []table.Column{
		table.NewColumn("key", "KEY", 14),
		table.NewColumn("summary", "SUMMARY", 30),
	}

	got := expandFlexibleColumns(defs, 0, cols, 20)
	if got[0].Width() != 14 {
		t.Fatalf("expected key to stay 14, got %d", got[0].Width())
	}
	if got[1].Width() != 50 {
		t.Fatalf("expected summary to absorb slack, got %d", got[1].Width())
	}
}
