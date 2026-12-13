package notify

import (
	"regexp"
	"strings"
	"time"

	"github.com/vimcity/jira-dash/internal/api"
)

// BaseURL is the Jira site root used to build issue URLs; set by the CLI.
var BaseURL string

func issueURL(issue api.Issue) string {
	if BaseURL == "" {
		return ""
	}
	return strings.TrimRight(BaseURL, "/") + "/browse/" + issue.Key
}

// Event is a freshly derived notification candidate.
type Event struct {
	ID     string
	Kind   EventKind
	Key    string
	Actor  string
	Detail string
	At     time.Time
}

// ApplyRun merges one fetch into the inbox, index, and state, returning the
// events worth notifying about. On the very first run (state.LastRun == 0) it
// only seeds state so historical comments do not flood the inbox.
//
// open holds the current in-scope issues; comments holds comments for the
// issues updated since the previous run (fetch layer decides which);
// changelogs optionally holds changelog histories for those same issues and
// is used to attribute status/new events to the person who caused them;
// selfNames are identifiers of the authenticated user used to skip own
// comments.
func ApplyRun(
	prevInbox *Inbox,
	prevIndex *Index,
	state *State,
	open []api.Issue,
	comments map[string][]api.Comment,
	changelogs map[string][]api.ChangelogItem,
	selfNames []string,
	now time.Time,
) (*Inbox, *Index, *State, []Event) {
	firstRun := state.LastRun == 0
	since := time.Unix(state.LastRun, 0)

	byKey := make(map[string]api.Issue, len(open))
	for _, issue := range open {
		byKey[issue.Key] = issue
	}

	var events []Event
	openKeys := make(map[string]bool, len(open))
	lastStatus := make(map[string]string, len(open))
	inScope := make(map[string]bool, len(open))

	for _, issue := range open {
		openKeys[issue.Key] = true
		lastStatus[issue.Key] = issue.Status.Name
		inScope[issue.Key] = true

		recent := issue.Updated.After(since) || firstRun

		if !firstRun && recent && !state.InScope[issue.Key] {
			ev := Event{
				ID:   "new:" + issue.Key,
				Kind: KindNew,
				Key:  issue.Key,
				At:   issue.Updated,
			}
			if item, ok := latestFieldChange(changelogs[issue.Key], "assignee"); ok && !isSelf(item.Author, selfNames) {
				ev.Actor = displayName(item.Author)
				ev.Detail = "assigned to you"
			}
			events = append(events, ev)
		}
		if !firstRun && recent {
			if prev, ok := state.LastStatus[issue.Key]; ok && prev != issue.Status.Name {
				ev := Event{
					ID:     "status:" + issue.Key + ":" + issue.Status.Name,
					Kind:   KindStatus,
					Key:    issue.Key,
					Detail: "moved to " + issue.Status.Name,
					At:     issue.Updated,
				}
				// Attribute the move when the changelog knows who did it and from where.
				if item, ok := latestStatusChange(changelogs[issue.Key], issue.Status.Name); ok {
					ev.Actor = displayName(item.Author)
					ev.At = item.Created
					if item.FromText != "" && item.ToText != "" {
						ev.Detail = item.FromText + " → " + item.ToText
					}
				}
				events = append(events, ev)
			}
		}

		seen := comments[issue.Key]
		ids := make([]string, 0, len(seen))
		for _, co := range seen {
			ids = append(ids, co.ID)
			if firstRun || state.commentSeen(issue.Key, co.ID) {
				continue
			}
			if isSelf(co.Author, selfNames) {
				continue
			}
			events = append(events, Event{
				ID:     "comment:" + co.ID,
				Kind:   KindComment,
				Key:    issue.Key,
				Actor:  displayName(co.Author),
				Detail: commentPreview(co.Body),
				At:     co.Created,
			})
		}
		state.markCommentsSeen(issue.Key, ids)
	}

	// Only track state for issues still in scope; stale entries are dropped.
	state.LastStatus = lastStatus
	state.InScope = inScope
	state.LastRun = now.Unix()

	inbox := mergeEvents(prevInbox, byKey, events, now)
	index := buildIndex(prevIndex, byKey, now)
	return inbox, index, state, events
}

