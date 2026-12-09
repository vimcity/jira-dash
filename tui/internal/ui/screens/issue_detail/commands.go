package issue_detail

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/cache"
	"github.com/vimcity/jira-dash/internal/logging"
	"github.com/vimcity/jira-dash/internal/ui/messages"
)

// Command functions that return tea.Cmd for async API operations

// loadIssue loads issue details from the API
func (d *IssueDetail) loadIssue(issueKey string) tea.Cmd {
	return func() tea.Msg {
		issue, err := d.apiClient.GetIssue(issueKey)
		return issueDetailLoadedMsg{issue: issue, err: err}
	}
}

// loadAttachmentPreview downloads and caches an attachment, then returns the
// raw data for inline rendering.
func (d *IssueDetail) loadAttachmentPreview(attachment api.Attachment) tea.Cmd {
	return func() tea.Msg {
		data, err := d.apiClient.DownloadAttachment(attachment.ContentURL)
		if err == nil {
			hash := cache.Hash(data)
			d.attachmentCachePaths[d.attachmentsCursor] = d.attachmentCache.Path(hash, attachment.MimeType)
			_ = d.attachmentCache.Store(hash, attachment.MimeType, data)
		}
		return attachmentPreviewLoadedMsg{name: attachment.Filename, data: data, err: err}
	}
}

func (d *IssueDetail) loadComments(issueKey string) tea.Cmd {
	return func() tea.Msg {
		comments, err := d.apiClient.GetComments(issueKey)
		return commentsLoadedMsg{comments: comments, err: err}
	}
}

// addComment adds a new comment to an issue
func (d *IssueDetail) addComment(issueKey, comment string) tea.Cmd {
	return func() tea.Msg {
		newComment, err := d.apiClient.AddComment(issueKey, comment)
		return commentAddedMsg{comment: newComment, err: err}
	}
}

// updateIssueField updates a specific field of an issue
func (d *IssueDetail) updateIssueField(issueKey, field, value string) tea.Cmd {
	logging.DebugLog("issue update started key=%s field=%s", issueKey, field)
	return func() tea.Msg {
		var issue *api.Issue
		var err error

		switch field {
		case "assignee":
			issue, err = d.apiClient.UpdateIssueAssignee(issueKey, value)
		case "labels":
			// Parse comma-separated labels
			labels := []string{}
			if value != "" {
				rawLabels := strings.Split(value, ",")
				for _, label := range rawLabels {
					trimmed := strings.TrimSpace(label)
					if trimmed != "" {
						labels = append(labels, trimmed)
					}
				}
			}
			issue, err = d.apiClient.UpdateIssueLabels(issueKey, labels)
		case "description":
			issue, err = d.apiClient.UpdateIssueDescription(issueKey, value)
		case "story_points":
			issue, err = d.apiClient.UpdateIssueStoryPoints(issueKey, value)
		case "summary":
			issue, err = d.apiClient.UpdateIssueSummary(issueKey, value)
		default:
			// For other fields, we need to add backend support
			err = fmt.Errorf("updating %s is not yet implemented", field)
		}

		if err != nil {
			logging.DebugLog("issue update failed key=%s field=%s error=%q", issueKey, field, err.Error())
		} else {
			logging.DebugLog("issue update succeeded key=%s field=%s", issueKey, field)
		}
		return issueUpdatedMsg{issue: issue, err: err}
	}
}

// loadSubtasks loads subtasks for a parent issue
func (d *IssueDetail) loadSubtasks(issueKey string) tea.Cmd {
	return func() tea.Msg {
		subtasks, err := d.apiClient.GetSubtasks(issueKey)
		return messages.SubtasksLoadedMsg{ParentKey: issueKey, Subtasks: subtasks, Err: err}
	}
}

// createSubtask creates a new subtask for a parent issue
func (d *IssueDetail) createSubtask(parentKey, summary string) tea.Cmd {
	return func() tea.Msg {
		subtask, err := d.apiClient.CreateSubtask(parentKey, summary)
		return messages.SubtaskCreatedMsg{Subtask: subtask, Err: err}
	}
}

// deleteSubtask deletes a subtask
func (d *IssueDetail) deleteSubtask(issueKey string) tea.Cmd {
	return func() tea.Msg {
		err := d.apiClient.DeleteIssue(issueKey)
		return messages.SubtaskDeletedMsg{IssueKey: issueKey, Err: err}
	}
}

// assignSubtask assigns a subtask to a user
func (d *IssueDetail) assignSubtask(issueKey, assignee string) tea.Cmd {
	return func() tea.Msg {
		subtask, err := d.apiClient.UpdateIssueAssignee(issueKey, assignee)
		return messages.SubtaskAssignedMsg{Subtask: subtask, Err: err}
	}
}
