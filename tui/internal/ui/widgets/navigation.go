package widgets

/*
NAVIGATION HELPERS

Reusable keybinding definitions shared between Dashboard and Issues screens.
*/

// CommonKeyBindings returns standard keybindings used across screens.
func CommonKeyBindings() []KeyBinding {
	return []KeyBinding{
		{"↑↓/j/k", "Nav"},
		{"u/d", "Half Page"},
		{"g/G", "Top/Bottom"},
		{"h/l", "Left/Right"},
		{"Enter", "Open"},
		{"c", "Copy Key"},
		{"C", "Copy Link"},
	}
}

// DashboardKeyBindings returns keybindings specific to dashboard.
func DashboardKeyBindings() []KeyBinding {
	bindings := CommonKeyBindings()
	bindings = append(bindings,
		KeyBinding{"v", "View Details"},
		KeyBinding{"s", "Subtasks"},
		KeyBinding{"m", "Status"},
		KeyBinding{"K", "Clone"},
		KeyBinding{"t", "Toggle View"},
		KeyBinding{"/", "Filter"},
		KeyBinding{"F", "Flag"},
		KeyBinding{"x", "Clear Filters"},
		KeyBinding{"S", "Sort"},
		KeyBinding{"r", "Reload"},
	)
	return bindings
}

// IssuesKeyBindings returns keybindings specific to issues screen.
func IssuesKeyBindings() []KeyBinding {
	bindings := CommonKeyBindings()
	bindings = append(bindings,
		KeyBinding{"v", "View Details"},
		KeyBinding{"a", "Assign"},
		KeyBinding{"s", "Subtasks"},
		KeyBinding{"m", "Status"},
		KeyBinding{"K", "Clone"},
		KeyBinding{"f", "Filter"},
		KeyBinding{"F", "Flag"},
		KeyBinding{"x", "Clear"},
		KeyBinding{"/i", "Search ID"},
		KeyBinding{"J", "JQL Query"},
		KeyBinding{"e", "Edit JQL"},
		KeyBinding{"S", "Sort (cycle columns)"},
		KeyBinding{"R", "Reverse sort"},
		KeyBinding{"r", "Reload"},
		KeyBinding{"n", "Load More"},
	)
	return bindings
}
