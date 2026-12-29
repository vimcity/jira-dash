package widgets

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	table "github.com/evertras/bubble-table/table"
	"github.com/muesli/termenv"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

func beginThemeTest(t *testing.T) {
	t.Helper()
	old := styles.CurrentTheme()
	profile := lipgloss.ColorProfile()
	t.Cleanup(func() { _ = styles.ApplyTheme(old); lipgloss.SetColorProfile(profile) })
	lipgloss.SetColorProfile(termenv.TrueColor)
	if err := styles.ApplyTheme(styles.DefaultTheme); err != nil {
		t.Fatal(err)
	}
}
func applyLight(t *testing.T) {
	t.Helper()
	if err := styles.ApplyTheme("catppuccin-latte"); err != nil {
		t.Fatal(err)
	}
}
func themeIssues() []api.Issue {
	issues := make([]api.Issue, 40)
	for i := range issues {
		issues[i] = api.Issue{Key: fmt.Sprintf("DEMO-%d", i+1), Summary: fmt.Sprintf("[ExampleApp] Issue %02d", i), Status: api.Status{Name: "In Progress"}, Reporter: api.User{DisplayName: "Reporter"}}
	}
	return issues
}
func assertLightTable(t *testing.T, model *table.Model, view string) {
	t.Helper()
	if model.TotalRows() != 40 {
		t.Fatalf("full table rows truncated: %d", model.TotalRows())
	}
	if !strings.Contains(view, "38;2;30;102;245") {
		t.Fatal("table base border did not repaint blue")
	}
	if !strings.Contains(view, "48;2;239;241;245") {
		t.Fatal("table base background did not repaint")
	}
	header := strings.Split(view, "\n")[1]
	if !strings.Contains(header, "38;2;19;126;120") {
		t.Fatal("retained ASSIGNEE column header did not repaint teal")
	}
	row := model.GetVisibleRows()[0]
	cell := row.Data[tblColReporter].(table.StyledCell)
	if cell.Style.GetForeground() != styles.ColorPink {
		t.Fatalf("cached cell foreground=%v, want %v", cell.Style.GetForeground(), styles.ColorPink)
	}
	if !strings.Contains(row.Data[tblColSummary].(string), "38;2;") {
		t.Fatal("summary lost cached colored labels")
	}
}

func TestBubbleDashboardTableThemeRetainsFullStateAndRepaints(t *testing.T) {
	beginThemeTest(t)
	model := NewBubbleDashboardTable(145, 5)
	issues := themeIssues()
	rows := make([]DashboardIssue, len(issues))
	for i, issue := range issues {
		rows[i] = DashboardIssue{Issue: issue}
	}
	model.SetIssues(rows)
	model.ToggleSort(ColSummary)
	model.SetActive(true)
	model.SetFindActive(true)
	model.ScrollRight()
	model.SetCurrentRow(27)
	before := model.View()
	oldSummary := model.table.GetVisibleRows()[0].Data[tblColSummary].(string)
	column, desc, offset := model.sortColumn, model.sortDesc, model.columnOffset
	selected := model.GetSelectedIssue().Key
	applyLight(t)
	after := model.View() // lazy refresh, no explicit SetIssues/data mutation
	if model.GetCurrentRow() != 27 || model.GetSelectedIssue().Key != selected || model.GetTotalRows() != 40 || model.sortColumn != column || model.sortDesc != desc || model.columnOffset != offset || !model.findActive || !model.table.GetFocused() || model.maxRows != 5 {
		t.Fatal("theme refresh changed table state")
	}
	assertLightTable(t, &model.table, after)
	if before == after || oldSummary == model.table.GetVisibleRows()[0].Data[tblColSummary].(string) {
		t.Fatal("existing table colors did not change")
	}
	// Resizing under the picker also retains the complete table and selection.
	model.SetWidth(150)
	if model.GetCurrentRow() != 27 || model.table.TotalRows() != 40 || model.columnOffset != offset {
		t.Fatal("resize lost retained table state")
	}
}

