# Jira TUI

A keyboard-driven terminal UI for Jira: **Dashboard** and **Issues** with full issue detail (edit fields, subtasks, comments, transitions, assignee search).

**This project** ships one binary: the TUI plus a small embedded HTTP API that talks to Jira.

---

## Overview

- Vim-style navigation (j/k, u/d, g/G, h/l) and Catppuccin-style theming
- Issue list with filters and JQL
- Issue detail: summary, description, points, labels, fix versions, subtasks, comments, status, assignee
- Loads configuration from a **repository-root** `.env` (see `.env.example`)

---

## Prerequisites

- **Go** 1.25+ (see `tui/go.mod` / `go.work`)
- Jira Cloud or Server/Data Center with API access (token or basic auth as supported by your instance)
- **Nerd Font** (recommended for icons)

---

## Quick start

1. **Environment**

   ```bash
   cp .env.example .env
   ```

   Set at least: `JIRA_URL`, `JIRA_EMAIL`, `JIRA_API_TOKEN`, `JIRA_PROJECT_KEY`. Optional: `JIRA_AUTH_TYPE` (`bearer` or `basic`), `JIRA_BOARD_ID`, and instance-specific custom field IDs — see comments in `.env.example`.

2. **Build and run**

   From the repository root (uses `go.work`):

   ```bash
   task run
   ```

   `task run` builds `./bin/jira-tui`, runs it from the repository root, and uses `.env` from that root directory. If `JIRA_BACKEND_URL` is set, the TUI uses that HTTP API instead of the embedded server.

---

## Task reference

| Task        | Description                          |
|------------|--------------------------------------|
| `task build`   | Build `bin/jira-tui` from `./tui`    |
| `task run`     | Build then run the binary            |
| `task tui`     | Run existing `bin/jira-tui`        |
| `task clean`   | Remove `bin/*`                      |

Install [Task](https://taskfile.dev/installation/) (e.g. `brew install go-task`).

---

## Manual build (without Task)

```bash
go build -o bin/jira-tui ./tui/cmd/jira-tui/
```

Requires `go.work` at the repo root (committed on this branch).

---

## Keyboard shortcuts (summary)

**Global:** Tab — switch screen; `?` — help; `q` — quit.

**Lists:** j/k, u/d, g/G, h/l.

**Issues:** `f` / `x` — filter / clear; `v` — open detail (fix versions in detail); Enter — open in browser; and standard detail keys (`e`, `p`, `l`, `c`, `a`, etc.) — see on-screen help.

### Configuration overrides

Named dashboard views can be configured in `config/dashboards.json.example`. Copy that file to
`$XDG_CONFIG_HOME/jira-tui/dashboards.json` (or `~/.config/jira-tui/dashboards.json`), or set
`JIRA_TUI_DASHBOARDS_FILE` explicitly. Each view can provide a name and JQL; the `t` key cycles
views and `T` opens a fuzzy view selector. JQL profiles may use `{{project}}` and
`{{sprint_scope}}`; press `P` to choose any number of sprints for the latter.

The app does not assume organization-specific Jira field IDs. Set `JIRA_SPRINT_FIELD`,
`JIRA_STORY_POINTS_FIELD`, `JIRA_EPIC_LINK_FIELD`, `JIRA_FIXED_IN_BUILD_FIELD`, and
`JIRA_FLAGGED_FIELD` when those fields are available in your Jira instance. Default and subtask issue types
can be changed with `JIRA_DEFAULT_ISSUE_TYPE` and `JIRA_SUBTASK_ISSUE_TYPE`. Transition forms are configured in `config/transition-forms.json.example`. Copy it to
`~/.config/jira-tui/transition-forms.json` or set `JIRA_TUI_TRANSITION_FORMS_FILE`. Forms define
issue types, transition/status matchers, and required fields. The legacy resolve form is disabled by
default; `JIRA_TUI_ENABLE_RESOLVE_DEFECT=true` enables its default profile.
The Created view defaults to a 30-day lookback and can be changed with `JIRA_TUI_CREATED_LOOKBACK_DAYS`.

### Configurable keybindings

Defaults live in `tui/config/keybindings.json`. Override them with a JSON file at
`$XDG_CONFIG_HOME/jira-tui/keybindings.json`, or set
`JIRA_TUI_KEYBINDINGS_FILE` to an explicit path. The configurable bindings currently
cover global quit/help, issue copy actions, and dashboard view cycling; modal/editor
navigation retains its context-specific Vim-style keys.

On list screens: `c` copies the key, `C` the URL, `y` the summary/title, and `D` the description. `t` quickly scopes to the previous, current, and next sprint values. `T` opens a multi-select sprint scope selector.
Press `t` on the dashboard to cycle configured views. Code Review is just another optional JQL profile;
for example, a profile can query subtasks assigned to you in open sprints.

---

## Troubleshooting

- **Auth / URL:** No trailing slash on `JIRA_URL`. Use `JIRA_AUTH_TYPE=bearer` for PAT-style tokens where applicable.
- **External API:** Set `JIRA_BACKEND_URL` if the embedded server is not used; the TUI defaults to `http://localhost:8000`.
- **Build:** Run `task build` or `go build` from repo root so the `go.work` module is used.

---

## Project layout

```
<repository-root>/
├── go.work              # Go workspace (use ./tui)
├── tui/
│   ├── cmd/jira-tui/    # main() entry
│   └── internal/        # UI, api client, embedded server, Jira client
├── config/              # Configuration examples
├── bin/                 # Built binary (gitignored)
├── Taskfile.yml
└── .env.example
```
