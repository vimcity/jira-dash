package screens

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rgaur/jira-tui/internal/api"
	"github.com/rgaur/jira-tui/internal/ui/messages"
	"github.com/rgaur/jira-tui/internal/ui/widgets"
)

// IssueWidgetEnv holds shared dependencies for widget command handling.
type IssueWidgetEnv struct {
	Client             *api.Client
	SubtasksModal      *widgets.SubtasksModal
	TransitionModal    *widgets.TransitionModal
	ResolveDefectModal *widgets.ResolveDefectModal
	Notification       *widgets.Notification
	Width              int
	SelectedIssue      func() *api.Issue
}

func CmdLoadSubtasks(client *api.Client, parentKey string) tea.Cmd {
	return func() tea.Msg {
		subtasks, err := client.GetSubtasks(parentKey)
		return messages.SubtasksLoadedMsg{
			ParentKey: parentKey,
			Subtasks:  subtasks,
			Err:       err,
		}
	}
}

func CmdCreateSubtask(client *api.Client, modal *widgets.SubtasksModal, parentKey, summary string) tea.Cmd {
	spinnerCmd := modal.SetOperationLoading("Creating subtask...")
	createCmd := func() tea.Msg {
		subtask, err := client.CreateSubtask(parentKey, summary)
		return messages.SubtaskCreatedMsg{Subtask: subtask, Err: err}
	}
	return tea.Batch(spinnerCmd, createCmd)
}

func CmdAssignSubtask(client *api.Client, modal *widgets.SubtasksModal, issueKey, assignee string) tea.Cmd {
	spinnerCmd := modal.SetOperationLoading("Assigning...")
	assignCmd := func() tea.Msg {
		issue, err := client.UpdateIssueAssignee(issueKey, assignee)
		return messages.SubtaskAssignedMsg{Subtask: issue, Err: err}
	}
	return tea.Batch(spinnerCmd, assignCmd)
}

func CmdDeleteSubtask(client *api.Client, modal *widgets.SubtasksModal, issueKey string) tea.Cmd {
	spinnerCmd := modal.SetOperationLoading("Deleting...")
	deleteCmd := func() tea.Msg {
		err := client.DeleteIssue(issueKey)
		return messages.SubtaskDeletedMsg{IssueKey: issueKey, Err: err}
	}
	return tea.Batch(spinnerCmd, deleteCmd)
}

func CmdRenameSubtask(client *api.Client, modal *widgets.SubtasksModal, issueKey, summary string) tea.Cmd {
	spinnerCmd := modal.SetOperationLoading("Renaming subtask...")
	renameCmd := func() tea.Msg {
		issue, err := client.UpdateIssueSummary(issueKey, summary)
		return messages.SubtaskRenamedMsg{Subtask: issue, Err: err}
	}
	return tea.Batch(spinnerCmd, renameCmd)
}

func CmdLoadTransitions(client *api.Client, issueKey string) tea.Cmd {
	return func() tea.Msg {
		transitions, err := client.GetTransitions(issueKey)
		return messages.TransitionsLoadedMsg{
			IssueKey:    issueKey,
			Transitions: transitions,
			Err:         err,
		}
	}
}

func CmdTransitionIssue(client *api.Client, modal *widgets.SubtasksModal, issueKey, transitionID string) tea.Cmd {
	spinnerCmd := modal.SetOperationLoading("Updating status...")
	transitionCmd := func() tea.Msg {
		issue, err := client.TransitionIssue(issueKey, transitionID)
		return messages.IssueTransitionedMsg{Issue: issue, Err: err}
	}
	return tea.Batch(spinnerCmd, transitionCmd)
}

func CmdTransitionIssueDirect(client *api.Client, issueKey, transitionID string) tea.Cmd {
	return func() tea.Msg {
		issue, err := client.TransitionIssue(issueKey, transitionID)
		return messages.IssueTransitionedMsg{Issue: issue, Err: err}
	}
}

func CmdTransitionIssueFromModal(env IssueWidgetEnv, msg widgets.TransitionIssueFromModalCmd) tea.Cmd {
	issue := env.SelectedIssue()
	if issue != nil && issue.Key == msg.IssueKey {
		if form, ok := FindTransitionForm(issue, msg.TransitionName, msg.ToStatusName); ok {
			env.ResolveDefectModal.SetWidth(env.Width)
			return env.ResolveDefectModal.Show(issue, msg.TransitionID, FormatTransitionLabel(msg.TransitionName, msg.ToStatusName), form)
		}
	}
	return CmdTransitionIssueDirect(env.Client, msg.IssueKey, msg.TransitionID)
}

func CmdLoadResolveDefectMetadata(client *api.Client, issueKey string) tea.Cmd {
	return tea.Batch(
		func() tea.Msg {
			versions, err := client.GetAvailableFixVersions(issueKey)
			return ResolveDefectVersionsLoadedMsg{Versions: versions, Err: err}
		},
		func() tea.Msg {
			resolutions, err := client.GetResolutions()
			return ResolveDefectResolutionsLoadedMsg{Resolutions: resolutions, Err: err}
		},
	)
}

