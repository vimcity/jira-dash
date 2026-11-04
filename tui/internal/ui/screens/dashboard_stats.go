package screens

import (
	"sort"

	"github.com/vimcity/jira-dash/internal/api"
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

type sprintAssignStats struct {
	totalTickets int
	totalPoints  int
	byStatus     []sprintStatusPoints
	byType       []sprintIssueTypeCount
}

func countSprintAssignStats(issues []api.Issue, currentUser *api.User) sprintAssignStats {
	pointsByStatus := make(map[string]int)
	ticketsByStatus := make(map[string]int)
	ticketsByType := make(map[string]int)
	totalTickets := 0

	for _, issue := range issues {
		if !issue.IssueType.ShowInIssueTable() {
			continue
		}
		if !sameUser(issue.Assignee, currentUser) {
			continue
		}
		totalTickets++
		points := issue.EffectiveStoryPoints()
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

	return sprintAssignStats{
		totalTickets: totalTickets,
		totalPoints:  sumStatusPoints(byStatus),
		byStatus:     byStatus,
		byType:       byType,
	}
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
