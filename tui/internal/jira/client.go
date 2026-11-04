// Package jira is a Jira REST API v2 / Agile v1 client used by the embedded HTTP server.
package jira

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/vimcity/jira-dash/internal/config"
)

// Client talks to Jira using REST API 2 and Agile API 1.0.
type Client struct {
	cfg *config.Config

	httpClient *http.Client

	apiBase    string
	agileBase  string
	projectKey string

	mutex sync.Mutex
	// Resolved custom field IDs (cached after first successful read)
	storyPointsField  string
	epicLinkField     string
	fixedInBuildField string
	flaggedField      string
	// Epic issue type IDs from GET /project/{key} (cached); ListEpics filters by issuetype ID only.
	epicIssueTypeIDSet map[string]struct{}
}

// NewClient builds a Jira client from application config.
func NewClient(cfg *config.Config) *Client {
	base := strings.TrimRight(cfg.JiraURL, "/")
	return &Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		apiBase:    base + "/rest/api/2",
		agileBase:  base + "/rest/agile/1.0",
		projectKey: cfg.JiraProjectKey,
	}
}

func (client *Client) ProjectKey() string { return client.projectKey }

func (client *Client) Config() *config.Config { return client.cfg }

// DownloadAttachment retrieves a Jira attachment after validating that the URL
// belongs to the configured Jira instance.
func (client *Client) DownloadAttachment(contentURL string) ([]byte, string, error) {
	target, err := url.Parse(contentURL)
	if err != nil || target.Scheme == "" || target.Host == "" {
		return nil, "", fmt.Errorf("invalid attachment URL")
	}
	base, err := url.Parse(client.cfg.JiraURL)
	if err != nil || !strings.EqualFold(target.Scheme, base.Scheme) || !strings.EqualFold(target.Host, base.Host) {
		return nil, "", fmt.Errorf("attachment URL is outside the configured Jira host")
	}
	req, err := http.NewRequest(http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, "", err
	}
	req.Header = client.authHeader()
	resp, err := client.httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("attachment request returned %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 25<<20))
	if err != nil {
		return nil, "", err
	}
	return data, resp.Header.Get("Content-Type"), nil
}

func (client *Client) authHeader() http.Header {
	h := make(http.Header)
	h.Set("Accept", "application/json")
	h.Set("Content-Type", "application/json")
	switch strings.ToLower(client.cfg.JiraAuthType) {
	case "basic":
		// Jira Cloud style: email:token as basic — same pattern as Python backend
		h.Set("Authorization", "Basic "+basicAuth(client.cfg.JiraEmail, client.cfg.JiraAPIToken))
	default:
		h.Set("Authorization", "Bearer "+client.cfg.JiraAPIToken)
	}
	return h
}

func basicAuth(user, pass string) string {
	return base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
}

func (client *Client) doAPI(method, path string, query url.Values, body []byte) ([]byte, int, error) {
	u := client.apiBase + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var rdr io.Reader
	if len(body) > 0 {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, u, rdr)
	if err != nil {
		return nil, 0, err
	}
	req.Header = client.authHeader()
	resp, err := client.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return b, resp.StatusCode, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return b, resp.StatusCode, fmt.Errorf("jira API %s %s: %s", method, path, truncateErr(b))
	}
	return b, resp.StatusCode, nil
}

func (client *Client) doAgile(method, path string, query url.Values, body []byte) ([]byte, int, error) {
	u := client.agileBase + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var rdr io.Reader
	if len(body) > 0 {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, u, rdr)
	if err != nil {
		return nil, 0, err
	}
	req.Header = client.authHeader()
	resp, err := client.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return b, resp.StatusCode, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return b, resp.StatusCode, fmt.Errorf("jira Agile %s %s: %s", method, path, truncateErr(b))
	}
	return b, resp.StatusCode, nil
}

func truncateErr(b []byte) string {
	s := string(b)
	if len(s) > 800 {
		return s[:800] + "…"
	}
	return s
}
