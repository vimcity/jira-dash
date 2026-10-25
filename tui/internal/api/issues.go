package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func (c *Client) ListIssues(limit int) ([]Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/?limit=%d", limit)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var issues []Issue
	if err := json.Unmarshal(body, &issues); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issues: %w", err)
	}

	return issues, nil
}

// GetIssue fetches a single issue by key
func (c *Client) GetIssue(key string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s", key)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue: %w", err)
	}

	return &issue, nil
}

// SearchIssues searches issues with filters
func (c *Client) SearchIssues(status, assignee string, limit int) ([]Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/?limit=%d", limit)

	if status != "" {
		endpoint += fmt.Sprintf("&status=%s", status)
	}
	if assignee != "" {
		endpoint += fmt.Sprintf("&assignee=%s", assignee)
	}

	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var issues []Issue
	if err := json.Unmarshal(body, &issues); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issues: %w", err)
	}

	return issues, nil
}

// SearchIssuesJQL searches issues using custom JQL
func (c *Client) SearchIssuesJQL(jql string, limit int) ([]Issue, error) {
	// Just pass the plain text query to the backend without any encoding
	// Let the HTTP library handle encoding automatically
	queryParams := url.Values{
		"jql":   []string{jql},
		"limit": []string{fmt.Sprintf("%d", limit)},
	}
	endpoint := fmt.Sprintf("/api/issues/?%s", queryParams.Encode())

	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var issues []Issue
	if err := json.Unmarshal(body, &issues); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issues: %w", err)
	}

	return issues, nil
}

// GetSprint fetches sprint information
func (c *Client) GetSprint(sprintID string) (*Sprint, error) {
	endpoint := fmt.Sprintf("/api/sprints/%s", sprintID)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var sprint Sprint
	if err := json.Unmarshal(body, &sprint); err != nil {
		return nil, fmt.Errorf("failed to unmarshal sprint: %w", err)
	}

	return &sprint, nil
}

// GetSprintIssues fetches all issues in a sprint
func (c *Client) GetSprintIssues(sprintID string) ([]Issue, error) {
	endpoint := fmt.Sprintf("/api/sprints/%s/issues", sprintID)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var issues []Issue
	if err := json.Unmarshal(body, &issues); err != nil {
		return nil, fmt.Errorf("failed to unmarshal sprint issues: %w", err)
	}

	return issues, nil
}

// GetSubtasks fetches all subtasks for an issue
func (c *Client) GetSubtasks(issueKey string) ([]Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/subtasks", issueKey)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var subtasks []Issue
	if err := json.Unmarshal(body, &subtasks); err != nil {
		return nil, fmt.Errorf("failed to unmarshal subtasks: %w", err)
	}

	return subtasks, nil
}

// GetTransitions fetches available transitions for an issue
func (c *Client) GetTransitions(issueKey string) ([]Transition, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/transitions", issueKey)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var transitions []Transition
	if err := json.Unmarshal(body, &transitions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal transitions: %w", err)
	}

	return transitions, nil
}

// TransitionIssue transitions an issue to a new status
func (c *Client) TransitionIssue(issueKey, transitionID string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/transitions", issueKey)
	payload := TransitionRequest{TransitionID: transitionID}

	body, err := c.post(endpoint, payload)
	if err != nil {
		return nil, err
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue: %w", err)
	}

	return &issue, nil
}

// UpdateIssueFlagged toggles Jira's Flagged marker for an issue.
func (c *Client) UpdateIssueFlagged(issueKey string, flagged bool) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s", issueKey)
	payload := map[string]interface{}{
		"flagged": flagged,
	}

	body, err := c.put(endpoint, payload)
	if err != nil {
		return nil, err
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue: %w", err)
	}

	return &issue, nil
}

// CreateSubtask creates a new subtask for a parent issue
func (c *Client) CreateSubtask(parentKey, summary string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/subtasks", parentKey)
	payload := map[string]interface{}{
		"summary":    summary,
		"issue_type": "Sub-task",
	}

	body, err := c.post(endpoint, payload)
	if err != nil {
		return nil, err
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue: %w", err)
	}

	return &issue, nil
}

// UpdateIssueAssignee updates the assignee of an issue
func (c *Client) UpdateIssueAssignee(issueKey, assignee string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s", issueKey)
	payload := map[string]interface{}{
		"assignee": assignee,
	}

	// Use PUT method for update
	url := c.baseURL + endpoint
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PUT request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue: %w", err)
	}

	return &issue, nil
}

// UpdateIssueSummary updates the summary of an issue
func (c *Client) UpdateIssueSummary(issueKey, summary string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s", issueKey)
	payload := map[string]interface{}{
		"summary": summary,
	}

	// Use PUT method for update
	url := c.baseURL + endpoint
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PUT request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue: %w", err)
	}

	return &issue, nil
}

