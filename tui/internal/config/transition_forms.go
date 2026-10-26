package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TransitionFormField describes one supported field in a transition form.
type TransitionFormField struct {
	Name     string `json:"name"`
	Required bool   `json:"required,omitempty"`
}

// TransitionFormProfile describes when a transition form opens and which fields it collects.
type TransitionFormProfile struct {
	ID                string                `json:"id"`
	Name              string                `json:"name"`
	Enabled           bool                  `json:"enabled"`
	IssueTypes        []string              `json:"issue_types"`
	TransitionMatches []string              `json:"transition_matches"`
	Fields            []TransitionFormField `json:"fields"`
}

// DefaultTransitionForms returns an opt-in generic transition form.
func DefaultTransitionForms() []TransitionFormProfile {
	return []TransitionFormProfile{
		{
			ID:                "resolve",
			Name:              "Resolve issue",
			Enabled:           ResolveDefectEnabled(),
			IssueTypes:        DefectIssueTypes(),
			TransitionMatches: []string{"resolve", "close", "done"},
			Fields: []TransitionFormField{
				{Name: "resolution", Required: true},
				{Name: "fix_versions"},
				{Name: "fixed_in_build"},
				{Name: "comment"},
			},
		},
	}
}

// LoadTransitionForms loads transition form configuration from the XDG config directory.
func LoadTransitionForms() ([]TransitionFormProfile, error) {
	for _, path := range transitionFormsConfigPaths() {
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		var document struct {
			Forms []TransitionFormProfile `json:"transition_forms"`
		}
		if err := json.Unmarshal(data, &document); err != nil {
			return nil, fmt.Errorf("parse transition form config %s: %w", path, err)
		}
		return mergeTransitionForms(document.Forms), nil
	}
	return DefaultTransitionForms(), nil
}

func transitionFormsConfigPaths() []string {
	paths := []string{}
	if explicit := strings.TrimSpace(os.Getenv("JIRA_TUI_TRANSITION_FORMS_FILE")); explicit != "" {
		paths = append(paths, explicit)
	}
	if configHome := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); configHome != "" {
		paths = append(paths, filepath.Join(configHome, "jira-tui", "transition-forms.json"))
	} else if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "jira-tui", "transition-forms.json"))
	}
	return paths
}

func mergeTransitionForms(overrides []TransitionFormProfile) []TransitionFormProfile {
	defaults := DefaultTransitionForms()
	byID := map[string]int{}
	for index, form := range defaults {
		byID[form.ID] = index
	}
	for _, form := range overrides {
		form = normalizeTransitionForm(form)
		if form.ID == "" || form.Name == "" {
			continue
		}
		if index, ok := byID[form.ID]; ok {
			defaults[index] = form
		} else {
			defaults = append(defaults, form)
		}
	}
	return defaults
}

func normalizeTransitionForm(form TransitionFormProfile) TransitionFormProfile {
	form.ID = strings.TrimSpace(form.ID)
	form.Name = strings.TrimSpace(form.Name)
	for index := range form.IssueTypes {
		form.IssueTypes[index] = strings.TrimSpace(form.IssueTypes[index])
	}
	for index := range form.TransitionMatches {
		form.TransitionMatches[index] = strings.ToLower(strings.TrimSpace(form.TransitionMatches[index]))
	}
	for index := range form.Fields {
		form.Fields[index].Name = strings.ToLower(strings.TrimSpace(form.Fields[index].Name))
	}
	return form
}

// Matches reports whether a form applies to an issue transition.
func (form TransitionFormProfile) Matches(issueType, transitionName, toStatus string) bool {
	if !form.Enabled || !matchesConfiguredName(issueType, form.IssueTypes) {
		return false
	}
	transition := strings.ToLower(strings.TrimSpace(transitionName))
	status := strings.ToLower(strings.TrimSpace(toStatus))
	for _, pattern := range form.TransitionMatches {
		pattern = strings.ToLower(strings.TrimSpace(pattern))
		if pattern != "" && (strings.Contains(transition, pattern) || strings.Contains(status, pattern)) {
			return true
		}
	}
	return false
}

func matchesConfiguredName(value string, configured []string) bool {
	value = strings.TrimSpace(value)
	for _, candidate := range configured {
		if strings.EqualFold(value, strings.TrimSpace(candidate)) {
			return true
		}
	}
	return false
}

// HasField reports whether a form includes a named field.
func (form TransitionFormProfile) HasField(name string) bool {
	for _, field := range form.Fields {
		if strings.EqualFold(field.Name, name) {
			return true
		}
	}
	return false
}

// RequiredField reports whether a named field is mandatory.
func (form TransitionFormProfile) RequiredField(name string) bool {
	for _, field := range form.Fields {
		if strings.EqualFold(field.Name, name) {
			return field.Required
		}
	}
	return false
}
