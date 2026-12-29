package widgets

import (
	"fmt"
	"time"

	table "github.com/evertras/bubble-table/table"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// DashboardIssue holds an issue displayed in a dashboard view.
type DashboardIssue struct {
	Issue api.Issue
}

// BubbleDashboardTable wraps bubble-table for dashboard issue views.
type BubbleDashboardTable struct {
	themeRevision uint64
	table         table.Model
	width         int
	maxRows       int
	sortColumn    ColumnType
	sortDesc      bool
	cachedIssues  []DashboardIssue
	isActive      bool
	columnOffset  int
	findActive    bool
}

// NewBubbleDashboardTable creates a new bubble-table for dashboard.
func NewBubbleDashboardTable(width, maxRows int) *BubbleDashboardTable {
	bt := &BubbleDashboardTable{
		width:      width,
		maxRows:    maxRows,
		sortColumn: ColUpdated,
		sortDesc:   true,
	}
	bt.table = newBubbleTable(nil, nil, false)
	bt.rebuildColumns()
	return bt
}

func (t *BubbleDashboardTable) tableOpts() bubbleTableOptions {
	return bubbleTableOptions{
		showPoints:      true,
		showReporter:    true,
		showUpdated:     true,
		compactAssignee: true,
	}
}

func (t *BubbleDashboardTable) tableMaxWidth() int {
	return bubbleTableMaxWidth(t.width, bubbleTableEdgeMargin)
}

func (t *BubbleDashboardTable) rebuildColumns() {
	allColumns := buildBubbleColumnDefs(t.tableOpts(), t.sortColumn, t.sortDesc)
	columns := layoutBubbleColumnDefs(allColumns, t.columnOffset, t.tableMaxWidth())
	if len(columns) < 2 && t.columnOffset > 0 {
		t.columnOffset = 0
		t.rebuildColumns()
		return
	}

	minimumHeight := len(t.cachedIssues) + 4
	if minimumHeight > t.maxRows {
		minimumHeight = t.maxRows
	}
	if minimumHeight < 4 {
		minimumHeight = 4
	}
	t.table = t.table.WithColumns(columns).WithBaseStyle(bubbleTableBaseStyle()).
		WithPageSize(t.maxRows).
		WithMinimumHeight(minimumHeight).
		WithStaticFooter(t.footerText()).
		WithMaxTotalWidth(t.tableMaxWidth())
}

func (t *BubbleDashboardTable) SetFindActive(active bool) {
	t.findActive = active
}

func (t *BubbleDashboardTable) footerText() string {
	if t.findActive && len(t.cachedIssues) == 0 {
		return "No matching issues"
	}
	if len(t.cachedIssues) == 0 || t.maxRows <= 0 {
		return ""
	}
	selected := t.table.GetHighlightedRowIndex() + 1
	pages := (len(t.cachedIssues) + t.maxRows - 1) / t.maxRows
	page := (selected-1)/t.maxRows + 1
	return fmt.Sprintf("Issue %d/%d • Page %d/%d", selected, len(t.cachedIssues), page, pages)
}

func (t *BubbleDashboardTable) syncRows() {
	if len(t.cachedIssues) == 0 {
		t.table = t.table.WithRows(nil)
		return
	}
	now := time.Now()
	highlightIndex := t.table.GetHighlightedRowIndex()
	rows := buildDashboardRows(t.cachedIssues, t.tableOpts(), highlightIndex, now)
	t.table = t.table.WithRows(rows)
}

func (t *BubbleDashboardTable) SetIssues(issues []DashboardIssue) {
	selectedKey := ""
	selectedIndex := t.table.GetHighlightedRowIndex()
	if selectedIndex >= 0 && selectedIndex < len(t.cachedIssues) {
		selectedKey = t.cachedIssues[selectedIndex].Issue.Key
	}
	t.cachedIssues = issues
	t.rebuildColumns()
	t.syncRows()
	if selectedKey != "" {
		for index, issue := range t.cachedIssues {
			if issue.Issue.Key == selectedKey {
				t.SetCurrentRow(index)
				return
			}
		}
	}
	t.SetCurrentRow(selectedIndex)
}

func (t *BubbleDashboardTable) Update(msg interface{}) {
	oldHighlight := t.table.GetHighlightedRowIndex()
	var cmd interface{}
	t.table, cmd = t.table.Update(msg)
	_ = cmd
	if t.table.GetHighlightedRowIndex() != oldHighlight {
		t.syncRows()
	}
}

func (t *BubbleDashboardTable) View() string {
	if t.themeRevision != styles.ThemeRevision() {
		t.RefreshTheme()
	}
	t.syncRows()
	t.table = t.table.WithStaticFooter(t.footerText())
	return t.table.View()
}

func (t *BubbleDashboardTable) GetSelectedIndex() int {
	return t.table.GetHighlightedRowIndex()
}

func (t *BubbleDashboardTable) GetSelectedIssue() *api.Issue {
	idx := t.GetSelectedIndex()
	if idx >= 0 && idx < len(t.cachedIssues) {
		issue := t.cachedIssues[idx].Issue
		return &issue
	}
	return nil
}

func (t *BubbleDashboardTable) SetPageSize(size int) {
	selected := t.table.GetHighlightedRowIndex()
	t.maxRows = size
	t.table = t.table.WithPageSize(size)
	// WithPageSize clamps the old page; reapply the cursor to find its new page.
	t.SetCurrentRow(selected)
}

func (t *BubbleDashboardTable) ToggleSort(col ColumnType) {
	if t.sortColumn == col {
		t.sortDesc = !t.sortDesc
	} else {
		t.sortColumn = col
		t.sortDesc = true
	}

	sortDashboardIssuesByColumn(t.cachedIssues, col, t.sortDesc)
	t.rebuildColumns()
	t.SetIssues(t.cachedIssues)
}

func (t *BubbleDashboardTable) SetWidth(width int) {
	t.width = width
	t.rebuildColumns()
}

func (t *BubbleDashboardTable) SetActive(active bool) {
	t.isActive = active
	t.table = t.table.Focused(active)
}

func (t *BubbleDashboardTable) GetTotalRows() int {
	return len(t.cachedIssues)
}

func (t *BubbleDashboardTable) GetCurrentRow() int {
	return t.table.GetHighlightedRowIndex()
}

func (t *BubbleDashboardTable) SetCurrentRow(index int) {
	t.table = t.table.WithHighlightedRow(clampHighlightedRow(index, len(t.cachedIssues)))
}

func (t *BubbleDashboardTable) JumpRows(delta int) {
	t.SetCurrentRow(t.GetCurrentRow() + delta)
}

func (t *BubbleDashboardTable) ScrollLeft() {
	if t.columnOffset > 0 {
		t.columnOffset--
		t.rebuildColumns()
		t.SetIssues(t.cachedIssues)
	}
}

func (t *BubbleDashboardTable) ScrollRight() {
	totalCols := len(buildBubbleColumnDefs(t.tableOpts(), t.sortColumn, t.sortDesc))
	if t.columnOffset < totalCols-1 {
		t.columnOffset++
		t.rebuildColumns()
		t.SetIssues(t.cachedIssues)
	}
}

func (t *BubbleDashboardTable) GetColumnOffset() int {
	return t.columnOffset
}

// RefreshTheme replaces presentation only, retaining the table's full row set,
// cursor/page, focus, sort, find query and horizontal column offset.
func (t *BubbleDashboardTable) RefreshTheme() {
	columns := layoutBubbleColumnDefs(buildBubbleColumnDefs(t.tableOpts(), t.sortColumn, t.sortDesc), t.columnOffset, t.tableMaxWidth())
	t.table = t.table.WithColumns(columns).WithBaseStyle(bubbleTableBaseStyle())
	t.syncRows()
	t.themeRevision = styles.ThemeRevision()
}
