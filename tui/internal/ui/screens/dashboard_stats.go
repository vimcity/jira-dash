package screens

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rgaur/jira-tui/internal/api"
)

type sprintStatusPoints struct {
	status  string
	tickets int
	points  int
}

type sprintIssueTypeCount struct {
	issueType string
	tickets   int
}

type sprintDeveloperPoints struct {
	name          string
	isCurrentUser bool
	points        int
	stories       int
}

type configuredTeamMember struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

type configuredTeam struct {
	Members []configuredTeamMember `json:"team_members"`
}

func loadConfiguredTeam() (configuredTeam, error) {
	paths := []string{}
	if explicit := strings.TrimSpace(os.Getenv("JIRA_TUI_TEAM_CONFIG")); explicit != "" {
		paths = append(paths, explicit)
	}
	if configHome := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); configHome != "" {
		paths = append(paths, filepath.Join(configHome, "jira-tui", "team.json"))
	} else if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "jira-tui", "team.json"))
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var team configuredTeam
		if err := json.Unmarshal(data, &team); err != nil {
			return team, err
		}
		return team, nil
	}
	return configuredTeam{}, os.ErrNotExist
}

func configuredMember(user *api.User, team configuredTeam) (configuredTeamMember, bool) {
	for _, member := range team.Members {
		for _, value := range userIdentities(user) {
			if strings.EqualFold(value, member.Username) || strings.EqualFold(value, member.DisplayName) {
				return member, true
			}
		}
	}
	return configuredTeamMember{}, false
}

type sprintAssignStats struct {
	totalTickets int
	totalPoints  int
	byStatus     []sprintStatusPoints
	byType       []sprintIssueTypeCount
	teamPoints   []sprintDeveloperPoints
}

func countSprintAssignStats(issues []api.Issue, currentUser *api.User, team configuredTeam) sprintAssignStats {
	pointsByStatus := make(map[string]int)
	ticketsByStatus := make(map[string]int)
	ticketsByType := make(map[string]int)
	totalTickets := 0
	teamPoints := make(map[string]*sprintDeveloperPoints)
	addDeveloper := func(assignee *api.User, issue api.Issue, points int) {
		if assignee == nil {
			return
		}
		name := strings.TrimSpace(assignee.DisplayName)
		if name == "" {
			return
		}
		developer := teamPoints[name]
		if developer == nil {
			developer = &sprintDeveloperPoints{name: name}
			teamPoints[name] = developer
		}
		developer.isCurrentUser = developer.isCurrentUser || sameUser(assignee, currentUser)
		developer.points += points
		if strings.EqualFold(issue.IssueType.Name, "Story") {
			developer.stories++
		}
	}

	for _, issue := range issues {
		if !issue.IssueType.ShowInIssueTable() {
			continue
		}
		if _, ok := configuredMember(issue.Assignee, team); !ok {
			continue
		}
		points := issue.EffectiveStoryPoints()
		addDeveloper(issue.Assignee, issue, points)
		if !sameUser(issue.Assignee, currentUser) {
			continue
		}
		totalTickets++
		status := issue.Status.Name
		if status == "" {
			status = "Unknown"
		}
		issueType := issue.IssueType.Name
		if issueType == "" {
			issueType = "Unknown"
		}
		pointsByStatus[status] += points
		ticketsByStatus[status]++
		ticketsByType[issueType]++
	}

	byStatus := make([]sprintStatusPoints, 0, len(pointsByStatus))
	for status, points := range pointsByStatus {
		byStatus = append(byStatus, sprintStatusPoints{status: status, tickets: ticketsByStatus[status], points: points})
	}
	sort.Slice(byStatus, func(i, j int) bool { return byStatus[i].status < byStatus[j].status })

	byType := make([]sprintIssueTypeCount, 0, len(ticketsByType))
	for issueType, tickets := range ticketsByType {
		byType = append(byType, sprintIssueTypeCount{issueType: issueType, tickets: tickets})
	}
	sort.Slice(byType, func(i, j int) bool { return byType[i].issueType < byType[j].issueType })

	developers := make([]sprintDeveloperPoints, 0, len(teamPoints))
	for _, developer := range teamPoints {
		developers = append(developers, *developer)
	}
	sort.Slice(developers, func(i, j int) bool {
		if developers[i].isCurrentUser != developers[j].isCurrentUser {
			return developers[i].isCurrentUser
		}
		if developers[i].points == developers[j].points {
			return developers[i].name < developers[j].name
		}
		return developers[i].points > developers[j].points
	})

	return sprintAssignStats{
		totalTickets: totalTickets,
		totalPoints:  sumStatusPoints(byStatus),
		byStatus:     byStatus,
		byType:       byType,
		teamPoints:   developers,
	}
}

