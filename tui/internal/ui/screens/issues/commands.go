package issues

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/sprintscope"
	"github.com/vimcity/jira-dash/internal/ui/messages"
)

// Command functions that return tea.Cmd for async operations
// These functions are called from Update() and return commands that generate messages

// loadIssues fetches issues from the API with pagination.
// When the open-sprint filter is active, loads via JQL instead of the default project query.
func (i *Issues) loadIssues() tea.Cmd {
	if i.currentJQL != "" {
		jql := i.currentJQL
		maxResults := i.pageSize * i.currentPage
		return func() tea.Msg {
			issues, err := i.apiClient.SearchIssuesJQL(jql, maxResults)
			return messages.IssuesLoadedMsg{Issues: issues, Err: err}
		}
	}
	if i.openSprintsOnly {
		return i.loadOpenSprintIssues()
	}
	return func() tea.Msg {
		issues, err := i.apiClient.ListIssues(i.pageSize * i.currentPage)
		return messages.IssuesLoadedMsg{Issues: issues, Err: err}
	}
}

// loadOpenSprintIssues fetches issues in the logical current sprint via JQL.
func (i *Issues) loadOpenSprintIssues() tea.Cmd {
	sprintIDs := append([]string(nil), i.sprintScopeIDs...)
	return func() tea.Msg {
		var scopeErr error
		if len(sprintIDs) == 0 {
			_, sprintIDs, scopeErr = sprintscope.ResolveCurrentScope(i.apiClient)
		}
		jql := openSprintJQL(i.projectKey, sprintIDs)
		issues, err := i.apiClient.SearchIssuesJQL(jql, i.pageSize*i.currentPage)
		if scopeErr != nil && err == nil {
			err = scopeErr
		}
		return messages.IssuesLoadedMsg{Issues: issues, Err: err}
	}
}

// searchIssue searches for a specific issue by key
func (i *Issues) searchIssue(issueKey string) tea.Cmd {
	return func() tea.Msg {
		issue, err := i.apiClient.GetIssue(issueKey)
		return messages.IssueSearchedMsg{
			Issue: issue,
			Err:   err,
		}
	}
}

// assignIssue assigns an issue to a team member
func (i *Issues) assignIssue(issueKey, assignee string) tea.Cmd {
	return func() tea.Msg {
		issue, err := i.apiClient.UpdateIssueAssignee(issueKey, assignee)
		return messages.IssueAssignedMsg{
			Issue: issue,
			Err:   err,
		}
	}
}

// searchIssuesJQL searches issues using a JQL query with specified max results
func (i *Issues) searchIssuesJQL(jql string, maxResults int) tea.Cmd {
	return func() tea.Msg {
		issues, err := i.apiClient.SearchIssuesJQL(jql, maxResults)
		return messages.JQLSearchedMsg{
			Issues: issues,
			Err:    err,
		}
	}
}
