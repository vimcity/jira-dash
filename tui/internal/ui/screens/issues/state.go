package issues

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimcity/jira-dash/internal/api"
)

// issuesCache is the structure we save to/load from disk
type issuesCache struct {
	SchemaVersion int         `json:"schema_version,omitempty"`
	Issues        []api.Issue `json:"issues"`
}

type issuesCacheLoadedMsg struct {
	cache issuesCache
	err   error
}

const issuesCacheSchemaVersion = 2

// loadCache reads cached issues without blocking the Bubble Tea update loop.
func (i *Issues) loadCache() tea.Cmd {
	return func() tea.Msg {
		var cache issuesCache
		_, err := api.LoadCache("issues", &cache)
		return issuesCacheLoadedMsg{cache: cache, err: err}
	}
}

func (i *Issues) applyCache(cache issuesCache) {
	if cache.SchemaVersion != issuesCacheSchemaVersion {
		_ = api.ClearCache("issues")
		return
	}
	i.issues = cache.Issues
	i.applyFilters()
	i.dataLoaded = true
}

// saveToCache saves current issues to disk cache for next startup
func (i *Issues) saveToCache() {
	cache := issuesCache{
		SchemaVersion: issuesCacheSchemaVersion,
		Issues:        i.issues,
	}

	// Save asynchronously - we don't care if it fails
	_ = api.SaveCache("issues", cache)
}

// Init initializes the Issues screen (required by tea.Model interface)
func (i *Issues) Init() tea.Cmd {
	// Only load data if not already loaded
	if !i.dataLoaded {
		// Fetch project key from backend (async, don't block init)
		go func() {
			if projectKey, err := i.apiClient.GetProjectKey(); err == nil {
				i.projectKey = projectKey
			}
		}()

		// Still show loading spinner and fetch fresh data in background
		i.loading = true
		return tea.Batch(i.spinner.Tick, i.loadCache(), i.loadIssues())
	}
	return i.spinner.Tick
}

// HasActiveModal returns true if any modal is currently open
func (i *Issues) HasActiveModal() bool {
	return i.showJQLModal || i.showFilterModal || i.sprintScopeModal.IsVisible() || i.searchModal.IsVisible() ||
		i.assignAutocomplete.IsVisible() || i.subtasksModal.IsVisible() ||
		i.transitionModal.IsVisible() || i.resolveDefectModal.IsVisible() || i.showIssueDetail
}
