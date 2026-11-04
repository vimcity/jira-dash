package widgets

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	table "github.com/evertras/bubble-table/table"
	"github.com/vimcity/jira-dash/internal/api"
)

func TestBuildIssueRowDataHighlightsBracketsInSummary(t *testing.T) {
	issue := api.Issue{
		Key:     "EX-1",
		Summary: "[Example App] Fix the thing",
		Status:  api.Status{Name: "Open"},
	}
	row := buildIssueRowData(issue, bubbleTableOptions{}, "", time.Now(), false)
	summary, ok := row[tblColSummary].(string)
	if !ok {
		t.Fatalf("summary cell type %T, want string", row[tblColSummary])
	}
	plain := lipgloss.NewStyle().Render(summary)
	if !strings.Contains(plain, "Fix the thing") || !strings.Contains(plain, "[Example App]") {
		t.Fatalf("summary should keep full text, got %q", plain)
	}
}

func TestBuildIssueRowDataUsesStyledCells(t *testing.T) {
	issue := api.Issue{
		Key:     "EX-1",
		Summary: "Plain summary",
		Status:  api.Status{Name: "Open"},
	}
	row := buildIssueRowData(issue, bubbleTableOptions{showPoints: true}, "", time.Now(), false)
	if _, ok := row[tblColKey].(table.StyledCell); !ok {
		t.Fatalf("key cell type %T, want StyledCell", row[tblColKey])
	}
}

func TestBuildBubbleColumnDefsHasNoAppColumn(t *testing.T) {
	cols := buildBubbleColumnDefs(bubbleTableOptions{showPoints: true}, ColUpdated, true)
	for _, col := range cols {
		if col.key == "app" {
			t.Fatal("APP column should not exist")
		}
	}
}