func mergeEvents(prev *Inbox, byKey map[string]api.Issue, events []Event, now time.Time) *Inbox {
	inbox := &Inbox{Epoch: now.Unix()}
	itemByKey := make(map[string]*InboxItem, len(prev.Items)+len(events))
	for i := range prev.Items {
		item := prev.Items[i]
		inbox.Items = append(inbox.Items, item)
		itemByKey[inbox.Items[len(inbox.Items)-1].Key] = &inbox.Items[len(inbox.Items)-1]
	}

	for _, ev := range events {
		issue, ok := byKey[ev.Key]
		if !ok {
			continue
		}
		item, ok := itemByKey[ev.Key]
		if !ok {
			inbox.Items = append(inbox.Items, InboxItem{
				Key:       issue.Key,
				Summary:   issue.Summary,
				Status:    issue.Status.Name,
				IssueType: issue.IssueType.Name,
				URL:       issueURL(issue),
				UpdatedAt: issue.Updated,
			})
			item = &inbox.Items[len(inbox.Items)-1]
			itemByKey[ev.Key] = item
		}
		// Refresh metadata even when the event was already recorded.
		item.Summary = issue.Summary
		item.Status = issue.Status.Name
		item.IssueType = issue.IssueType.Name
		item.URL = issueURL(issue)
		item.UpdatedAt = issue.Updated

		duplicate := false
		for _, existing := range item.Events {
			if existing.ID == ev.ID {
				duplicate = true
				break
			}
		}
		if !duplicate {
			item.Events = append(item.Events, InboxEvent{
				ID:     ev.ID,
				Kind:   ev.Kind,
				Actor:  ev.Actor,
				Detail: ev.Detail,
				At:     ev.At,
			})
		}
	}
	return inbox
}

func buildIndex(prev *Index, byKey map[string]api.Issue, now time.Time) *Index {
	index := &Index{Epoch: now.Unix()}
	seen := make(map[string]bool, len(prev.Issues))
	for _, issue := range prev.Issues {
		if current, ok := byKey[issue.Key]; ok {
			index.Issues = append(index.Issues, indexIssue(current))
			seen[issue.Key] = true
		} else {
			// Keep issues that left the open scope for a while so search and
			// recent history still resolve them offline.
			index.Issues = append(index.Issues, issue)
			seen[issue.Key] = true
		}
	}
	for key, issue := range byKey {
		if !seen[key] {
			index.Issues = append(index.Issues, indexIssue(issue))
		}
	}
	return index
}

func indexIssue(issue api.Issue) IndexIssue {
	assignee := ""
	if issue.Assignee != nil {
		assignee = displayName(*issue.Assignee)
	}
	return IndexIssue{
		Key:       issue.Key,
		Summary:   issue.Summary,
		Status:    issue.Status.Name,
		IssueType: issue.IssueType.Name,
		Assignee:  assignee,
		UpdatedAt: issue.Updated,
		URL:       issueURL(issue),
	}
}

// MergeIndex folds remote search results into the index (stale-while-revalidate
// for offline search) and returns the merged index.
func MergeIndex(prev *Index, fetched []api.Issue, now time.Time) *Index {
	index := &Index{Epoch: now.Unix()}
	byKey := make(map[string]IndexIssue, len(prev.Issues)+len(fetched))
	order := make([]string, 0, len(prev.Issues)+len(fetched))
	for _, issue := range prev.Issues {
		byKey[issue.Key] = issue
		order = append(order, issue.Key)
	}
	for _, issue := range fetched {
		if _, ok := byKey[issue.Key]; !ok {
			order = append(order, issue.Key)
		}
		byKey[issue.Key] = indexIssue(issue)
	}
	for _, key := range order {
		index.Issues = append(index.Issues, byKey[key])
	}
	return index
}

// SearchIndex matches key exactly first, then summary/key substrings, then
// fuzzy subsequence matches.
func SearchIndex(index *Index, query string) []IndexIssue {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	upper := strings.ToUpper(query)
	var exact, substring, fuzzy []IndexIssue
	lower := strings.ToLower(query)
	for _, issue := range index.Issues {
		switch {
		case strings.EqualFold(issue.Key, upper):
			exact = append(exact, issue)
		case strings.Contains(strings.ToLower(issue.Summary), lower) ||
			strings.Contains(strings.ToLower(issue.Key), lower):
			substring = append(substring, issue)
		case fuzzyMatch(issue.Summary, query) || fuzzyMatch(issue.Key, query):
			fuzzy = append(fuzzy, issue)
		}
	}
	results := append(exact, substring...)
	results = append(results, fuzzy...)
	return results
}

