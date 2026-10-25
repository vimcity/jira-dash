package issue_detail

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (d *IssueDetail) handleSubtaskInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Only handle "create" mode (assign mode uses autocomplete)
	if d.subtaskInputMode != "create" {
		return d, nil
	}

	// Handle special key commands
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "esc":
			d.subtaskInputMode = ""
			d.subtaskCreateInput.Reset()
			return d, nil
		case "enter":
			if d.issue != nil && d.subtaskCreateInput.Value() != "" {
				summary := d.subtaskCreateInput.Value()
				d.subtaskInputMode = ""
				d.subtaskCreateInput.Reset()
				return d, d.createSubtask(d.issue.Key, summary)
			}
			return d, nil
		}
	}

	// Forward all messages (including mouse events) to text input widget
	var cmd tea.Cmd
	d.subtaskCreateInput, cmd = d.subtaskCreateInput.Update(msg)
	return d, cmd
}
