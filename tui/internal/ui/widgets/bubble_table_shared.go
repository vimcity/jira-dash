package widgets

import (
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	table "github.com/evertras/bubble-table/table"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"github.com/vimcity/jira-dash/internal/ui/utils"
)

// Shared bubble-table column keys.
const (
	tblColType          = "type"
	tblColKey           = "key"
	tblColSummary       = "summary"
	tblColStatus        = "status"
	tblColAssignee      = "assignee"
	tblColReporter      = "reporter"
	tblColPoints        = "points"
	tblColUpdated       = "updated"
	tblColFoundBuild    = "found_build"
	tblColFixedBuild    = "fixed_build"
	tblColVerifiedBuild = "verified_build"
)

const (
	bubbleTableEdgeMargin    = 1
	bubbleSummaryFlexWeight  = 1
	bubblePeopleColumnWidth  = 19
	bubbleStatusColumnWidth  = 12
	bubbleUpdatedColumnWidth = 7
	bubbleSummaryMinWidth    = 30
	bubbleSummaryMaxWidth    = 9999
	bubbleKeyColumnWidth     = 14
	bubbleTypeColumnWidth    = 3
	bubblePointsColumnWidth  = 3
	bubbleBuildColumnWidth   = 16
)

type bubbleColumnDef struct {
	key        string
	name       string
	minWidth   int
	maxWidth   int
	flexWeight int // 0 = fixed; >0 absorbs terminal resize slack
	style      lipgloss.Style
	col        ColumnType
}

type bubbleTableOptions struct {
	showPoints      bool
	showReporter    bool
	showUpdated     bool
	showBuildFields bool
	compactAssignee bool
}

func bubbleTableMaxWidth(totalWidth, edgeMargin int) int {
	if totalWidth <= edgeMargin {
		return totalWidth
	}
	return totalWidth - edgeMargin
}

func bubbleMaxColumnContentWidth(tableMaxWidth, columnCount int) int {
	if columnCount <= 0 {
		return tableMaxWidth - 2
	}
	budget := tableMaxWidth - columnCount - 1
	if budget < 1 {
		return 1
	}
	return budget
}

func sortIndicator(name string, sortColumn, col ColumnType, sortDesc bool) string {
	if sortColumn != col {
		return name
	}
	if sortDesc {
		return name + " ↓"
	}
	return name + " ↑"
}

func buildBubbleColumnDefs(opts bubbleTableOptions, sortColumn ColumnType, sortDesc bool) []bubbleColumnDef {
	addSort := func(name string, col ColumnType) string {
		return sortIndicator(name, sortColumn, col, sortDesc)
	}

	columns := []bubbleColumnDef{}

	assigneeWidth := bubblePeopleColumnWidth
	if opts.compactAssignee {
		assigneeWidth = 16
	}
	columns = append(columns,
		bubbleColumnDef{tblColType, "T", bubbleTypeColumnWidth, bubbleTypeColumnWidth, 0, lipgloss.NewStyle().Foreground(styles.ColorText), ColIndex},
		bubbleColumnDef{tblColKey, addSort("KEY", ColKey), bubbleKeyColumnWidth, bubbleKeyColumnWidth, 0, lipgloss.NewStyle().Foreground(styles.ColorMauve).Bold(true), ColKey},
		bubbleColumnDef{tblColSummary, addSort("SUMMARY", ColSummary), bubbleSummaryMinWidth, bubbleSummaryMaxWidth, bubbleSummaryFlexWeight, lipgloss.NewStyle().Foreground(styles.ColorText), ColSummary},
		bubbleColumnDef{tblColStatus, addSort("STATUS", ColStatus), bubbleStatusColumnWidth, bubbleStatusColumnWidth, 0, lipgloss.NewStyle().Foreground(styles.ColorText), ColStatus},
		bubbleColumnDef{tblColAssignee, addSort("ASSIGNEE", ColAssignee), assigneeWidth, assigneeWidth, 0, lipgloss.NewStyle().Foreground(styles.ColorTeal), ColAssignee},
	)

	if opts.showPoints {
		columns = append(columns, bubbleColumnDef{
			tblColPoints, addSort("P", ColPoints), bubblePointsColumnWidth, bubblePointsColumnWidth, 0,
			lipgloss.NewStyle().Foreground(styles.ColorText), ColPoints,
		})
	}
	if opts.showReporter {
		columns = append(columns, bubbleColumnDef{
			tblColReporter, addSort("REPORTER", ColReporter), bubblePeopleColumnWidth, bubblePeopleColumnWidth, 0,
			lipgloss.NewStyle().Foreground(styles.ColorPink), ColReporter,
		})
	}
	if opts.showUpdated {
		columns = append(columns, bubbleColumnDef{
			tblColUpdated, addSort("AGO", ColUpdated), bubbleUpdatedColumnWidth, bubbleUpdatedColumnWidth, 0,
			lipgloss.NewStyle().Foreground(styles.ColorYellow), ColUpdated,
		})
	}
	if opts.showBuildFields {
		columns = append(columns,
			bubbleColumnDef{tblColFoundBuild, "FOUND IN BUILD", bubbleBuildColumnWidth, bubbleBuildColumnWidth, 0, lipgloss.NewStyle().Foreground(styles.ColorText), ColIndex},
			bubbleColumnDef{tblColFixedBuild, "FIXED IN BUILD", bubbleBuildColumnWidth, bubbleBuildColumnWidth, 0, lipgloss.NewStyle().Foreground(styles.ColorText), ColIndex},
			bubbleColumnDef{tblColVerifiedBuild, "VERIFIED IN BUILD", bubbleBuildColumnWidth, bubbleBuildColumnWidth, 0, lipgloss.NewStyle().Foreground(styles.ColorText), ColIndex},
		)
	}

	return columns
}

