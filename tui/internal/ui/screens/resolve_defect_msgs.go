package screens

import "github.com/rgaur/jira-tui/internal/api"

// ResolveDefectVersionsLoadedMsg delivers fix-version options for the resolve-defect modal.
type ResolveDefectVersionsLoadedMsg struct {
	Versions []api.Version
	Err      error
}

// ResolveDefectResolutionsLoadedMsg delivers resolution options for the resolve-defect modal.
type ResolveDefectResolutionsLoadedMsg struct {
	Resolutions []api.Resolution
	Err         error
}
