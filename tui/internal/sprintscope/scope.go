package sprintscope

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/rgaur/jira-tui/internal/api"
	"github.com/rgaur/jira-tui/internal/config"
)

var sprintLaneNumberPattern = regexp.MustCompile(`(?i)^(.+?)-(\d+)(\s|$)`)

// ResolveCurrentScope finds the primary active sprint and numbered sibling lanes
// (e.g. Team-1 + Team-2 with the same start date). Parallel sprint lanes are
// treated as one logical "current sprint" in the TUI.
func ResolveCurrentScope(client *api.Client) (primary *api.Sprint, siblings []api.Sprint, sprintIDs []string, err error) {
	if client == nil {
		return nil, nil, nil, nil
	}

	active, err := client.ListSprints("active")
	if err != nil {
		return nil, nil, nil, err
	}
	if len(active) == 0 {
		return nil, nil, nil, nil
	}

	pairLanes := config.PairSprintLanesEnabled()
	primary = &active[0]
	if pairLanes {
		primary = pickPrimarySprint(active)
	}
	sprintIDs = []string{primary.ID}
	if !pairLanes {
		return primary, nil, sprintIDs, nil
	}
	seenSibling := map[string]bool{}

	appendSibling := func(sprint api.Sprint) {
		if seenSibling[sprint.ID] {
			return
		}
		siblings = append(siblings, sprint)
		sprintIDs = appendUniqueString(sprintIDs, sprint.ID)
		seenSibling[sprint.ID] = true
	}

	for _, sprint := range findSiblingSprints(*primary, active) {
		appendSibling(sprint)
	}

	// Parallel sprint boards sometimes keep the sibling in "future" even while it has work.
	future, ferr := client.ListSprints("future")
	if ferr == nil {
		for _, sprint := range findSiblingSprints(*primary, future) {
			appendSibling(sprint)
		}
	}

	return primary, siblings, sprintIDs, nil
}

// SprintIDs returns Jira sprint IDs for the primary lane plus any siblings.
func SprintIDs(primary *api.Sprint, siblings []api.Sprint) []string {
	if primary == nil {
		return nil
	}
	ids := []string{primary.ID}
	for _, sprint := range siblings {
		ids = appendUniqueString(ids, sprint.ID)
	}
	return ids
}

// SprintInClause returns JQL for the current sprint scope.
func SprintInClause(sprintIDs []string) string {
	if len(sprintIDs) == 0 {
		return "sprint in openSprints()"
	}
	return "sprint in (" + strings.Join(sprintIDs, ", ") + ")"
}

// FormatScopeTitle renders a compact title for paired lanes such as
// "Team-1 + Team-2 Sprint 42 (1/1-1/14)".
func FormatScopeTitle(primary *api.Sprint, siblings []api.Sprint) string {
	if primary == nil {
		return "None"
	}
	if len(siblings) == 0 {
		return primary.Name
	}

	lanes := []string{sprintLaneLabel(primary.Name)}
	for _, sprint := range siblings {
		if lane := sprintLaneLabel(sprint.Name); lane != "" {
			lanes = append(lanes, lane)
		}
	}
	if len(lanes) >= 2 && lanes[0] != "" {
		title := strings.Join(lanes, " + ")
		if suffix := sprintTitleSuffixAfterLane(primary.Name); suffix != "" {
			title += " " + suffix
		}
		return title
	}

	names := []string{primary.Name}
	for _, sprint := range siblings {
		names = append(names, sprint.Name)
	}
	return strings.Join(names, " + ")
}

func pickPrimarySprint(sprints []api.Sprint) *api.Sprint {
	for i := range sprints {
		_, num, ok := sprintLaneNumber(sprints[i].Name)
		if ok && num == 1 {
			return &sprints[i]
		}
	}
	return &sprints[0]
}

func findSiblingSprints(primary api.Sprint, candidates []api.Sprint) []api.Sprint {
	var siblings []api.Sprint
	seen := map[string]bool{primary.ID: true}
	for _, candidate := range candidates {
		if seen[candidate.ID] || !isSiblingSprint(primary, candidate) {
			continue
		}
		siblings = append(siblings, candidate)
		seen[candidate.ID] = true
	}
	return siblings
}

func isSiblingSprint(primary, candidate api.Sprint) bool {
	if primary.ID == candidate.ID {
		return false
	}
	if !sameCalendarDay(primary.StartDate, candidate.StartDate) {
		return false
	}

	pPrefix, pNum, pok := sprintLaneNumber(primary.Name)
	cPrefix, cNum, cok := sprintLaneNumber(candidate.Name)
	if !pok || !cok {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(pPrefix), strings.TrimSpace(cPrefix)) && pNum == 1 && cNum == 2
}

func sprintLaneNumber(name string) (prefix string, num int, ok bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", 0, false
	}

	match := sprintLaneNumberPattern.FindStringSubmatch(name)
	if len(match) != 4 {
		return "", 0, false
	}

	n, err := strconv.Atoi(match[2])
	if err != nil {
		return "", 0, false
	}
	return strings.TrimSpace(match[1]), n, true
}

func sprintLaneLabel(name string) string {
	prefix, num, ok := sprintLaneNumber(name)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%s-%d", prefix, num)
}

func sprintTitleSuffixAfterLane(name string) string {
	prefix, num, ok := sprintLaneNumber(name)
	if !ok {
		return ""
	}
	lane := fmt.Sprintf("%s-%d", prefix, num)
	idx := strings.Index(name, lane)
	if idx < 0 {
		return ""
	}
	return strings.TrimSpace(name[idx+len(lane):])
}

func sameCalendarDay(a, b *time.Time) bool {
	if a == nil || b == nil {
		return false
	}
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func appendUniqueString(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
