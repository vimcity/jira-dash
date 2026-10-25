package issue_detail

import (
	tea "github.com/charmbracelet/bubbletea"
)

func (d *IssueDetail) handleCommentInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle special key commands
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "esc":
			// Cancel comment input
			d.showCommentInput = false
			d.commentInput.Reset()
			return d, nil
		case "ctrl+s":
			// Ctrl+S submits the comment
			if d.issue != nil && d.commentInput.Value() != "" {
				comment := d.commentInput.Value()
				d.commentInput.Reset()
				d.showCommentInput = false
				cmd := d.addComment(d.issue.Key, comment)
				return d, cmd
			}
			return d, nil
		}
	}

	// Forward all messages (including mouse events) to the textarea widget
	var cmd tea.Cmd
	d.commentInput, cmd = d.commentInput.Update(msg)
	return d, cmd
}
