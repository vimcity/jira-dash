# Jira TUI

A keyboard-driven Jira terminal UI with one shared issue table driven by saved and ad-hoc JQL views, plus issue details (edit fields, subtasks, comments, transitions, and assignee search).

**This project** ships one binary: the TUI plus a small embedded HTTP API that talks to Jira.

---

## Overview

- Vim-style navigation (j/k, u/d, g/G, h/l) and Catppuccin-style theming
- Shared saved-query table with inline filters, JQL history, and named pinned views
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

   Set at least: `JIRA_URL`, `JIRA_EMAIL`, `JIRA_API_TOKEN`, `JIRA_PROJECT_KEY`. Optional: `JIRA_AUTH_TYPE` (`auto`, `bearer`, or `basic`), `JIRA_BOARD_ID`, and instance-specific custom field IDs — see comments in `.env.example`.

2. **Build and run**

   From the repository root (uses `go.work`):

   ```bash
   task run
   ```

   `task run` builds `./bin/jira-tui`, runs it from the repository root, and uses `.env` from that root directory. If `JIRA_BACKEND_URL` is set, the TUI uses that HTTP API instead of the embedded server.

---

## Notification inbox (jira-notify)

`jira-notify` is a companion binary that keeps a cache-backed inbox of activity
on issues you are assigned to or watching: new comments from others, status
moves, and newly assigned issues. It is what lets you mute Jira emails.

```bash
jira-notify fetch          # refresh ~/.cache/jira-notify (inbox.json, index.json, state.json)
jira-notify backfill       # optional: re-seed history (the first run does this automatically)
jira-notify list           # unread first; --all includes read
jira-notify search TEXT    # offline key/title search over the index; JQL fallback (--remote)
jira-notify mark KEY...    # mark events read; mark-all marks everything
jira-notify run            # fetch + notify about new events (LaunchAgent entrypoint)
jira-notify install 600    # install the LaunchAgent (every 10 min)
```

**History.** The first poller run automatically seeds recent history (status
moves, assignments involving you, and comments — each with who/what/when) from
per-issue changelogs, because Jira's global activity-stream API is disabled on
many Data Center instances. Live runs then merge new events on top. You can also
run `jira-notify backfill` manually to widen or re-seed the history. Tunables:
`JIRA_NOTIFY_BACKFILL_DAYS` (14), `JIRA_NOTIFY_BACKFILL_MAX` (50 issues scanned;
25 on the automatic first run), `JIRA_NOTIFY_BACKFILL_UNREAD_HOURS` (24 — events
newer than this stay unread).

Credentials come from the same env/`.env` as the TUI (or `JIRA_NOTIFY_ENV_FILE`
for the LaunchAgent). Events are read state you own: opening an issue through
the Rex inbox menu (or `jira-tui --open KEY`) marks its events read.

The TUI also accepts a deep link: `jira-tui --open ABC-123` starts directly on
that issue's detail view, and inside the TUI **`i`** opens the notification
inbox (enter opens the issue, `m` marks read, `a` marks all read, `/` searches
all cached issues by title or key). Read state
is shared with the cache, so the TUI and the Rex inbox menu stay in sync.

---

## Task reference

| Task        | Description                          |
|------------|--------------------------------------|
| `task build`   | Build `jira-tui` and `jira-notify` into `~/.local/bin` |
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

**Global:** Tab — cycle saved views; `?` — help; `q` — quit.

**Table:** j/k, u/d, g/G, h/l; `/` — inline filters; `n` — load more; `J` — ad-hoc JQL; `v` — open issue details.

### Configuration overrides

The dashboard is a shared JQL-driven issue table with three default pinned views: project issues,
issues assigned to you in the selected/current sprints, and issues created by you. It starts with the
project view and fetches 150 issues; press `n` to load more. `/` opens the same in-table filters across
views, while `J` runs ad-hoc JQL. JQL history is available in the query editor with Ctrl+↑/↓.

`t` or Tab cycles views; `T` searches saved views; number keys `1`–`0` select pinned views. `L` saves
the current query as a named view, `M` renames a view, `p` toggles its pin, and `X` deletes a saved JQL view after confirmation. The three built-in views cannot be deleted. `R` reverses the
table sort. At most ten views can be pinned. Views are stored in `$XDG_CONFIG_HOME/jira-tui/dashboards.json` (or
`~/.config/jira-tui/dashboards.json`); the config file can also be set with `JIRA_TUI_DASHBOARDS_FILE`.
JQL profiles may use `{{project}}` and `{{sprint_scope}}`; press `P` to choose the nearby previous,
current, and next sprints for the latter.

The app discovers the defect build fields by Jira field name. If needed, set `JIRA_FOUND_IN_BUILD_FIELD`,
`JIRA_FIXED_IN_BUILD_FIELD`, and `JIRA_VERIFIED_IN_BUILD_FIELD` to the corresponding custom-field IDs.
Other optional fields include `JIRA_SPRINT_FIELD`, `JIRA_STORY_POINTS_FIELD`, `JIRA_EPIC_LINK_FIELD`,
and `JIRA_FLAGGED_FIELD`. Default and subtask issue types can be changed with `JIRA_DEFAULT_ISSUE_TYPE`
and `JIRA_SUBTASK_ISSUE_TYPE`. The default resolve form supports Bug and Defect issues; forms can be
customized in `config/transition-forms.json.example`.

### Configurable keybindings

Defaults live in `tui/config/keybindings.json`. Override them with a JSON file at
`$XDG_CONFIG_HOME/jira-tui/keybindings.json`, or set
`JIRA_TUI_KEYBINDINGS_FILE` to an explicit path. View actions (`save_view`, `rename_view`, `toggle_pin`),
refresh, filtering, and sorting keys can be remapped there too. `field_actions` maps a Jira field ID or
exact name to a key (for example, `{"Story Points":"P"}`). Press `g` in issue details to browse fields
Jira permits editing on that issue. Modal/editor navigation retains its context-specific Vim-style keys.

On the shared issue table: `c` copies the key, `C` the URL, `y` the summary/title, and `D` the description.
Use `P` for sprint scope selection and `J` for an ad-hoc JQL view.

---

## Troubleshooting

- **Auth / URL:** No trailing slash on `JIRA_URL`. Authentication defaults to `auto`: a Base64-encoded `email:token` matching `JIRA_EMAIL` is sent directly as Basic auth; other values are sent as Bearer tokens. Use `JIRA_AUTH_TYPE=basic` for raw email/API-token authentication (already-encoded credentials also work without double encoding), or `JIRA_AUTH_TYPE=bearer` to force Bearer authentication.
- **External API:** Set `JIRA_BACKEND_URL` if the embedded server is not used; the TUI defaults to `http://localhost:8000`.
- **Build:** Run `task build` or `go build` from repo root so the `go.work` module is used.

---

## Project layout

```
<repository-root>/
├── go.work              # Go workspace (use ./tui)
├── tui/
│   ├── cmd/jira-tui/    # main() entry
│   ├── cmd/jira-notify/ # notification inbox fetcher/CLI
│   └── internal/        # UI, api client, embedded server, Jira client, notify store
├── config/              # Configuration examples
├── bin/                 # Built binary (gitignored)
├── Taskfile.yml
└── .env.example
```
