package issue_detail

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/ui/messages"
	"github.com/vimcity/jira-dash/internal/ui/widgets"
)

// HasSubtasksModal reports whether the detail view owns the subtask modal.
func (d *IssueDetail) HasSubtasksModal() bool {
	return d.subtasksModal != nil && d.subtasksModal.IsVisible()
}

// HandleSubtasksMessage routes widget commands and results to the detail view's
// subtask modal instead of the parent screen.
func (d *IssueDetail) HandleSubtasksMessage(msg tea.Msg) (tea.Cmd, bool) {
	if !d.HasSubtasksModal() {
		return nil, false
	}

	switch msg := msg.(type) {
	case widgets.LoadSubtasksCmd:
		if msg.ParentKey != d.subtasksModal.GetParentKey() {
			return nil, true
		}
		return d.loadSubtasks(msg.ParentKey), true
	case widgets.CreateSubtaskCmd:
		if msg.ParentKey != d.subtasksModal.GetParentKey() {
			return nil, true
		}
		return d.createSubtask(msg.ParentKey, msg.Summary), true
	case widgets.AssignSubtaskCmd:
		return d.assignSubtask(msg.IssueKey, msg.Assignee), true
	case widgets.DeleteSubtaskCmd:
		return d.deleteSubtask(msg.IssueKey), true
	case widgets.RenameSubtaskCmd:
		return func() tea.Msg {
			subtask, err := d.apiClient.UpdateIssueSummary(msg.IssueKey, msg.NewSummary)
			return messages.SubtaskRenamedMsg{Subtask: subtask, Err: err}
		}, true
	case widgets.LoadTransitionsCmd:
		return func() tea.Msg {
			transitions, err := d.apiClient.GetTransitions(msg.IssueKey)
			return messages.TransitionsLoadedMsg{IssueKey: msg.IssueKey, Transitions: transitions, Err: err}
		}, true
	case widgets.TransitionIssueCmd:
		return func() tea.Msg {
			issue, err := d.apiClient.TransitionIssue(msg.IssueKey, msg.TransitionID)
			return messages.IssueTransitionedMsg{Issue: issue, Err: err}
		}, true
	case messages.SubtasksLoadedMsg:
		// Consume stale results without forwarding them to a different modal.
		if msg.ParentKey == d.subtasksModal.GetParentKey() && msg.Err == nil {
			d.subtasksModal.SetSubtasks(msg.Subtasks)
		}
		return nil, true
	case messages.SubtaskCreatedMsg:
		if msg.Err == nil && msg.Subtask != nil &&
			(msg.Subtask.ParentKey == "" || msg.Subtask.ParentKey == d.subtasksModal.GetParentKey()) {
			d.subtasksModal.AddSubtask(msg.Subtask)
		}
		return nil, true
	case messages.SubtaskAssignedMsg:
		if msg.Err == nil && msg.Subtask != nil {
			d.subtasksModal.UpdateSubtask(msg.Subtask)
		}
		return nil, true
	case messages.SubtaskDeletedMsg:
		if msg.Err == nil {
			d.subtasksModal.DeleteSubtask(msg.IssueKey)
		}
		return nil, true
	case messages.SubtaskRenamedMsg:
		if msg.Err == nil && msg.Subtask != nil {
			d.subtasksModal.UpdateSubtask(msg.Subtask)
		}
		return nil, true
	case messages.TransitionsLoadedMsg:
		if msg.Err == nil {
			d.subtasksModal.SetTransitions(msg.Transitions)
		}
		return nil, true
	case messages.IssueTransitionedMsg:
		if msg.Err == nil && msg.Issue != nil {
			d.subtasksModal.UpdateSubtask(msg.Issue)
		}
		d.subtasksModal.ClearOperationLoading()
		return nil, true
	case widgets.AutocompleteSelectedMsg, widgets.AutocompleteCancelledMsg:
		return d.subtasksModal.UpdateWithMsg(msg), true
	}

	return nil, false
}