func CmdResolveDefectFromModal(client *api.Client, modal *widgets.ResolveDefectModal, msg widgets.ResolveDefectFromModalCmd) tea.Cmd {
	modal.SetSubmitting(true)
	return func() tea.Msg {
		versionIDs := []string{}
		if msg.VersionID != "" {
			versionIDs = append(versionIDs, msg.VersionID)
		} else if msg.VersionName != "" {
			version, err := client.CreateFixVersion(msg.IssueKey, msg.VersionName)
			if err != nil {
				return messages.IssueResolvedMsg{Err: err}
			}
			versionIDs = append(versionIDs, version.ID)
		}
		issue, err := client.ResolveDefect(msg.IssueKey, msg.TransitionID, msg.Resolution, msg.FixedInBuild, msg.Comment, versionIDs)
		return messages.IssueResolvedMsg{Issue: issue, Err: err}
	}
}

func HandleResolveDefectVersionsLoaded(modal *widgets.ResolveDefectModal, notif *widgets.Notification, msg ResolveDefectVersionsLoadedMsg) tea.Cmd {
	if msg.Err == nil {
		modal.SetFixVersions(msg.Versions)
		return nil
	}
	modal.Hide()
	return notif.Show("Failed to load fix versions: "+msg.Err.Error(), widgets.NotificationError)
}

func HandleResolveDefectResolutionsLoaded(modal *widgets.ResolveDefectModal, notif *widgets.Notification, msg ResolveDefectResolutionsLoadedMsg) tea.Cmd {
	if msg.Err == nil {
		modal.SetResolutions(msg.Resolutions)
		return nil
	}
	modal.Hide()
	return notif.Show("Failed to load resolutions: "+msg.Err.Error(), widgets.NotificationError)
}

func HandleSubtasksLoaded(modal *widgets.SubtasksModal, msg messages.SubtasksLoadedMsg) {
	if msg.Err == nil {
		modal.SetSubtasks(msg.Subtasks)
	}
}

func HandleTransitionsLoaded(subtasksModal *widgets.SubtasksModal, transitionModal *widgets.TransitionModal, msg messages.TransitionsLoadedMsg) {
	if msg.Err != nil {
		return
	}
	if subtasksModal.IsVisible() {
		subtasksModal.SetTransitions(msg.Transitions)
	} else if transitionModal.IsVisible() {
		transitionModal.SetTransitions(msg.Transitions)
	}
}

func HandleSubtaskCreated(modal *widgets.SubtasksModal, notif *widgets.Notification, msg messages.SubtaskCreatedMsg) tea.Cmd {
	modal.ClearOperationLoading()
	if msg.Err != nil {
		return notif.Show("Failed to create subtask: "+msg.Err.Error(), widgets.NotificationError)
	}
	if msg.Subtask != nil {
		modal.AddSubtask(msg.Subtask)
		return notif.Show("Subtask created successfully", widgets.NotificationSuccess)
	}
	return nil
}

func HandleSubtaskAssigned(modal *widgets.SubtasksModal, notif *widgets.Notification, msg messages.SubtaskAssignedMsg, reloadSubtasks bool) tea.Cmd {
	modal.ClearOperationLoading()
	if msg.Err != nil {
		return notif.Show("Failed to assign subtask: "+msg.Err.Error(), widgets.NotificationError)
	}
	if msg.Subtask != nil {
		if reloadSubtasks {
			parentKey := modal.GetParentKey()
			return tea.Batch(
				notif.Show("Subtask assigned successfully", widgets.NotificationSuccess),
				func() tea.Msg { return widgets.LoadSubtasksCmd{ParentKey: parentKey} },
			)
		}
		modal.UpdateSubtask(msg.Subtask)
		return notif.Show("Subtask assigned successfully", widgets.NotificationSuccess)
	}
	return nil
}

func HandleSubtaskDeleted(modal *widgets.SubtasksModal, notif *widgets.Notification, msg messages.SubtaskDeletedMsg) tea.Cmd {
	modal.ClearOperationLoading()
	if msg.Err != nil {
		return notif.Show("Failed to delete subtask: "+msg.Err.Error(), widgets.NotificationError)
	}
	modal.DeleteSubtask(msg.IssueKey)
	return notif.Show("Subtask deleted successfully", widgets.NotificationSuccess)
}

func HandleSubtaskRenamed(modal *widgets.SubtasksModal, notif *widgets.Notification, msg messages.SubtaskRenamedMsg) tea.Cmd {
	modal.ClearOperationLoading()
	if msg.Err != nil {
		return notif.Show("Failed to rename subtask: "+msg.Err.Error(), widgets.NotificationError)
	}
	if msg.Subtask != nil {
		parentKey := modal.GetParentKey()
		return tea.Batch(
			notif.Show("Subtask renamed successfully", widgets.NotificationSuccess),
			func() tea.Msg { return widgets.LoadSubtasksCmd{ParentKey: parentKey} },
		)
	}
	return nil
}

func HandleIssueResolved(modal *widgets.ResolveDefectModal, notif *widgets.Notification, msg messages.IssueResolvedMsg, errPrefix string) tea.Cmd {
	modal.SetSubmitting(false)
	if msg.Err != nil {
		if errPrefix == "" {
			errPrefix = "Failed to transition issue"
		}
		return notif.Show(errPrefix+": "+msg.Err.Error(), widgets.NotificationError)
	}
	modal.Hide()
	if msg.Issue != nil {
		return notif.Show("Defect resolved", widgets.NotificationSuccess)
	}
	return nil
}
