package api

import (
	"encoding/json"
	"fmt"
)

func (c *Client) GetCurrentUser() (*User, error) {
	endpoint := "/api/users/me"
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}

// GetComments fetches all comments for an issue
func (c *Client) GetComments(issueKey string) ([]Comment, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/comments", issueKey)
	body, err := c.get(endpoint)
	if err != nil {
		return nil, err
	}

	var comments []Comment
	if err := json.Unmarshal(body, &comments); err != nil {
		return nil, fmt.Errorf("failed to unmarshal comments: %w", err)
	}

	return comments, nil
}

// AddComment adds a comment to an issue
func (c *Client) AddComment(issueKey, commentBody string) (*Comment, error) {
	endpoint := fmt.Sprintf("/api/issues/%s/comments", issueKey)
	payload := map[string]interface{}{
		"comment": commentBody,
	}

	body, err := c.post(endpoint, payload)
	if err != nil {
		return nil, err
	}

	var comment Comment
	if err := json.Unmarshal(body, &comment); err != nil {
		return nil, fmt.Errorf("failed to unmarshal comment: %w", err)
	}

	return &comment, nil
}

// HealthCheck checks if the backend is healthy
