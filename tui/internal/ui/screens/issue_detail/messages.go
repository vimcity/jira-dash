package issue_detail

import "github.com/vimcity/jira-dash/internal/api"

// Local message types for IssueDetail screen
// These are internal to the issue_detail package and not shared with other screens

type issueDetailLoadedMsg struct {
	issue *api.Issue
	err   error
}

type attachmentPreviewLoadedMsg struct {
	name string
	data []byte
	err  error
}

type commentsLoadedMsg struct {
	comments []api.Comment
	err      error
}

type commentAddedMsg struct {
	comment *api.Comment
	err     error
}

type issueUpdatedMsg struct {
	issue *api.Issue
	err   error
}

type editableFieldsLoadedMsg struct {
	fields []api.EditableField
	err    error
}

type fixVersionsLoadedMsg struct {
	issueKey string
	versions []api.Version
	err      error
}

type labelsLoadedMsg struct {
	labels []string
	err    error
}

type componentsLoadedMsg struct {
	issueKey   string
	components []api.Component
	err        error
}

type epicListRow struct {
	Key    string
	Name   string
	Status string
}

type epicsLoadedMsg struct {
	issueKey string
	epics    []epicListRow
	err      error
}

type sprintsLoadedMsg struct {
	sprints []api.Sprint
	err     error
}

type sprintUpdatedMsg struct {
	issue *api.Issue
	err   error
}

type linkTypesLoadedMsg struct {
	choices []string
	err     error
}
