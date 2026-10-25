package issues

import (
	tea "github.com/charmbracelet/bubbletea"
)

// handleFilterModalInput processes keyboard input for the filter modal
func (i *Issues) handleFilterModalInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		i.showFilterModal = false
		i.filterMode = ""
		i.filterInputValue = ""
		i.searchHistory.Reset()
		return i, nil

	case "ctrl+up":
		// Navigate to older search history
		i.searchHistory.SetValue(i.filterInputValue)
		i.searchHistory.HandleUp()
		i.filterInputValue = i.searchHistory.GetValue()
		return i, nil

	case "ctrl+down":
		// Navigate to newer search history
		i.searchHistory.HandleDown()
		i.filterInputValue = i.searchHistory.GetValue()
		return i, nil

	case "tab", "shift+tab", "down", "up":
		// Cycle through text filter modes
		direction := 1
		if msg.String() == "shift+tab" || msg.String() == "up" {
			direction = -1
		}

		modes := []string{"summary", "status", "issueType", "assignee", "reporter", "labels"}
		currentIdx := 0
		for idx, mode := range modes {
			if mode == i.filterMode {
				currentIdx = idx
				break
			}
		}

		nextIdx := (currentIdx + direction + len(modes)) % len(modes)
		i.filterMode = modes[nextIdx]

		// Load the current value for the new mode
		switch i.filterMode {
		case "summary":
			i.filterInputValue = i.filterValue
		case "status":
			i.filterInputValue = i.statusFilter
		case "issueType":
			i.filterInputValue = i.issueTypeFilter
		case "assignee":
			i.filterInputValue = i.assigneeFilter
		case "reporter":
			i.filterInputValue = i.reporterFilter
		case "labels":
			i.filterInputValue = i.labelsFilter
		}
		return i, nil

	case "enter":
		// Save to search history
		if i.filterInputValue != "" {
			i.searchHistory.SetValue(i.filterInputValue)
			i.searchHistory.HandleEnter()
		}

		// Apply filter based on current mode
		switch i.filterMode {
		case "summary":
			i.filterValue = i.filterInputValue
		case "status":
			i.statusFilter = i.filterInputValue
		case "issueType":
			i.issueTypeFilter = i.filterInputValue
		case "assignee":
			i.assigneeFilter = i.filterInputValue
		case "reporter":
			i.reporterFilter = i.filterInputValue
		case "labels":
			i.labelsFilter = i.filterInputValue
		}
		i.applyFilters()
		i.showFilterModal = false
		i.filterInputValue = ""
		i.filterMode = ""
		i.searchHistory.Reset()
		return i, nil

	case "backspace":
		if i.filterMode != "" {
			i.searchHistory.SetValue(i.filterInputValue)
			i.searchHistory.HandleBackspace()
			i.filterInputValue = i.searchHistory.GetValue()
		}

	default:
		if i.filterMode != "" && len(msg.String()) == 1 {
			i.searchHistory.SetValue(i.filterInputValue)
			i.searchHistory.HandleChar(msg.String())
			i.filterInputValue = i.searchHistory.GetValue()
		}
	}
	return i, nil
}
