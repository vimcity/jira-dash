package api

import (
	"encoding/json"
	"fmt"
)

func (c *Client) GetAvailableFixVersions(issueKey string) ([]Version, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/available-fix-versions", issueKey)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var response struct {
		Versions []Version `json:"versions"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal versions response: %w", err)
	}

	return response.Versions, nil
}

func (c *Client) GetResolutions() ([]Resolution, error) {
	body, err := c.get("/api/resolutions")
	if err != nil {
		return nil, err
	}

	var response struct {
		Resolutions []Resolution `json:"resolutions"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal resolutions response: %w", err)
	}

	return response.Resolutions, nil
}

// CreateFixVersion creates a new fix version on the issue's project.
func (c *Client) CreateFixVersion(issueKey, name string) (*Version, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/fix-versions/create", issueKey)
	payload := map[string]string{"name": name}

	body, err := c.post(endpoint, payload)
	if err != nil {
		return nil, err
	}

	var version Version
	if err := json.Unmarshal(body, &version); err != nil {
		return nil, fmt.Errorf("failed to unmarshal version response: %w", err)
	}

	return &version, nil
}

// UpdateFixVersions updates the fix versions for an issue
func (c *Client) UpdateFixVersions(issueKey string, versionIDs []string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/fix-versions", issueKey)
	payload := map[string][]string{"version_ids": versionIDs}

	body, err := c.put(endpoint, payload)
	if err != nil {
		return nil, err
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue response: %w", err)
	}

	return &issue, nil
}

// ResolveDefect updates defect metadata, transitions issue, and optionally comments.
func (c *Client) ResolveDefect(issueKey, transitionID, resolution, fixedInBuild, comment string, versionIDs []string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/resolve-defect", issueKey)
	payload := map[string]interface{}{
		"transition_id":  transitionID,
		"resolution":     resolution,
		"version_ids":    versionIDs,
		"fixed_in_build": fixedInBuild,
		"comment":        comment,
	}

	body, err := c.put(endpoint, payload)
	if err != nil {
		return nil, err
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue response: %w", err)
	}

	return &issue, nil
}

// Component represents a Jira project component

// GetAvailableComponents fetches available components for an issue's project
func (c *Client) GetAvailableComponents(issueKey string) ([]Component, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/available-components", issueKey)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var response struct {
		Components []Component `json:"components"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal components response: %w", err)
	}

	return response.Components, nil
}

// UpdateComponents updates the components for an issue
func (c *Client) UpdateComponents(issueKey string, componentIDs []string) (*Issue, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/components", issueKey)
	payload := map[string][]string{"component_ids": componentIDs}

	body, err := c.put(endpoint, payload)
	if err != nil {
		return nil, err
	}

	var issue Issue
	if err := json.Unmarshal(body, &issue); err != nil {
		return nil, fmt.Errorf("failed to unmarshal issue response: %w", err)
	}

	return &issue, nil
}

// GetLabelSuggestions fetches label suggestions from team config
func (c *Client) GetLabelSuggestions() ([]string, error) {
	body, err := c.get("/api/team/labels")
	if err != nil {
		return nil, err
	}

	var response struct {
		Labels []string `json:"labels"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal labels response: %w", err)
	}

	return response.Labels, nil
}

// SearchByKeywords searches for issues by keywords in summary and description
