# Jira Dash

A keyboard-first Jira client for the work you do every day: find issues, update
fields, assign subtasks with autocomplete, and check activity. Keep the common actions one shortcut away;
leave the rest to Jira.

[Website & demo](https://vimcity.github.io/jira-dash/) · [Setup](docs/SETUP.md) · [Agent guide](AGENTS.md)

[![Jira Dash showing a saved view with fictional issues](docs/assets/terminal-preview.png)](https://vimcity.github.io/jira-dash/#demo)

## Quick start

From a checkout, with **Go 1.25.4+** and Jira API access:

```sh
cp .env.example .env
# Set your Jira URL, email, API token, and project key in .env.
go build -trimpath -o bin/jira-tui ./tui/cmd/jira-tui/
./bin/jira-tui
```

Press `?` for shortcuts and `Ctrl+T` on the dashboard for themes. A Nerd Font
is recommended for icons. Keep `.env` private.

Independent project; not affiliated with Atlassian.