func layoutBubbleColumnDefs(allColumns []bubbleColumnDef, columnOffset, tableMaxWidth int) []table.Column {
	columns := []table.Column{}
	usedWidth := 0

	for i := columnOffset; i < len(allColumns); i++ {
		colDef := allColumns[i]
		numColsAfterAdd := len(columns) + 1
		maxContent := bubbleMaxColumnContentWidth(tableMaxWidth, numColsAfterAdd)

		if usedWidth+colDef.minWidth > maxContent && len(columns) > 0 {
			break
		}

		cellStyle := colDef.style.Copy().PaddingLeft(1).PaddingRight(1)
		col := table.NewColumn(colDef.key, colDef.name, colDef.minWidth).WithStyle(cellStyle)
		columns = append(columns, col)
		usedWidth += colDef.minWidth
	}

	maxContent := bubbleMaxColumnContentWidth(tableMaxWidth, len(columns))
	if usedWidth < maxContent {
		columns = expandFlexibleColumns(allColumns, columnOffset, columns, maxContent-usedWidth)
	}

	return columns
}

func newBubbleTable(columns []table.Column, existingRows []table.Row, focused bool) table.Model {
	return table.New(columns).
		WithRows(existingRows).
		Focused(focused).
		WithRowStyleFunc(tableRowHighlightStyle).
		BorderRounded().
		WithBaseStyle(
			lipgloss.NewStyle().
				Align(lipgloss.Left).
				BorderForeground(styles.ColorBlue).
				Foreground(styles.ColorText),
		).
		WithHeaderVisibility(true)
}

func tableRowHighlightStyle(input table.RowStyleFuncInput) lipgloss.Style {
	if input.IsHighlighted {
		return lipgloss.NewStyle().
			Background(styles.ColorHighlight).
			BorderBackground(styles.ColorHighlight).
			Foreground(styles.ColorText)
	}
	return lipgloss.NewStyle()
}

func expandFlexibleColumns(allColumns []bubbleColumnDef, columnOffset int, columns []table.Column, remaining int) []table.Column {
	if remaining <= 0 || len(columns) == 0 {
		return columns
	}

	type flexSlot struct {
		colIdx int
		minW   int
		maxW   int
		weight int
		extra  int
	}

	var slots []flexSlot
	totalWeight := 0
	for idx := range columns {
		colDef := allColumns[columnOffset+idx]
		if colDef.flexWeight <= 0 || colDef.maxWidth <= colDef.minWidth {
			continue
		}
		slots = append(slots, flexSlot{
			colIdx: idx,
			minW:   colDef.minWidth,
			maxW:   colDef.maxWidth,
			weight: colDef.flexWeight,
		})
		totalWeight += colDef.flexWeight
	}
	if len(slots) == 0 || totalWeight == 0 {
		return columns
	}

	distributed := 0
	for i, slot := range slots {
		add := remaining * slot.weight / totalWeight
		cap := slot.maxW - slot.minW
		if add > cap {
			add = cap
		}
		slots[i].extra = add
		distributed += add
	}

	for leftover := remaining - distributed; leftover > 0; {
		gave := false
		for i, slot := range slots {
			if slots[i].extra < slot.maxW-slot.minW {
				slots[i].extra++
				leftover--
				gave = true
				if leftover == 0 {
					break
				}
			}
		}
		if !gave {
			break
		}
	}

	expanded := make([]table.Column, len(columns))
	for idx := range columns {
		width := allColumns[columnOffset+idx].minWidth
		for _, slot := range slots {
			if slot.colIdx == idx {
				width += slot.extra
				break
			}
		}
		colDef := allColumns[columnOffset+idx]
		expanded[idx] = table.NewColumn(colDef.key, colDef.name, width).WithStyle(colDef.style)
	}
	return expanded
}

