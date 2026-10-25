# Agent Notes

This repository contains a Go workspace with the application in `tui/`.
Run commands from the repository root so `go.work` resolves the module.

## Commands

```bash
task setup
go test ./tui/...
task build
task run
```

## Runtime

The application starts an embedded HTTP API unless `JIRA_BACKEND_URL` is set.
Jira credentials and project settings are read from environment variables or an
untracked `.env` file. User-specific team data belongs under the XDG config
location documented in the README.

## Configuration

- Jira credentials: `JIRA_URL`, `JIRA_EMAIL`, `JIRA_API_TOKEN`
- Project and Jira schema settings: see `.env.example`
- Team profile: `JIRA_TUI_TEAM_CONFIG` or `~/.config/jira-tui/team.json`
- Keybindings: `tui/config/keybindings.json` or `JIRA_TUI_KEYBINDINGS_FILE`
- Optional app parsing and refresh settings: see `.env.example`

Never commit credentials, real Jira exports, team profiles, issue metadata,
local caches, generated binaries, or organization-specific configuration.

## Code layout

- `tui/cmd/jira-tui`: entrypoint
- `tui/internal/api`: HTTP API client and DTOs
- `tui/internal/jira`: Jira REST integration
- `tui/internal/server`: embedded API
- `tui/internal/ui`: Bubble Tea application and screens

Keep Jira-specific integration separate from UI behavior, and cover JQL and
configuration behavior with tests.
