package issue_detail

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (d *IssueDetail) handleEditInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// For points edit, use single digit number input only
	if d.editMode == "points" {
		switch msg.String() {
		case "esc":
			d.editMode = ""
			d.editInputValue = ""
			return d, nil
		case "enter":
			// Enter saves points
			if d.issue != nil && d.editInputValue != "" {
				value := d.editInputValue
				d.editMode = ""
				d.editInputValue = ""
				cmd := d.updateIssueField(d.issue.Key, "story_points", value)
				return d, cmd
			}
			return d, nil
		case "backspace":
			if len(d.editInputValue) > 0 {
				d.editInputValue = d.editInputValue[:len(d.editInputValue)-1]
			}
		default:
			// Only allow single digits (0-9)
			if len(msg.String()) == 1 && msg.String() >= "0" && msg.String() <= "9" {
				// Only allow single digit
				if len(d.editInputValue) < 1 {
					d.editInputValue += msg.String()
				}
			}
		}
		return d, nil
	}

	// For title edit, use the rich single-line TextInput widget
	if d.editMode == "title" {
		switch msg.String() {
		case "esc":
			d.editMode = ""
			d.titleEditor.Reset()
			return d, nil
		case "enter":
			// Enter saves title
			if d.issue != nil {
				value := d.titleEditor.Value()
				if value != "" {
					d.editMode = ""
					d.titleEditor.Reset()
					cmd := d.updateIssueField(d.issue.Key, "summary", value)
					return d, cmd
				}
			}
			return d, nil
		default:
			// Forward all other keys to the rich text input
			var cmd tea.Cmd
			d.titleEditor, cmd = d.titleEditor.Update(msg)
			return d, cmd
		}
	}

	// For description edit, use textarea component
	if d.editMode == "description" {
		switch msg.String() {
		case "esc":
			d.editMode = ""
			d.descriptionEditor.Blur()
			return d, nil
		case "ctrl+s":
			// Ctrl+S saves description
			if d.issue != nil {
				value := d.descriptionEditor.Value()
				d.descriptionEditor.Blur()
				cmd := d.updateIssueField(d.issue.Key, d.editMode, value)
				return d, cmd
			}
			return d, nil
		case "alt+up":
			// Scroll up by moving cursor up several lines
			var cmd tea.Cmd
			for i := 0; i < 5; i++ {
				d.descriptionEditor, cmd = d.descriptionEditor.Update(tea.KeyMsg{Type: tea.KeyUp})
			}
			return d, cmd
		case "alt+down":
			// Scroll down by moving cursor down several lines
			var cmd tea.Cmd
			for i := 0; i < 5; i++ {
				d.descriptionEditor, cmd = d.descriptionEditor.Update(tea.KeyMsg{Type: tea.KeyDown})
			}
			return d, cmd
		default:
			// Forward all other keys to textarea
			var cmd tea.Cmd
			d.descriptionEditor, cmd = d.descriptionEditor.Update(msg)
			return d, cmd
		}
	}

	// For other fields (assignee, labels), use single-line input
	switch msg.String() {
	case "esc":
		d.editMode = ""
		d.editInputValue = ""
		return d, nil
	case "enter":
		if d.issue != nil && d.editInputValue != "" {
			cmd := d.updateIssueField(d.issue.Key, d.editMode, d.editInputValue)
			return d, cmd
		}
		return d, nil
	case "backspace":
		if len(d.editInputValue) > 0 {
			d.editInputValue = d.editInputValue[:len(d.editInputValue)-1]
		}
	default:
		if len(msg.String()) == 1 {
			d.editInputValue += msg.String()
		}
	}
	return d, nil
}
