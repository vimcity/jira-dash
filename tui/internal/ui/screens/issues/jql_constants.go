package issues

// jqlSuggestionMaxLines caps autocomplete rows and the reserved dropdown slot height so the JQL
// modal stays a constant height while centered (avoids overlay jitter).
const jqlSuggestionMaxLines = 7

// JQL autocomplete data

var jqlFields = []string{
	// Most commonly used fields first
	"project", "summary", "status", "assignee", "type", "issuetype",
	"priority", "reporter", "created", "updated", "description",
	// Sprint and epic fields
	"sprint", "epic", "epicLink",
	// Labels and components
	"labels", "component",
	// Dates and versions
	"resolved", "due", "fixVersion", "affectedVersion",
	// Other fields
	"key", "parent", "subtasks", "resolution", "creator",
	"voter", "watcher", "comment",
}

var jqlOperators = []string{
	// Most common operators (use these for fields and functions)
	"=", "!=", "IN", "NOT IN",
	// Text search operators
	"~", "!~",
	// Comparison operators
	">", "<", ">=", "<=",
	// Null/Empty checks (use with NULL or EMPTY keywords)
	"IS", "IS NOT", "IS EMPTY", "IS NOT EMPTY",
	// Historical operators
	"WAS", "WAS IN", "WAS NOT", "WAS NOT IN", "CHANGED",
}

var jqlFunctions = []string{
	// Most commonly used functions first
	"currentUser()", "openSprints()", "now()",
	// Sprint functions
	"closedSprints()", "futureSprints()",
	// Date functions
	"startOfDay()", "startOfWeek()", "startOfMonth()", "startOfYear()",
	"endOfDay()", "endOfWeek()", "endOfMonth()", "endOfYear()",
	// Other functions
	"membersOf()",
}

var jqlKeywords = []string{
	"AND", "OR", "NOT", "ORDER BY", "ASC", "DESC",
}

var jqlCommonValues = []string{
	// Special values (use with IS operator)
	"EMPTY", "NULL",
	// Issue types
	"Story", "Bug", "Spike", "Task", "Epic", "Subtask",
	// Status values
	"\"To Do\"", "\"In Progress\"", "Done", "Blocked",
	// Priority values
	"High", "Medium", "Low", "Highest", "Lowest",
}
