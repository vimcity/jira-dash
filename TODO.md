# Jira TUI Query Views — Status and Follow-ups

## Goal

One shared issue-table experience. The table is driven by JQL; common local filters and table
operations apply to every query. Users can run ad-hoc JQL, recall history, save and rename named
views, and pin up to ten views as query tabs.

## Follow-ups

- [ ] Verify on the user's Jira instance that the three build field names resolve and their values
  render as expected; configure custom-field IDs if the instance uses different labels.
- [x] Improve JQL completion from token-prefix suggestions to context-aware field/operator/value
  suggestions (the current editor has basic prefix suggestions and Tab completion).
- [ ] Consider view deletion and reordering after the save/rename/pin workflow has been used.
- [ ] Remove the legacy `Resolver` compatibility path after old user dashboard files have migrated.

## Explicitly deferred

- No AI/local-model query builder: no demonstrated workflow need. Ad-hoc JQL, history, and saved
  views cover the current search workflow without another runtime dependency.

## Verification

- `go test ./tui/...`
- `task build`
