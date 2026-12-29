# Jira Dash

A Go terminal client for everyday Jira work. Keep frequent actions within a few
keystrokes, use Jira's own queries and fields, and leave full administration to
Jira. The app runs as one binary with an embedded HTTP API by default.

## What it does

- **Find work:** switch between saved JQL views, run an ad-hoc query, or filter
  the current issue list. Save useful queries as named views.
- **Work on issues:** read descriptions and comments, edit titles and fields,
  pick labels and components, change status, and manage subtasks. The assignee
  picker searches Jira’s assignable users; no team file is needed.
- **Check activity:** review the inbox for assigned and watched issues.
- **Make it yours:** configurable keybindings and seven built-in themes. Press
  `?` for shortcuts and `Ctrl+T` on the dashboard to pick a theme.

[Quick start](README.md#quick-start) · [Configuration](docs/SETUP.md) · [Website and demo](https://vimcity.github.io/jira-dash/)

## Work on the repo

Run from the root; `go.work` points to the Go module in `tui/`.

```sh
go test ./tui/...
go build -trimpath -o bin/jira-tui ./tui/cmd/jira-tui/
```

- `tui/cmd/jira-tui`: entry point. `tui/internal/ui`: Bubble Tea screens and widgets.
- `tui/internal/api`: HTTP client and types. `tui/internal/server`: embedded API.
  `tui/internal/jira`: Jira REST integration. `tui/internal/config`: configuration.
- `docs/`: [static site, recording, and fixture tools](docs/README.md).

Keep Jira integration separate from UI behavior. Test JQL and configuration
changes with fixtures, not live Jira. Never commit credentials, real issue or
team data, local caches, or built binaries.
