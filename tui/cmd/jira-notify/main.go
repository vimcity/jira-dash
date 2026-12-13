// jira-notify keeps a cache-backed Jira inbox: it fetches activity on issues
// you are involved in, stores unread/read events plus a searchable issue index
// under JIRA_NOTIFY_DIR, and notifies only about what changed since last run.
//
// Subcommands:
//
//	run            fetch, then notify about new events (what launchd runs)
//	fetch          fetch and refresh the cache only
//	backfill       seed the inbox with recent history from per-issue changelogs
//	list           print the cached inbox (unread first)
//	search TEXT    search the local index by key or title (--remote falls back to JQL)
//	mark KEY...    mark events for the given issue keys as read
//	mark-all       mark every event as read
//	test [TEXT]    send one notification through the configured backend
//	install [SEC]  install the LaunchAgent (default every 600s)
//	uninstall      remove the LaunchAgent
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/vimcity/jira-dash/internal/api"
	"github.com/vimcity/jira-dash/internal/config"
	"github.com/vimcity/jira-dash/internal/jira"
	"github.com/vimcity/jira-dash/internal/notify"
)

const (
	label            = "org.dotfiles.jira-notify"
	assignedJQL      = "assignee = currentUser() AND statusCategory != Done"
	watchedJQL       = "watcher = currentUser() AND assignee != currentUser() AND statusCategory != Done"
	commentFetchCap  = 25 // max issues whose comments we inspect per run
	maxInboxAge      = 14 * 24 * time.Hour
	inboxCap         = 100
	searchRemoteCap  = 20
	firstRunLookback = 24 * time.Hour
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "jira-notify:", err)
		os.Exit(1)
	}
}