// fuzzyMatch reports whether every rune of pattern appears in text in order.
func fuzzyMatch(text, pattern string) bool {
	text = strings.ToLower(text)
	pattern = strings.ToLower(pattern)
	ti := 0
	for _, pc := range pattern {
		found := false
		for ; ti < len(text); ti++ {
			if rune(text[ti]) == pc {
				ti++
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func isSelf(user api.User, selfNames []string) bool {
	candidates := []string{user.Name, user.Email, user.DisplayName, user.Key}
	localPart := user.Name
	if at := strings.IndexByte(user.Email, '@'); at > 0 {
		localPart = user.Email[:at]
	}
	if localPart != "" {
		candidates = append(candidates, localPart)
	}
	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		for _, self := range selfNames {
			if strings.EqualFold(candidate, self) {
				return true
			}
		}
	}
	return false
}

func displayName(user api.User) string {
	if strings.TrimSpace(user.DisplayName) != "" {
		return user.DisplayName
	}
	if strings.TrimSpace(user.Name) != "" {
		return user.Name
	}
	return user.Email
}

// SanitizeJiraText is the exported form of sanitizeJiraText. Callers such as
// the TUI inbox modal apply it at render time so cached text that predates the
// write-time sanitizer can never garble the display.
func SanitizeJiraText(s string) string { return sanitizeJiraText(s) }

// commentPreview flattens a Jira comment body into a single clean line for
// display: it strips carriage returns and exotic spaces (which otherwise
// overwrite the terminal line), reduces Jira wiki markup, and truncates on a
// rune boundary so multi-byte characters are never split.
func commentPreview(body string) string {
	// Store the full sanitized body: the inbox modal wraps and caps display,
	// and native notifications truncate separately.
	return sanitizeJiraText(body)
}

var (
	reJiraBlockMark = regexp.MustCompile(`\{noformat(?::[^}]*)?\}|\{code(?::[^}]*)?\}`)
	reJiraImage     = regexp.MustCompile(`!![^!\n]+!!|![^!\n]+!|\^[^\^\n]+\^`)
	reJiraMention   = regexp.MustCompile(`\[~([^\]\|\n]+)(?:\|[^\]\n]+)?\]`)
	reJiraLinkText  = regexp.MustCompile(`\[([^|\]\n]+)\|([^\]\n]+)\]`)
	reJiraBareLink  = regexp.MustCompile(`\[([^\]\|\n]+)\]`)
	reJiraBold      = regexp.MustCompile(`\*([^*\n]+)\*`)
	reJiraItalic    = regexp.MustCompile(`_([^_\n]+)_`)
	reJiraMono      = regexp.MustCompile(`\{\{([^}\n]+)\}\}`)
	reSpaces        = regexp.MustCompile(`[ \t]{2,}`)
)

// sanitizeJiraText turns a raw Jira body into a safe single-line string for
// terminal display.
func sanitizeJiraText(s string) string {
	// Carriage returns and exotic spaces overwrite or widen terminal cells.
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	s = strings.ReplaceAll(s, "\u00a0", " ") // non-breaking space
	s = strings.ReplaceAll(s, "\u200b", "")  // zero-width space
	s = strings.ReplaceAll(s, "\u200c", "")
	s = strings.ReplaceAll(s, "\u200d", "")

	// Strip block markers but keep their content.
	s = reJiraBlockMark.ReplaceAllString(s, " ")
	// Mentions: [~user@domain] or [~user|Display] -> @user.
	s = reJiraMention.ReplaceAllStringFunc(s, func(m string) string {
		sub := reJiraMention.FindStringSubmatch(m)
		if len(sub) < 2 {
			return m
		}
		name := sub[1]
		if at := strings.Index(name, "@"); at > 0 {
			name = name[:at]
		}
		return "@" + name
	})
	// Links: [text|url] -> text, [url] -> url.
	s = reJiraLinkText.ReplaceAllString(s, "$1")
	s = reJiraBareLink.ReplaceAllString(s, "$1")
	// Emphasis markers.
	s = reJiraBold.ReplaceAllString(s, "$1")
	s = reJiraItalic.ReplaceAllString(s, "$1")
	s = reJiraMono.ReplaceAllString(s, "$1")
	// Images/attachments last: the [image] placeholder must not be re-eaten by
	// the link regex above.
	s = reJiraImage.ReplaceAllString(s, " [image] ")

	s = reSpaces.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// latestFieldChange returns the newest changelog item for a field.
func latestFieldChange(items []api.ChangelogItem, field string) (api.ChangelogItem, bool) {
	var found api.ChangelogItem
	ok := false
	for _, item := range items {
		if item.Field != field {
			continue
		}
		if !ok || item.Created.After(found.Created) {
			found = item
			ok = true
		}
	}
	return found, ok
}

// latestStatusChange returns the newest changelog entry moving an issue to
// the given status name.
func latestStatusChange(items []api.ChangelogItem, toStatus string) (api.ChangelogItem, bool) {
	var found api.ChangelogItem
	ok := false
	for _, item := range items {
		if item.Field != "status" || item.ToText != toStatus {
			continue
		}
		if !ok || item.Created.After(found.Created) {
			found = item
			ok = true
		}
	}
	return found, ok
}
