// Package keybindings loads user-configurable TUI keybindings.
package keybindings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

type Bindings struct {
	Quit              string            `json:"quit"`
	Theme             string            `json:"theme"`
	Help              string            `json:"help"`
	ToggleTab         string            `json:"toggle_tab"`
	CopyKey           string            `json:"copy_key"`
	CopyLink          string            `json:"copy_link"`
	CopyTitle         string            `json:"copy_title"`
	CopyDesc          string            `json:"copy_description"`
	NextView          string            `json:"next_view"`
	OpenIssue         string            `json:"open_issue"`
	ViewDetail        string            `json:"view_detail"`
	Subtasks          string            `json:"subtasks"`
	Transition        string            `json:"transition"`
	Refresh           string            `json:"refresh"`
	Filter            string            `json:"filter"`
	ClearFilters      string            `json:"clear_filters"`
	SearchIssue       string            `json:"search_issue"`
	SprintScope       string            `json:"sprint_scope"`
	SprintFilter      string            `json:"sprint_filter"`
	JQL               string            `json:"jql"`
	EditJQL           string            `json:"edit_jql"`
	LoadMore          string            `json:"load_more"`
	Assign            string            `json:"assign"`
	Clone             string            `json:"clone"`
	Flag              string            `json:"flag"`
	CopyIssueKey      string            `json:"copy_issue_key"`
	Sort              string            `json:"sort"`
	ReverseSort       string            `json:"reverse_sort"`
	SearchViews       string            `json:"search_views"`
	ChooseSprintScope string            `json:"choose_sprint_scope"`
	SaveView          string            `json:"save_view"`
	RenameView        string            `json:"rename_view"`
	TogglePin         string            `json:"toggle_pin"`
	DeleteView        string            `json:"delete_view"`
	FieldActions      map[string]string `json:"field_actions"`
}

var current = Bindings{
	Quit: "q", Help: "?", Theme: "ctrl+t", ToggleTab: "tab", CopyKey: "c", CopyLink: "C",
	CopyTitle: "y", CopyDesc: "D", NextView: "t", OpenIssue: "enter", ViewDetail: "v",
	Subtasks: "s", Transition: "m", Refresh: "r", Filter: "f", ClearFilters: "x",
	SearchIssue: "i", SprintScope: "T", SprintFilter: "t", JQL: "J", EditJQL: "e",
	LoadMore: "n", Assign: "a", Clone: "K", Flag: "F", CopyIssueKey: "c",
	Sort: "S", ReverseSort: "R", SearchViews: "T", ChooseSprintScope: "P",
	SaveView: "L", RenameView: "M", TogglePin: "p", DeleteView: "X",
	FieldActions: map[string]string{},
}

// Load reads the binding file. Missing files use the checked-in defaults.
func Load() Bindings {
	paths := []string{}
	if explicit := strings.TrimSpace(os.Getenv("JIRA_TUI_KEYBINDINGS_FILE")); explicit != "" {
		paths = append(paths, explicit)
	}
	configHome, err := os.UserConfigDir()
	if err == nil {
		paths = append(paths, filepath.Join(configHome, "jira-tui", "keybindings.json"))
	}
	paths = append(paths, "config/keybindings.json", "tui/config/keybindings.json")
	for _, path := range paths {
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			continue
		}
		loaded := current
		if json.Unmarshal(data, &loaded) == nil {
			current = loaded
			return current
		}
	}
	return current
}

func Current() Bindings { return current }

func Is(input, binding string) bool { return binding != "" && input == binding }