func run(argv []string) error {
	if len(argv) == 0 {
		return fmt.Errorf("usage: jira-notify <run|fetch|list|search|mark|mark-all|test|install|uninstall> [args]")
	}
	cmd, args := argv[0], argv[1:]
	switch cmd {
	case "run":
		return cmdRun(args)
	case "fetch":
		res, err := fetch()
		if err != nil {
			return err
		}
		fmt.Printf("%d in-scope issues cached in %s (%d unread)\n",
			len(res.issues), filepath.Join(res.dir, "inbox.json"), notify.UnreadCount(res.inbox))
		return nil
	case "backfill":
		return cmdBackfill(args)
	case "list":
		return cmdList(args)
	case "search":
		return cmdSearch(args)
	case "mark":
		return cmdMark(args)
	case "mark-all":
		return cmdMarkAll()
	case "test":
		return cmdTest(args)
	case "install":
		return cmdInstall(args)
	case "uninstall":
		return cmdUninstall()
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func loadEnv() {
	if file := strings.TrimSpace(os.Getenv("JIRA_NOTIFY_ENV_FILE")); file != "" {
		config.LoadDotEnvFile(file)
	}
	config.LoadDotEnv()
}

func envInt(name string, def int) int {
	if v, err := strconv.Atoi(strings.TrimSpace(os.Getenv(name))); err == nil && v > 0 {
		return v
	}
	return def
}

func backend() string {
	if b := strings.TrimSpace(os.Getenv("JIRA_NOTIFY_BACKEND")); b != "" {
		return b
	}
	return "auto"
}

type fetched struct {
	inbox    *notify.Inbox
	index    *notify.Index
	state    *notify.State
	events   []notify.Event
	dir      string
	issues   []api.Issue
	comments map[string][]api.Comment
}

// fetch pulls in-scope issues plus recent comments, applies them to the cache,
// and persists inbox.json / index.json / state.json.
func fetch() (*fetched, error) {
	loadEnv()
	cfg, err := config.FromEnvGlobal()
	if err != nil {
		return nil, err
	}
	client := jira.NewClient(cfg)
	notify.BaseURL = cfg.JiraURL

	dir, err := notify.Dir()
	if err != nil {
		return nil, err
	}
	inbox, err := notify.LoadInbox(dir)
	if err != nil {
		return nil, err
	}
	index, err := notify.LoadIndex(dir)
	if err != nil {
		return nil, err
	}
	state, err := notify.LoadState(dir)
	if err != nil {
		return nil, err
	}

	// Two queries avoid the single-page 100-result truncation of one combined JQL.
	assigned, err := client.SearchIssues(assignedJQL, 100)
	if err != nil {
		return nil, fmt.Errorf("search assigned issues: %w", err)
	}
	watched, err := client.SearchIssues(watchedJQL, 100)
	if err != nil {
		return nil, fmt.Errorf("search watched issues: %w", err)
	}
	issues := mergeIssues(assigned, watched)

	selfNames := selfIdentifiers(client, cfg)
	since := time.Unix(state.LastRun, 0)
	if state.LastRun == 0 {
		since = time.Now().Add(-firstRunLookback)
	}

	comments := make(map[string][]api.Comment)
	changelogs := make(map[string][]api.ChangelogItem)
	fetchedCount := 0
	for _, issue := range issues {
		if fetchedCount >= commentFetchCap {
			break
		}
		if !issue.Updated.After(since) && state.LastRun != 0 {
			continue
		}
		notes, err := client.GetComments(issue.Key)
		if err != nil {
			continue // best effort; next run retries via updated timestamp
		}
		comments[issue.Key] = notes
		if history, err := client.GetChangelog(issue.Key); err == nil {
			changelogs[issue.Key] = history
		}
		fetchedCount++
	}

	// First run: seed recent history transparently so the inbox is not empty
	// (Jira's global activity API is disabled on this instance; per-issue
	// changelogs are the source). Best effort — a failure here must not wedge
	// the poller.
	firstRun := state.LastRun == 0

	now := time.Now()
	newInbox, scopeIndex, newState, events := notify.ApplyRun(inbox, index, state, issues, comments, changelogs, selfNames, now)
	if firstRun {
		newInbox, _, err = seedHistory(client, cfg, newInbox, newState, issues,
			commentFetchCap, 14*24*time.Hour, now.Add(-24*time.Hour), now)
		if err != nil {
			fmt.Fprintln(os.Stderr, "jira-notify: history seed skipped:", err)
		}
	}

	// Widen the search index beyond notify scope: recently updated project
	// issues let jump-to-issue and title search work without a notification.
	newIndex := scopeIndex
	if cfg.JiraProjectKey != "" {
		if extra, err := client.SearchIssues(fmt.Sprintf(
			"project = %s AND updated >= \"-%dd\" ORDER BY updated DESC",
			cfg.JiraProjectKey, envInt("JIRA_NOTIFY_INDEX_DAYS", 14)), 100); err == nil {
			newIndex = notify.MergeIndex(scopeIndex, extra, now)
		}
	}

	openKeys := make(map[string]bool, len(issues))
	for _, issue := range issues {
		openKeys[issue.Key] = true
	}
	notify.Prune(newInbox, openKeys, maxInboxAge, now, inboxCap)
	notify.SortInbox(newInbox)

	if err := notify.SaveInbox(dir, newInbox); err != nil {
		return nil, err
	}
	if err := notify.SaveIndex(dir, newIndex); err != nil {
		return nil, err
	}
	if err := newState.Save(); err != nil {
		return nil, err
	}
	return &fetched{
		inbox: newInbox, index: newIndex, state: newState, events: events,
		dir: dir, issues: issues, comments: comments,
	}, nil
}

// mergeIssues dedupes two search results by key, keeping search order.
func mergeIssues(a, b []api.Issue) []api.Issue {
	seen := make(map[string]bool, len(a)+len(b))
	out := make([]api.Issue, 0, len(a)+len(b))
	for _, list := range [][]api.Issue{a, b} {
		for _, issue := range list {
			if !seen[issue.Key] {
				seen[issue.Key] = true
				out = append(out, issue)
			}
		}
	}
	return out
}

func selfIdentifiers(client *jira.Client, cfg *config.Config) []string {
	names := []string{cfg.JiraEmail}
	if at := strings.IndexByte(cfg.JiraEmail, '@'); at > 0 {
		names = append(names, cfg.JiraEmail[:at])
	}
	if me, err := client.CurrentUser(); err == nil {
		names = append(names, me.Name, me.DisplayName, me.Email, me.Key)
	}
	return names
}

func cmdRun(args []string) error {
	if notify.PersonalMachine() {
		return nil // personal machine: no work-Jira poller or notifications
	}
	noNotify := hasFlag(args, "--no-notify")
	dry := hasFlag(args, "--dry-run")
	res, err := fetch()
	if err != nil {
		return err
	}
	maxNotify := envInt("JIRA_NOTIFY_MAX", 8)
	quiet := time.Duration(envInt("JIRA_NOTIFY_QUIET", 900)) * time.Second
	now := time.Now()

	var toNotify []notify.Event
	for _, ev := range res.events {
		if res.state.Notified[ev.ID] {
			continue
		}
		if last, ok := res.state.LastNotified[ev.Key]; ok && now.Unix()-last < int64(quiet.Seconds()) {
			continue
		}
		toNotify = append(toNotify, ev)
	}

	if dry {
		for _, ev := range toNotify {
			fmt.Printf("%-8s %s %s\n", ev.Kind, ev.Key, notify.Shorten(strings.TrimSpace(ev.Actor+" "+ev.Detail), 90))
		}
		fmt.Printf("%d in-scope issues, %d unread, %d would notify\n",
			len(res.issues), notify.UnreadCount(res.inbox), len(toNotify))
		return nil
	}
	if noNotify {
		fmt.Printf("%d in-scope issues cached in %s\n", len(res.issues), filepath.Join(res.dir, "inbox.json"))
		return nil
	}

	sent := 0
	for _, ev := range toNotify {
		if sent >= maxNotify {
			break
		}
		title := fmt.Sprintf("Jira %s · %s", ev.Kind, ev.Key)
		body := ev.Key + " " + notify.Shorten(strings.TrimSpace(ev.Actor+" "+ev.Detail), 120)
		if err := notify.Send(backend(), title, body); err != nil {
			fmt.Fprintln(os.Stderr, "notify:", err)
			continue
		}
		res.state.Notified[ev.ID] = true
		res.state.LastNotified[ev.Key] = now.Unix()
		markEventRead(res.inbox, ev.ID)
		sent++
	}
	if len(toNotify) > maxNotify {
		_ = notify.Send(backend(), "Jira inbox", fmt.Sprintf("%d more events; run jira-notify list", len(toNotify)-maxNotify))
	}
	if err := res.state.Save(); err != nil {
		return err
	}
	if sent > 0 {
		if err := notify.SaveInbox(res.dir, res.inbox); err != nil {
			return err
		}
	}
	fmt.Printf("%d in-scope issues, %d notifications%s\n", len(res.issues), sent,
		map[bool]string{true: fmt.Sprintf(" (capped at %d)", maxNotify)}[len(toNotify) > maxNotify])
	return nil
}

func markEventRead(inbox *notify.Inbox, eventID string) {
	for i := range inbox.Items {
		for j := range inbox.Items[i].Events {
			if inbox.Items[i].Events[j].ID == eventID {
				inbox.Items[i].Events[j].Read = true
			}
		}
	}
}

// cmdBackfill seeds the inbox with recent history (status moves, assignments,
// and comments) from per-issue changelogs, then stamps state so subsequent live
// runs start from now and do not re-fire historical events. It is the offline
// stand-in for a global activity feed, which this Jira instance disables.
func cmdBackfill(args []string) error {
	loadEnv()
	cfg, err := config.FromEnvGlobal()
	if err != nil {
		return err
	}
	client := jira.NewClient(cfg)
	notify.BaseURL = cfg.JiraURL

	dir, err := notify.Dir()
	if err != nil {
		return err
	}
	inbox, err := notify.LoadInbox(dir)
	if err != nil {
		return err
	}
	state, err := notify.LoadState(dir)
	if err != nil {
		return err
	}

	lookback := time.Duration(envInt("JIRA_NOTIFY_BACKFILL_DAYS", 14)) * 24 * time.Hour
	maxIssues := envInt("JIRA_NOTIFY_BACKFILL_MAX", 50)
	unreadHours := envInt("JIRA_NOTIFY_BACKFILL_UNREAD_HOURS", 24)
	now := time.Now()

	assigned, err := client.SearchIssues(assignedJQL, 100)
	if err != nil {
		return fmt.Errorf("search assigned issues: %w", err)
	}
	watched, err := client.SearchIssues(watchedJQL, 100)
	if err != nil {
		return fmt.Errorf("search watched issues: %w", err)
	}
	issues := mergeIssues(assigned, watched)

	inbox, added, err := seedHistory(client, cfg, inbox, state, issues, maxIssues, lookback,
		now.Add(-time.Duration(unreadHours)*time.Hour), now)
	if err != nil {
		return err
	}

	openKeys := make(map[string]bool, len(issues))
	for _, issue := range issues {
		openKeys[issue.Key] = true
	}
	notify.Prune(inbox, openKeys, maxInboxAge, now, inboxCap)
	notify.SortInbox(inbox)

	if err := notify.SaveInbox(dir, inbox); err != nil {
		return err
	}
	if err := state.Save(); err != nil {
		return err
	}
	fmt.Printf("backfilled %d event(s) (last %dd); %d unread in inbox\n",
		added, int(lookback.Hours()/24), notify.UnreadCount(inbox))
	return nil
}

// seedHistory scans the most recently updated in-scope issues, derives
// historical events from their changelogs and comments, merges them into the
// inbox, and stamps state (seen comments, last status, notified IDs, last run)
// so live runs continue from now without re-firing. Returns the inbox and the
// number of events recorded.
func seedHistory(
	client *jira.Client,
	cfg *config.Config,
	inbox *notify.Inbox,
	state *notify.State,
	issues []api.Issue,
	maxIssues int,
	lookback time.Duration,
	unreadSince time.Time,
	now time.Time,
) (*notify.Inbox, int, error) {
	since := now.Add(-lookback)
	ordered := append([]api.Issue(nil), issues...)
	sort.SliceStable(ordered, func(a, b int) bool { return ordered[a].Updated.After(ordered[b].Updated) })
	if len(ordered) > maxIssues {
		ordered = ordered[:maxIssues]
	}

	selfNames := selfIdentifiers(client, cfg)
	byKey := make(map[string]api.Issue, len(ordered))
	var allEvents []notify.Event
	for _, issue := range ordered {
		byKey[issue.Key] = issue
		changelog, clErr := client.GetChangelog(issue.Key)
		if clErr != nil {
			continue // best effort
		}
		var comments []api.Comment
		if notes, cErr := client.GetComments(issue.Key); cErr == nil {
			comments = notes
		}
		allEvents = append(allEvents, notify.DeriveHistory(issue.Key, changelog, comments, selfNames, since)...)
		ids := make([]string, 0, len(comments))
		for _, co := range comments {
			ids = append(ids, co.ID)
		}
		state.MarkCommentsSeen(issue.Key, ids)
	}

	inbox, recorded := notify.MergeHistory(inbox, byKey, allEvents, unreadSince, now)
	for _, id := range recorded {
		state.Notified[id] = true
	}
	for key, issue := range byKey {
		state.LastStatus[key] = issue.Status.Name
		state.InScope[key] = true
	}
	state.LastRun = now.Unix()
	return inbox, len(recorded), nil
}

func hasFlag(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

func cmdList(args []string) error {
	dir, err := notify.Dir()
	if err != nil {
		return err
	}
	inbox, err := notify.LoadInbox(dir)
	if err != nil {
		return err
	}
	showAll := hasFlag(args, "--all")
	now := time.Now()
	printed := 0
	for _, item := range inbox.Items {
		if !showAll && !item.Unread() {
			continue
		}
		latest := item.HeadlineEvent()
		suffix := ""
		if latest != nil {
			suffix = fmt.Sprintf("  [%s %s · %s]", latest.Kind, notify.Shorten(strings.TrimSpace(latest.Actor+" "+latest.Detail), 80), notify.RelativeAge(latest.At, now))
		}
		readMark := " "
		if !item.Unread() {
			readMark = "✓"
		}
		fmt.Printf("%s %-9s %-28s %-14s %s%s\n", readMark, item.Key, truncate(item.Summary, 28), item.Status, notify.RelativeAge(item.UpdatedAt, now), suffix)
		printed++
	}
	if printed == 0 {
		fmt.Println("inbox empty (run: jira-notify fetch)")
	}
	fmt.Printf("\n%d unread event(s)\n", notify.UnreadCount(inbox))
	return nil
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func cmdSearch(args []string) error {
	remote := hasFlag(args, "--remote")
	jsonOut := hasFlag(args, "--json")
	args = withoutFlag(withoutFlag(args, "--remote"), "--json")
	if len(args) == 0 {
		return fmt.Errorf("usage: jira-notify search TEXT [--remote]")
	}
	query := strings.Join(args, " ")

	loadEnv()
	dir, err := notify.Dir()
	if err != nil {
		return err
	}
	index, err := notify.LoadIndex(dir)
	if err != nil {
		return err
	}
	results := notify.SearchIndex(index, query)
	if !remote && len(results) > 0 {
		if jsonOut {
			return printSearchJSON(results)
		}
		printSearchResults(results)
		return nil
	}

	cfg, err := config.FromEnvGlobal()
	if err != nil {
		if len(results) > 0 {
			printSearchResults(results)
			return nil
		}
		fmt.Fprintln(os.Stderr, "no local matches; Jira credentials unavailable:", err)
		fmt.Println("no matches")
		return nil
	}
	client := jira.NewClient(cfg)
	notify.BaseURL = cfg.JiraURL
	jql := fmt.Sprintf("summary ~ %q OR key = %q ORDER BY updated DESC",
		strings.ReplaceAll(query, `"`, `\"`), strings.ToUpper(query))
	fetched, err := client.SearchIssues(jql, searchRemoteCap)
	if err != nil {
		if len(results) == 0 {
			fmt.Fprintln(os.Stderr, "no local matches; remote search unavailable:", err)
			fmt.Println("no matches")
			return nil
		}
		fmt.Fprintln(os.Stderr, "remote search failed:", err)
		printSearchResults(results)
		return nil
	}
	merged := notify.MergeIndex(index, fetched, time.Now())
	if err := notify.SaveIndex(dir, merged); err != nil {
		return err
	}
	// Show remote hits first, then any local-only matches.
	seen := make(map[string]bool, len(fetched))
	for _, issue := range fetched {
		seen[issue.Key] = true
	}
	var out []notify.IndexIssue
	for _, issue := range fetched {
		out = append(out, notify.IndexIssue{
			Key: issue.Key, Summary: issue.Summary, Status: issue.Status.Name,
			IssueType: issue.IssueType.Name, UpdatedAt: issue.Updated, URL: notify.BaseURL + "/browse/" + issue.Key,
		})
		if issue.Assignee != nil {
			out[len(out)-1].Assignee = issue.Assignee.DisplayName
		}
	}
	for _, issue := range results {
		if !seen[issue.Key] {
			out = append(out, issue)
		}
	}
	if len(out) == 0 {
		if jsonOut {
			return printSearchJSON(nil)
		}
		fmt.Println("no matches")
		return nil
	}
	if jsonOut {
		return printSearchJSON(out)
	}
	printSearchResults(out)
	return nil
}

func printSearchJSON(results []notify.IndexIssue) error {
	if results == nil {
		results = []notify.IndexIssue{}
	}
	data, err := json.Marshal(struct {
		Results []notify.IndexIssue `json:"results"`
	}{Results: results})
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func printSearchResults(results []notify.IndexIssue) {
	now := time.Now()
	for _, issue := range results {
		assignee := ""
		if issue.Assignee != "" {
			assignee = " @" + issue.Assignee
		}
		fmt.Printf("%-9s %-14s %-6s %s%s\n", issue.Key, issue.Status,
			notify.RelativeAge(issue.UpdatedAt, now), truncate(issue.Summary, 60), assignee)
	}
}

func withoutFlag(args []string, name string) []string {
	out := args[:0:0]
	for _, a := range args {
		if a != name {
			out = append(out, a)
		}
	}
	return out
}

func cmdMark(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: jira-notify mark KEY...")
	}
	dir, err := notify.Dir()
	if err != nil {
		return err
	}
	inbox, err := notify.LoadInbox(dir)
	if err != nil {
		return err
	}
	marked := notify.MarkKey(inbox, args...)
	if err := notify.SaveInbox(dir, inbox); err != nil {
		return err
	}
	fmt.Printf("marked %d event(s) read\n", marked)
	return nil
}

func cmdMarkAll() error {
	dir, err := notify.Dir()
	if err != nil {
		return err
	}
	inbox, err := notify.LoadInbox(dir)
	if err != nil {
		return err
	}
	marked := notify.MarkAll(inbox)
	if err := notify.SaveInbox(dir, inbox); err != nil {
		return err
	}
	fmt.Printf("marked %d event(s) read\n", marked)
	return nil
}

func cmdTest(args []string) error {
	loadEnv()
	text := "jira-notify works"
	if len(args) > 0 {
		text = strings.Join(args, " ")
	}
	return notify.Send(backend(), "Jira test", text)
}

func cmdInstall(args []string) error {
	if notify.PersonalMachine() {
		return fmt.Errorf("refusing to install jira-notify on a personal machine (personal=1)")
	}
	interval := envInt("JIRA_NOTIFY_INTERVAL", 600)
	if len(args) > 0 {
		secs, err := strconv.Atoi(args[0])
		if err != nil || secs <= 0 {
			return fmt.Errorf("invalid interval %q", args[0])
		}
		interval = secs
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return err
	}
	loadEnv()
	envFile := os.Getenv("JIRA_NOTIFY_ENV_FILE")
	if envFile == "" {
		for _, candidate := range []string{".env", "../.env"} {
			if _, err := os.Stat(candidate); err == nil {
				abs, err := filepath.Abs(candidate)
				if err == nil {
					envFile = abs
					break
				}
			}
		}
	}
	rexDir := ""
	if rex, err := exec.LookPath("rex"); err == nil {
		rexDir = filepath.Dir(rex)
	}
	agentPath := strings.Join(dedupe([]string{
		filepath.Dir(exe), rexDir,
		os.Getenv("HOME") + "/.local/bin",
		"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/bin",
	}), ":")

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	plistDir := filepath.Join(home, "Library", "LaunchAgents")
	logPath := filepath.Join(home, ".local", "state", "jira-notify.log")
	_ = os.MkdirAll(filepath.Dir(logPath), 0o755)
	plist := filepath.Join(plistDir, label+".plist")
	if err := os.MkdirAll(plistDir, 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key>
  <array>
    <string>%s</string>
    <string>run</string>
  </array>
  <key>EnvironmentVariables</key>
  <dict>
    <key>PATH</key><string>%s</string>
    <key>JIRA_NOTIFY_BACKEND</key><string>%s</string>
    <key>JIRA_NOTIFY_ENV_FILE</key><string>%s</string>
  </dict>
  <key>StartInterval</key><integer>%d</integer>
  <key>RunAtLoad</key><true/>
  <key>StandardOutPath</key><string>%s</string>
  <key>StandardErrorPath</key><string>%s</string>
</dict>
</plist>
`, label, exe, agentPath, backend(), envFile, interval, logPath, logPath)
	if err := os.WriteFile(plist, []byte(content), 0o644); err != nil {
		return err
	}
	uid := os.Getuid()
	exec.Command("launchctl", "bootout", fmt.Sprintf("gui/%d/%s", uid, label)).Run()
	if out, err := exec.Command("launchctl", "bootstrap", fmt.Sprintf("gui/%d", uid), plist).CombinedOutput(); err != nil {
		return fmt.Errorf("launchctl bootstrap: %w: %s", err, strings.TrimSpace(string(out)))
	}
	fmt.Printf("Installed %s (every %ds, log %s)\n", plist, interval, logPath)
	return nil
}

func cmdUninstall() error {
	uid := os.Getuid()
	exec.Command("launchctl", "bootout", fmt.Sprintf("gui/%d/%s", uid, label)).Run()
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	plist := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
	if err := os.Remove(plist); err != nil && !os.IsNotExist(err) {
		return err
	}
	fmt.Printf("Uninstalled %s\n", label)
	return nil
}

func dedupe(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := in[:0:0]
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