func formatTableSummary(issue api.Issue, highlighted bool) string {
	return formatTableSummaryWithFilter(issue, highlighted, "")
}

func formatTableSummaryWithFilter(issue api.Issue, highlighted bool, filter string) string {
	summary := issue.Summary
	if issue.IssueType.Subtask && issue.ParentSummary != "" {
		summary = summary + " - " + issue.ParentSummary
	}
	base := tableSummaryBaseStyle(highlighted)
	if filter == "" {
		return utils.FormatSummaryWithHighlightedBracketsGlobal(summary, base)
	}
	return utils.FormatSummaryWithHighlightedBracketsAndMatchesGlobal(summary, filter, base)
}

func buildIssueRowDataWithFilter(issue api.Issue, opts bubbleTableOptions, now time.Time, highlighted bool, filter string) table.RowData {
	rowData := buildIssueRowData(issue, opts, now, highlighted)
	rowData[tblColSummary] = formatTableSummaryWithFilter(issue, highlighted, filter)
	return rowData
}

func buildIssueRowData(issue api.Issue, opts bubbleTableOptions, now time.Time, highlighted bool) table.RowData {
	rowData := table.RowData{
		tblColType:     TableTypeCell(issue.IssueType),
		tblColKey:      TableKeyCell(issue.Key, issue.Flagged),
		tblColSummary:  formatTableSummary(issue, highlighted),
		tblColStatus:   TableStatusCell(issue.Status),
		tblColAssignee: TableAssigneeCell(issue.Assignee),
	}

	if opts.showPoints {
		rowData[tblColPoints] = TablePointsCell(issue)
	}
	if opts.showReporter {
		rowData[tblColReporter] = TableReporterCell(issue.Reporter)
	}
	if opts.showUpdated {
		rowData[tblColUpdated] = TableUpdatedCell(issue.Updated, now)
	}
	if opts.showBuildFields {
		rowData[tblColFoundBuild] = issueBuildValueCell(issue, issue.FoundInBuild)
		rowData[tblColFixedBuild] = issueBuildValueCell(issue, issue.FixedInBuild)
		rowData[tblColVerifiedBuild] = issueBuildValueCell(issue, issue.VerifiedInBuild)
	}

	return rowData
}

func issueBuildValueCell(issue api.Issue, value string) table.StyledCell {
	issueType := strings.ToLower(strings.TrimSpace(issue.IssueType.Name))
	if issueType != "bug" && !strings.Contains(issueType, "defect") {
		return table.NewStyledCell("", styles.Subtle)
	}
	if strings.TrimSpace(value) == "" {
		return table.NewStyledCell("-", styles.Subtle)
	}
	return table.NewStyledCell(strings.TrimSpace(value), lipgloss.NewStyle().Foreground(styles.ColorText))
}

