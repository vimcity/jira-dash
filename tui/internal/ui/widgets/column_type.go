package widgets

// ColumnType identifies a column in issue/dashboard tables.
type ColumnType int

const (
	ColIndex ColumnType = iota
	ColKey
	ColSummary
	ColStatus
	ColAssignee
	ColReporter
	ColPoints
	ColUpdated
	ColSection // Dashboard section labels (Assigned/Created)
)
