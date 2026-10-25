// Package helpkeys resolves optional UI keybindings from the environment.
package helpkeys

import (
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// ContextHelpKey returns the Bubble Tea key string for the issue-detail shortcuts overlay.
// Set JIRA_TUI_CONTEXT_HELP_KEY (e.g. "?", "f1", "ctrl+h"); empty defaults to "?".
func ContextHelpKey() string {
	s := strings.TrimSpace(os.Getenv("JIRA_TUI_CONTEXT_HELP_KEY"))
	if s == "" {
		return "?"
	}
	return strings.ToLower(s)
}

// IsContextHelpKey reports whether msg should open/close the contextual shortcuts overlay.
func IsContextHelpKey(msg tea.KeyMsg) bool {
	return msg.String() == ContextHelpKey()
}