func SortAPIIssuesByColumn(issues []api.Issue, col ColumnType, desc bool) {
	switch col {
	case ColKey:
		sort.Slice(issues, func(i, j int) bool {
			if desc {
				return issues[i].Key > issues[j].Key
			}
			return issues[i].Key < issues[j].Key
		})
	case ColSummary:
		sort.Slice(issues, func(i, j int) bool {
			if desc {
				return issues[i].Summary > issues[j].Summary
			}
			return issues[i].Summary < issues[j].Summary
		})
	case ColStatus:
		sort.Slice(issues, func(i, j int) bool {
			if desc {
				return issues[i].Status.Name > issues[j].Status.Name
			}
			return issues[i].Status.Name < issues[j].Status.Name
		})
	case ColAssignee:
		sort.Slice(issues, func(i, j int) bool {
			iName, jName := "", ""
			if issues[i].Assignee != nil {
				iName = issues[i].Assignee.DisplayName
			}
			if issues[j].Assignee != nil {
				jName = issues[j].Assignee.DisplayName
			}
			if desc {
				return iName > jName
			}
			return iName < jName
		})
	case ColReporter:
		sort.Slice(issues, func(i, j int) bool {
			if desc {
				return issues[i].Reporter.DisplayName > issues[j].Reporter.DisplayName
			}
			return issues[i].Reporter.DisplayName < issues[j].Reporter.DisplayName
		})
	case ColPoints:
		sort.Slice(issues, func(i, j int) bool {
			iPoints := issues[i].EffectiveStoryPoints()
			jPoints := issues[j].EffectiveStoryPoints()
			if desc {
				return iPoints > jPoints
			}
			return iPoints < jPoints
		})
	case ColUpdated:
		sort.Slice(issues, func(i, j int) bool {
			if desc {
				return issues[i].Updated.After(issues[j].Updated)
			}
			return issues[i].Updated.Before(issues[j].Updated)
		})
	}
}

func sortDashboardIssuesByColumn(issues []DashboardIssue, col ColumnType, desc bool) {
	switch col {
	case ColKey:
		sort.Slice(issues, func(i, j int) bool {
			if desc {
				return issues[i].Issue.Key > issues[j].Issue.Key
			}
			return issues[i].Issue.Key < issues[j].Issue.Key
		})
	case ColSummary:
		sort.Slice(issues, func(i, j int) bool {
			if desc {
				return issues[i].Issue.Summary > issues[j].Issue.Summary
			}
			return issues[i].Issue.Summary < issues[j].Issue.Summary
		})
	case ColStatus:
		sort.Slice(issues, func(i, j int) bool {
			if desc {
				return issues[i].Issue.Status.Name > issues[j].Issue.Status.Name
			}
			return issues[i].Issue.Status.Name < issues[j].Issue.Status.Name
		})
	case ColAssignee:
		sort.Slice(issues, func(i, j int) bool {
			iName, jName := "", ""
			if issues[i].Issue.Assignee != nil {
				iName = issues[i].Issue.Assignee.DisplayName
			}
			if issues[j].Issue.Assignee != nil {
				jName = issues[j].Issue.Assignee.DisplayName
			}
			if desc {
				return iName > jName
			}
			return iName < jName
		})
	case ColReporter:
		sort.Slice(issues, func(i, j int) bool {
			if desc {
				return issues[i].Issue.Reporter.DisplayName > issues[j].Issue.Reporter.DisplayName
			}
			return issues[i].Issue.Reporter.DisplayName < issues[j].Issue.Reporter.DisplayName
		})
	case ColUpdated:
		sort.Slice(issues, func(i, j int) bool {
			if desc {
				return issues[i].Issue.Updated.After(issues[j].Issue.Updated)
			}
			return issues[i].Issue.Updated.Before(issues[j].Issue.Updated)
		})
	}
}

func buildIssueRows(issues []api.Issue, opts bubbleTableOptions, highlightIndex int, now time.Time) []table.Row {
	return buildIssueRowsWithFilter(issues, opts, highlightIndex, now, "")
}

func buildIssueRowsWithFilter(issues []api.Issue, opts bubbleTableOptions, highlightIndex int, now time.Time, filter string) []table.Row {
	rows := make([]table.Row, len(issues))
	for i, issue := range issues {
		rows[i] = table.NewRow(buildIssueRowDataWithFilter(issue, opts, now, i == highlightIndex, filter))
	}
	return rows
}

func buildDashboardRows(issues []DashboardIssue, opts bubbleTableOptions, highlightIndex int, now time.Time) []table.Row {
	rows := make([]table.Row, len(issues))
	for i, dashIssue := range issues {
		rows[i] = table.NewRow(buildIssueRowData(dashIssue.Issue, opts, now, i == highlightIndex))
	}
	return rows
}

func clampHighlightedRow(index, total int) int {
	if index < 0 {
		return 0
	}
	if index >= total && total > 0 {
		return total - 1
	}
	return index
}
