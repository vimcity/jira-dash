package api

import (
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

func (c *Client) GetEpics() ([]Epic, error) {
	body, err := c.get("/api/epics/")
	if err != nil {
		return nil, err
	}

	var epics []Epic
	if err := json.Unmarshal(body, &epics); err != nil {
		return nil, fmt.Errorf("failed to unmarshal epics: %w", err)
	}

	return epics, nil
}

// GetEpic fetches a single epic by key
func (c *Client) GetEpic(key string) (*Epic, error) {
	endpoint := fmt.Sprintf("/api/epics/%s", key)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var epic Epic
	if err := json.Unmarshal(body, &epic); err != nil {
		return nil, fmt.Errorf("failed to unmarshal epic: %w", err)
	}

	return &epic, nil
}

// GetTeamMembers fetches Jira users assignable in the project (for autocomplete).
func (c *Client) GetTeamMembers() ([]TeamMember, error) {
	body, err := c.get("/api/team/members")
	if err != nil {
		return nil, err
	}

	var members []TeamMember
	if err := json.Unmarshal(body, &members); err != nil {
		return nil, fmt.Errorf("failed to unmarshal team members: %w", err)
	}

	return members, nil
}

// GetProjectKey fetches the configured Jira project key
func (c *Client) GetProjectKey() (string, error) {
	body, err := c.get("/api/team/project-key")
	if err != nil {
		return "", err
	}

	var response struct {
		ProjectKey string `json:"project_key"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("failed to unmarshal project key: %w", err)
	}

	return response.ProjectKey, nil
}

// ListSprints fetches all sprints, optionally filtered by state
// Uses caching with 1-hour TTL to avoid repeated API calls
func (c *Client) ListSprints(state string) ([]Sprint, error) {
	// Generate cache key from state
	cacheKey := "sprints"
	if state != "" {
		cacheKey = fmt.Sprintf("sprints-%s", state)
	}

	// Try to load from cache first
	var cachedSprints []Sprint
	if _, err := LoadCache(cacheKey, &cachedSprints); err == nil {
		// Check if cache is still fresh (1 hour TTL)
		age := GetCacheAge(cacheKey)
		if age < 1*time.Hour {
			return cachedSprints, nil
		}
	}

	// Cache miss or stale, fetch fresh data
	endpoint := "/api/sprints/"
	if state != "" {
		endpoint = fmt.Sprintf("/api/sprints/?state=%s", url.QueryEscape(state))
	}

	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var sprints []Sprint
	if err := json.Unmarshal(body, &sprints); err != nil {
		return nil, fmt.Errorf("failed to unmarshal sprints: %w", err)
	}

	// Save to cache for next time
	_ = SaveCache(cacheKey, sprints)

	return sprints, nil
}

// GetActiveSprint fetches the currently active sprint for the configured project
// Uses caching with 1-hour TTL to avoid repeated API calls
func (c *Client) GetActiveSprint() (*Sprint, error) {
	cacheKey := "sprint-active"

	// Try to load from cache first
	var cachedSprint Sprint
	if _, err := LoadCache(cacheKey, &cachedSprint); err == nil {
		// Check if cache is still fresh (1 hour TTL)
		age := GetCacheAge(cacheKey)
		if age < 1*time.Hour {
			return &cachedSprint, nil
		}
	}

	// Cache miss or stale, fetch fresh data
	body, err := c.get("/api/sprints/active")
	if err != nil {
		return nil, err
	}

	var sprint Sprint
	if err := json.Unmarshal(body, &sprint); err != nil {
		return nil, fmt.Errorf("failed to unmarshal active sprint: %w", err)
	}

	// Save to cache for next time
	_ = SaveCache(cacheKey, &sprint)

	return &sprint, nil
}
