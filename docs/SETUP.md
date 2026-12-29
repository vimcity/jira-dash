# Configuration

Follow the [quick start](../README.md#quick-start) to build and run. The app
includes its own HTTP API; set `JIRA_BACKEND_URL` only to use an external one.

## Jira connection

Copy [`.env.example`](../.env.example) to `.env` and set `JIRA_URL`, `JIRA_EMAIL`,
`JIRA_API_TOKEN`, and `JIRA_PROJECT_KEY`.

- **Jira Cloud:** use `JIRA_AUTH_TYPE=basic` with your email and API token.
- **Server or Data Center:** use `JIRA_AUTH_TYPE=bearer` if your instance
  supports personal access tokens. `JIRA_TOKEN` takes precedence if set.

Process variables take precedence over `.env`. The app checks the current
directory and its parent, or just the file named by `JIRA_TUI_ENV_FILE`.

## Customize

| Setting | Where to start |
| --- | --- |
| Saved JQL views | [Example](../config/dashboards.json.example) · `JIRA_TUI_DASHBOARDS_FILE` |
| Keybindings | [Defaults](../tui/config/keybindings.json) · `JIRA_TUI_KEYBINDINGS_FILE` |
| Transition forms | [Example](../config/transition-forms.json.example) · `JIRA_TUI_TRANSITION_FORMS_FILE` |
| Sprint lookups | Optional `JIRA_BOARD_ID`; use the number in `/boards/123` or `rapidView=123`. |
| Custom fields, issue types, refresh | [`.env.example`](../.env.example) |

Press `Ctrl+T` on the dashboard to choose a theme. The choice is saved in
`$XDG_CONFIG_HOME/jira-tui/appearance.json` (`~/.config/jira-tui/appearance.json`
by default). Set `JIRA_TUI_THEME` only to pin a theme, for example `dracula`.

To install the binary into your Go bin directory, run
`go install -trimpath ./tui/cmd/jira-tui/` from the repository root.