func ensureTeamMembers(developers []sprintDeveloperPoints, team configuredTeam, currentUser *api.User) []sprintDeveloperPoints {
	seen := make(map[string]bool, len(developers))
	for _, developer := range developers {
		seen[strings.ToLower(developer.name)] = true
	}
	for _, member := range team.Members {
		name := strings.TrimSpace(member.DisplayName)
		if name == "" || seen[strings.ToLower(name)] || strings.EqualFold(member.Role, "manager") {
			continue
		}
		developers = append(developers, sprintDeveloperPoints{name: name, isCurrentUser: strings.EqualFold(member.Username, currentUserEmail(currentUser))})
		seen[strings.ToLower(name)] = true
	}
	sort.Slice(developers, func(i, j int) bool {
		if developers[i].points != developers[j].points {
			return developers[i].points > developers[j].points
		}
		if developers[i].isCurrentUser != developers[j].isCurrentUser {
			return developers[i].isCurrentUser
		}
		return developers[i].name < developers[j].name
	})
	return developers
}

func countCompletedWorkloadPoints(issues []api.Issue, team configuredTeam, currentUser *api.User) []sprintDeveloperPoints {
	// The caller's JQL restricts results to terminal issues. Keep this aggregation
	// independent of Jira's status-category field mapping.
	return countWorkloadPoints(issues, team, currentUser)
}

func countWorkloadPoints(issues []api.Issue, team configuredTeam, currentUser *api.User) []sprintDeveloperPoints {
	teamMembers := make(map[string]struct{})
	for _, member := range team.Members {
		for _, identity := range []string{member.Username, member.DisplayName} {
			if identity = strings.ToLower(strings.TrimSpace(identity)); identity != "" {
				teamMembers[identity] = struct{}{}
			}
		}
	}

	byDeveloper := make(map[string]*sprintDeveloperPoints)
	for _, issue := range issues {
		if !issue.IssueType.ShowInIssueTable() || issue.Assignee == nil || !hasUserIdentity(issue.Assignee, teamMembers) {
			continue
		}
		name := strings.TrimSpace(issue.Assignee.DisplayName)
		if name == "" {
			continue
		}
		developer := byDeveloper[name]
		if developer == nil {
			developer = &sprintDeveloperPoints{name: name}
			byDeveloper[name] = developer
		}
		developer.isCurrentUser = developer.isCurrentUser || sameUser(issue.Assignee, currentUser)
		developer.points += issue.EffectiveStoryPoints()
		if strings.EqualFold(issue.IssueType.Name, "Story") {
			developer.stories++
		}
	}
	developers := make([]sprintDeveloperPoints, 0, len(byDeveloper))
	for _, developer := range byDeveloper {
		developers = append(developers, *developer)
	}
	sort.Slice(developers, func(i, j int) bool {
		if developers[i].points != developers[j].points {
			return developers[i].points > developers[j].points
		}
		if developers[i].isCurrentUser != developers[j].isCurrentUser {
			return developers[i].isCurrentUser
		}
		return developers[i].name < developers[j].name
	})
	return developers
}

func userIdentities(user *api.User) []string {
	if user == nil {
		return nil
	}
	identities := make([]string, 0, 4)
	for _, value := range []string{user.Key, user.Name, user.Email, user.DisplayName} {
		if value = strings.ToLower(strings.TrimSpace(value)); value != "" {
			identities = append(identities, value)
		}
	}
	return identities
}

func currentUserEmail(user *api.User) string {
	if user == nil {
		return ""
	}
	return strings.TrimSpace(user.Email)
}

func hasUserIdentity(user *api.User, members map[string]struct{}) bool {
	for _, identity := range userIdentities(user) {
		if _, ok := members[identity]; ok {
			return true
		}
	}
	return false
}

func sameUser(left, right *api.User) bool {
	if left == nil || right == nil {
		return false
	}
	return (left.Name != "" && left.Name == right.Name) ||
		(left.Email != "" && left.Email == right.Email) ||
		(left.Key != "" && left.Key == right.Key) ||
		(left.DisplayName != "" && left.DisplayName == right.DisplayName)
}

func sumStatusPoints(statuses []sprintStatusPoints) int {
	total := 0
	for _, status := range statuses {
		total += status.points
	}
	return total
}