func TestBubbleIssueTableThemeRetainsFullStateAndRepaints(t *testing.T) {
	beginThemeTest(t)
	model := NewBubbleIssueTable(145, 5)
	model.SetIssues(themeIssues())
	model.ToggleSort(ColSummary)
	model.SetSummaryFilter("Issue")
	model.ScrollRight()
	model.SetCurrentRow(27)
	before := model.View()
	oldSummary := model.table.GetVisibleRows()[0].Data[tblColSummary].(string)
	column, desc, offset := model.sortColumn, model.sortDesc, model.columnOffset
	selected := model.GetSelectedIssue().Key
	applyLight(t)
	after := model.View()
	if model.GetCurrentRow() != 27 || model.GetSelectedIssue().Key != selected || model.GetTotalRows() != 40 || model.sortColumn != column || model.sortDesc != desc || model.columnOffset != offset || model.summaryFilter != "Issue" || !model.table.GetFocused() || model.maxRows != 5 {
		t.Fatal("theme refresh changed issue table state")
	}
	assertLightTable(t, &model.table, after)
	if before == after || oldSummary == model.table.GetVisibleRows()[0].Data[tblColSummary].(string) {
		t.Fatal("existing issue table colors did not change")
	}
	model.SetWidth(150)
	if model.GetCurrentRow() != 27 || model.table.TotalRows() != 40 {
		t.Fatal("resize lost retained issue state")
	}
}

func TestRetainedInputsAndModalAccentsRefreshThemeWithoutReset(t *testing.T) {
	beginThemeTest(t)
	input := NewTextInput(MultiLine, "placeholder")
	input.SetValue("first\nsecond")
	input.SetWidth(45)
	input.SetHeight(3)
	input.Focus()
	input.SetCursor(3)
	line, col := input.Line(), input.LineInfo().ColumnOffset
	width, height := input.Width(), input.Height()
	modal := NewInputModal(InputModalConfig{Title: "Query", ThemeAccent: func() lipgloss.Color { return styles.ColorBlue }})
	modal.Show("existing query")
	modal.textInput.SetCursor(4)
	selector := NewSelectorModal(SelectorConfig{ThemeAccent: func() lipgloss.Color { return styles.ColorMauve }})
	selector.Show("context", []SelectorItem{{ID: "example", DisplayText: "Example"}})
	selector.textInput.SetValue("Exam")
	dropdown := NewRecentQueryDropdown()
	dropdown.Open([]string{"query"})
	dropdown.filter.SetValue("qu")
	loading := NewLoadingState(LoadingSpinner, "loading")
	subtasks := NewSubtasksModal()
	applyLight(t)
	input.View()
	modal.View()
	selector.View()
	dropdown.View(70)
	loading.View()
	subtasks.View()
	if input.Value() != "first\nsecond" || !input.Focused() || input.Line() != line || input.LineInfo().ColumnOffset != col || input.Width() != width || input.Height() != height {
		t.Fatal("textarea refresh reset editing state")
	}
	if input.FocusedStyle.Text.GetForeground() != styles.ColorText || input.Cursor.Style.GetForeground() != styles.ColorMauve {
		t.Fatal("textarea retained old colors")
	}
	if modal.Value() != "existing query" || modal.textInput.Position() != 4 || !modal.textInput.Focused() || modal.textInput.TextStyle.GetForeground() != styles.ColorText || modal.modal.borderColor != styles.ColorBlue {
		t.Fatal("input modal failed repaint/state retention")
	}
	if selector.textInput.Value() != "Exam" || selector.config.Color != styles.ColorMauve {
		t.Fatal("selector lost query or accent")
	}
	if dropdown.filter.Value() != "qu" || dropdown.filter.TextStyle.GetForeground() != styles.ColorText {
		t.Fatal("history filter did not repaint/retain text")
	}
	if loading.spinner.Style.GetForeground() != styles.ColorMauve || subtasks.operationSpinner.Style.GetForeground() != styles.ColorYellow {
		t.Fatal("retained spinners did not repaint")
	}
}

func TestBubbleTablesPageSizeKeepsRetainedSelectionVisible(t *testing.T) {
	issues := themeIssues()
	dashboard := NewBubbleDashboardTable(145, 5)
	dashboardIssues := make([]DashboardIssue, len(issues))
	for i, issue := range issues {
		dashboardIssues[i] = DashboardIssue{Issue: issue}
	}
	dashboard.SetIssues(dashboardIssues)
	issueTable := NewBubbleIssueTable(145, 5)
	issueTable.SetIssues(issues)
	for _, test := range []struct {
		name          string
		model         *table.Model
		setCurrentRow func(int)
		setPageSize   func(int)
	}{
		{"dashboard", &dashboard.table, dashboard.SetCurrentRow, dashboard.SetPageSize},
		{"issue", &issueTable.table, issueTable.SetCurrentRow, issueTable.SetPageSize},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.setCurrentRow(27)
			for _, size := range []int{10, 3, 20, 5} {
				test.setPageSize(size)
				selected := test.model.GetHighlightedRowIndex()
				start, end := test.model.VisibleIndices()
				if selected != 27 || selected < start || selected > end {
					t.Fatalf("page size %d: selected %d outside visible indices %d..%d", size, selected, start, end)
				}
				if test.model.TotalRows() != 40 {
					t.Fatal("height resize discarded rows")
				}
			}
		})
	}
}
