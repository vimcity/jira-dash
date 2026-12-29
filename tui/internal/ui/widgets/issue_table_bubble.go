package widgets

import (
	"fmt"
	"time"

	table "github.com/evertras/bubble-table/table"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// BubbleIssueTable wraps bubble-table for issue display with Catppuccin theme.
type BubbleIssueTable struct {
	themeRevision uint64
	table         table.Model
	width         int
	maxRows       int
	sortColumn    ColumnType
	sortDesc      bool
	cachedIssues  []api.Issue
	showUpdated   bool
	showReporter  bool
	columnOffset  int
	summaryFilter string
}

// NewBubbleIssueTable creates a new bubble-table based issue table.
func NewBubbleIssueTable(width, maxRows int) *BubbleIssueTable {
	bt := &BubbleIssueTable{
		width:        width,
		maxRows:      maxRows,
		sortColumn:   ColUpdated,
		sortDesc:     true,
		showUpdated:  true,
		showReporter: true,
	}
	bt.table = newBubbleTable(nil, nil, true)
	bt.rebuildColumns()
	return bt
}

func (t *BubbleIssueTable) tableOpts() bubbleTableOptions {
	return bubbleTableOptions{
		showPoints:   true,
		showReporter: t.showReporter,
		showUpdated:  t.showUpdated,
	}
}

func (t *BubbleIssueTable) tableMaxWidth() int {
	return bubbleTableMaxWidth(t.width, bubbleTableEdgeMargin)
}

func (t *BubbleIssueTable) rebuildColumns() {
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

func (t *BubbleIssueTable) footerText() string {
	if len(t.cachedIssues) == 0 || t.maxRows <= 0 {
		return ""
	}
	selected := t.table.GetHighlightedRowIndex() + 1
	pages := (len(t.cachedIssues) + t.maxRows - 1) / t.maxRows
	page := (selected-1)/t.maxRows + 1
	return fmt.Sprintf("Issue %d/%d • Page %d/%d", selected, len(t.cachedIssues), page, pages)
}

func (t *BubbleIssueTable) syncRows() {
	if len(t.cachedIssues) == 0 {
		return
	}
	now := time.Now()
	highlightIndex := t.table.GetHighlightedRowIndex()
	rows := buildIssueRowsWithFilter(t.cachedIssues, t.tableOpts(), highlightIndex, now, t.summaryFilter)
	t.table = t.table.WithRows(rows)
}

// SetSummaryFilter updates the query used to highlight matching summary terms.
func (t *BubbleIssueTable) SetSummaryFilter(filter string) {
	if t.summaryFilter == filter {
		return
	}
	t.summaryFilter = filter
	t.syncRows()
}

func (t *BubbleIssueTable) SetIssues(issues []api.Issue) {
	selectedKey := ""
	selectedIndex := t.table.GetHighlightedRowIndex()
	if selectedIndex >= 0 && selectedIndex < len(t.cachedIssues) {
		selectedKey = t.cachedIssues[selectedIndex].Key
	}
	t.cachedIssues = issues
	t.rebuildColumns()
	t.syncRows()
	if selectedKey != "" {
		for index, issue := range t.cachedIssues {
			if issue.Key == selectedKey {
				t.SetCurrentRow(index)
				return
			}
		}
	}
	t.SetCurrentRow(selectedIndex)
}

func (t *BubbleIssueTable) Update(msg interface{}) {
	oldHighlight := t.table.GetHighlightedRowIndex()
	var cmd interface{}
	t.table, cmd = t.table.Update(msg)
	_ = cmd
	if t.table.GetHighlightedRowIndex() != oldHighlight {
		t.syncRows()
		t.table = t.table.WithStaticFooter(t.footerText())
	}
}

func (t *BubbleIssueTable) View() string {
	if t.themeRevision != styles.ThemeRevision() {
		t.RefreshTheme()
	}
	t.syncRows()
	t.table = t.table.WithStaticFooter(t.footerText())
	return t.table.View()
}

func (t *BubbleIssueTable) GetSelectedIndex() int {
	return t.table.GetHighlightedRowIndex()
}

func (t *BubbleIssueTable) GetSelectedIssue() *api.Issue {
	idx := t.GetSelectedIndex()
	if idx >= 0 && idx < len(t.cachedIssues) {
		return &t.cachedIssues[idx]
	}
	return nil
}

func (t *BubbleIssueTable) SetPageSize(size int) {
	selected := t.table.GetHighlightedRowIndex()
	t.maxRows = size
	t.table = t.table.WithPageSize(size)
	// WithPageSize clamps the old page; reapply the cursor to find its new page.
	t.SetCurrentRow(selected)
}

func (t *BubbleIssueTable) ToggleSort(col ColumnType) {
	if t.sortColumn == col {
		t.sortDesc = !t.sortDesc
	} else {
		t.sortColumn = col
		t.sortDesc = true
	}

	SortAPIIssuesByColumn(t.cachedIssues, col, t.sortDesc)
	t.rebuildColumns()
	t.SetIssues(t.cachedIssues)
}

func (t *BubbleIssueTable) SetWidth(width int) {
	t.width = width
	t.rebuildColumns()
}

func (t *BubbleIssueTable) SetColumnVisibility(showReporter, showUpdated bool) {
	t.showReporter = showReporter
	t.showUpdated = showUpdated
	t.rebuildColumns()
	t.SetIssues(t.cachedIssues)
}

func (t *BubbleIssueTable) GetTotalRows() int {
	return len(t.cachedIssues)
}

func (t *BubbleIssueTable) GetCurrentRow() int {
	return t.table.GetHighlightedRowIndex()
}

func (t *BubbleIssueTable) SetCurrentRow(index int) {
	t.table = t.table.WithHighlightedRow(clampHighlightedRow(index, len(t.cachedIssues)))
}

func (t *BubbleIssueTable) JumpRows(delta int) {
	t.SetCurrentRow(t.GetCurrentRow() + delta)
}

func (t *BubbleIssueTable) ScrollLeft() {
	if t.columnOffset > 0 {
		t.columnOffset--
		t.rebuildColumns()
		t.SetIssues(t.cachedIssues)
	}
}

func (t *BubbleIssueTable) ScrollRight() {
	totalCols := len(buildBubbleColumnDefs(t.tableOpts(), t.sortColumn, t.sortDesc))
	if t.columnOffset < totalCols-1 {
		t.columnOffset++
		t.rebuildColumns()
		t.SetIssues(t.cachedIssues)
	}
}

func (t *BubbleIssueTable) GetColumnOffset() int {
	return t.columnOffset
}

// RefreshTheme replaces presentation only, retaining the table's full row set,
// cursor/page, focus, sort, find query and horizontal column offset.
func (t *BubbleIssueTable) RefreshTheme() {
	columns := layoutBubbleColumnDefs(buildBubbleColumnDefs(t.tableOpts(), t.sortColumn, t.sortDesc), t.columnOffset, t.tableMaxWidth())
	t.table = t.table.WithColumns(columns).WithBaseStyle(bubbleTableBaseStyle())
	t.syncRows()
	t.themeRevision = styles.ThemeRevision()
}