// UpdateIssueLabels updates the labels of an issue
func (c *Client) UpdateIssueLabels(issueKey string, labels []string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s", issueKey)
	payload := map[string]interface{}{
		"labels": labels,
	}

	// Use PUT method for update
	url := c.baseURL + endpoint
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PUT request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue: %w", err)
	}

	return &issue, nil
}

// UpdateIssueDescription updates the description of an issue
func (c *Client) UpdateIssueDescription(issueKey, description string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s", issueKey)
	payload := map[string]interface{}{
		"description": description,
	}

	// Use PUT method for update
	url := c.baseURL + endpoint
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PUT request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue: %w", err)
	}

	return &issue, nil
}

// UpdateIssueStoryPoints updates the story points of an issue
func (c *Client) UpdateIssueStoryPoints(issueKey, storyPoints string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s", issueKey)

	// Convert string to int
	var points *int
	if storyPoints != "" {
		p := 0
		if _, err := fmt.Sscanf(storyPoints, "%d", &p); err != nil {
			return nil, fmt.Errorf("invalid story points value: %w", err)
		}
		points = &p
	}

	payload := map[string]interface{}{
		"story_points": points,
	}

	// Use PUT method for update
	url := c.baseURL + endpoint
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PUT request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d (response: %s)", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue: %w", err)
	}

	return &issue, nil
}

// DeleteIssue deletes an issue (or subtask)
func (c *Client) DeleteIssue(issueKey string) error {
	url := c.baseURL + fmt.Sprintf("/api/issues/%s", issueKey)

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("DELETE request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}

// CloneIssue clones an existing issue
func (c *Client) CloneIssue(issueKey string, newSummary *string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/clone", issueKey)
	payload := map[string]interface{}{}

	if newSummary != nil {
		payload["new_summary"] = *newSummary
	}

	url := c.baseURL + endpoint
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PUT request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d (response: %s)", resp.StatusCode, string(body))
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var clonedIssue Issue
	if err := json.Unmarshal(body, &clonedIssue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue: %w", err)
	}

	return &clonedIssue, nil
}

// AddIssuesToSprint moves one or more issues into a sprint
func (c *Client) AddIssuesToSprint(sprintID string, issueKeys []string) error {
	endpoint := fmt.Sprintf("/api/sprints/%s/issues", sprintID)
	payload := issueKeys // backend expects a JSON array of strings

	url := c.baseURL + endpoint
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("POST request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d (response: %s)", resp.StatusCode, string(body))
	}

	return nil
}

// GetIssueLinkTypes returns link type labels valid for the configured Jira instance.
func (c *Client) GetIssueLinkTypes() ([]string, error) {
	url := fmt.Sprintf("%s/api/issue-link-types", c.baseURL)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("GET request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d (response: %s)", resp.StatusCode, string(body))
	}

	var choices []string
	if err := json.NewDecoder(resp.Body).Decode(&choices); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return choices, nil
}

// GetLinkedIssues fetches all linked issues for a given issue key
func (c *Client) GetLinkedIssues(issueKey string) ([]IssueLink, error) {
	url := fmt.Sprintf("%s/api/issues/%s/links", c.baseURL, issueKey)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("GET request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d (response: %s)", resp.StatusCode, string(body))
	}

	var linkedIssues []IssueLink
	if err := json.NewDecoder(resp.Body).Decode(&linkedIssues); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return linkedIssues, nil
}

// LinkIssues creates a link between two issues
func (c *Client) LinkIssues(issueKey, linkedIssueKey, linkType string) (*Issue, error) {
	url := fmt.Sprintf("%s/api/issues/%s/links", c.baseURL, issueKey)

	payload := map[string]string{
		"linked_issue_key": linkedIssueKey,
		"link_type":        linkType,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("POST request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d (response: %s)", resp.StatusCode, string(body))
	}

	var issue Issue
	if err := json.NewDecoder(resp.Body).Decode(&issue); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &issue, nil
}

// UnlinkIssues removes a link between two issues
func (c *Client) UnlinkIssues(issueKey, linkedIssueKey string) error {
	url := fmt.Sprintf("%s/api/issues/%s/links/%s", c.baseURL, issueKey, linkedIssueKey)

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("DELETE request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d (response: %s)", resp.StatusCode, string(body))
	}

	return nil
}

// CreateIssue creates a new issue via POST /api/issues/.
func (c *Client) CreateIssue(issue IssueCreate) (*Issue, error) {
	body, err := c.post("/api/issues/", issue)
	if err != nil {
		return nil, err
	}
	var created Issue
	if err := json.Unmarshal(body, &created); err != nil {
		return nil, fmt.Errorf("failed to unmarshal created issue: %w", err)
	}
	return &created, nil
}

// GetCurrentUser fetches the current user from JIRA_EMAIL
