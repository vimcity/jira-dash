package messages

import "github.com/vimcity/jira-dash/internal/api"

// Message types for the Issues screen
// These messages are sent through Bubble Tea's Update() function to communicate events
// Shared messages package prevents import cycles between screens and screens/issues

type IssuesLoadedMsg struct {
	Issues []api.Issue
	Err    error
}

type SubtasksLoadedMsg struct {
	ParentKey string
	Subtasks  []api.Issue
	Err       error
}

type TransitionsLoadedMsg struct {
	IssueKey    string
	Transitions []api.Transition
	Err         error
}

type IssueTransitionedMsg struct {
	Issue *api.Issue
	Err   error
}

type IssueResolvedMsg struct {
	Issue *api.Issue
	Err   error
}

type SubtaskCreatedMsg struct {
	Subtask *api.Issue
	Err     error
}

type SubtaskAssignedMsg struct {
	Subtask *api.Issue
	Err     error
}

type SubtaskDeletedMsg struct {
	IssueKey string
	Err      error
}

type SubtaskRenamedMsg struct {
	Subtask *api.Issue
	Err     error
}

type IssueSearchedMsg struct {
	Issue *api.Issue
	Err   error
}

type IssueAssignedMsg struct {
	Issue *api.Issue
	Err   error
}

type IssueClonedMsg struct {
	Issue *api.Issue
	Err   error
}

type JQLSearchedMsg struct {
	Issues []api.Issue
	Err    error
}

// IssueUpdatedMsg is broadcast when any field of an issue is successfully updated
// via the issue detail view (title, description, assignee, labels, story points, etc.).
// Dashboard and Issues screens handle this to update their local lists without a full reload.
type IssueUpdatedMsg struct {
	Issue *api.Issue // The full updated issue returned from the API
}

type IssueFlaggedMsg struct {
	Issue *api.Issue
	Err   error
}

// ScheduledRefreshMsg is broadcast at the configured weekday refresh time to reload all data
// All screens receive this message to refresh their data in the background
type ScheduledRefreshMsg struct{}

// LinkedIssuesLoadedMsg is sent when linked issues are successfully loaded
type LinkedIssuesLoadedMsg struct {
	LinkedIssues []api.IssueLink
	Err          error
}

// IssueLinkedMsg is sent when two issues are successfully linked
type IssueLinkedMsg struct {
	Issue *api.Issue // The full updated issue with linked issues
	Err   error
}

// IssueUnlinkedMsg is sent when a link between issues is successfully removed
type IssueUnlinkedMsg struct {
	IssueKey       string
	LinkedIssueKey string
	Err            error
}
