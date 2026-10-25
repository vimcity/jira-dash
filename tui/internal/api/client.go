package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Client is the HTTP client for the Jira REST API shim (embedded server or external URL).
type Client struct {
	baseURL        string
	httpClient     *http.Client
	JiraBaseURL    string // Jira instance base URL, populated by FetchConfig()
	JiraProjectKey string // Jira project key, populated by FetchConfig()
}

// NewClient creates a new API client
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// DefaultClient returns a client using JIRA_BACKEND_URL env var, falling back to localhost:8000
func DefaultClient() *Client {
	backendURL := os.Getenv("JIRA_BACKEND_URL")
	if backendURL == "" {
		backendURL = "http://localhost:8000"
	}
	return NewClient(backendURL)
}

// configResponse is the shape of GET /api/config
type configResponse struct {
	JiraURL        string `json:"jira_url"`
	JiraProjectKey string `json:"jira_project_key"`
}

// FetchConfig fetches runtime config from the backend and stores jira_url on the client.
// Call this once at TUI startup. Safe to call concurrently.
func (c *Client) FetchConfig() error {
	data, err := c.get("/api/config")
	if err != nil {
		return fmt.Errorf("FetchConfig: %w", err)
	}
	var cfg configResponse
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("FetchConfig: failed to parse response: %w", err)
	}
	c.JiraBaseURL = strings.TrimRight(cfg.JiraURL, "/")
	c.JiraProjectKey = cfg.JiraProjectKey
	return nil
}

// IssueURL returns the browser URL for a Jira issue key.
// Falls back to an empty string if JiraBaseURL has not been populated.
func (c *Client) IssueURL(issueKey string) string {
	if c.JiraBaseURL == "" {
		return ""
	}
	return fmt.Sprintf("%s/browse/%s", c.JiraBaseURL, issueKey)
}

// DownloadAttachment retrieves an attachment through the backend proxy.
func (c *Client) DownloadAttachment(contentURL string) ([]byte, error) {
	endpoint := c.baseURL + "/api/attachments?" + url.Values{"url": []string{contentURL}}.Encode()
	resp, err := c.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("attachment request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("attachment request returned %s: %s", resp.Status, string(body))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 25<<20))
	if err != nil {
		return nil, fmt.Errorf("failed to read attachment: %w", err)
	}
	return data, nil
}

func (c *Client) get(endpoint string) ([]byte, error) {
	fullURL := c.baseURL + endpoint
	resp, err := c.httpClient.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("GET request failed: %w", err)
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

	return body, nil
}

func (c *Client) post(endpoint string, payload interface{}) ([]byte, error) {
	fullURL := c.baseURL + endpoint

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := c.httpClient.Post(fullURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("POST request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d (response: %s)", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return body, nil
}

// put makes a PUT request to the backend
func (c *Client) put(endpoint string, payload interface{}) ([]byte, error) {
	fullURL := c.baseURL + endpoint

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest("PUT", fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create PUT request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("PUT request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d (response: %s)", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return body, nil
}
