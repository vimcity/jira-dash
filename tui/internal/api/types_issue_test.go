package api

import "testing"

func TestIssueTypeIsSubtask(t *testing.T) {
	tests := []struct {
		name string
		it   IssueType
		want bool
	}{
		{name: "subtask flag", it: IssueType{Name: "Story", Subtask: true}, want: true},
		{name: "sub-task name", it: IssueType{Name: "Sub-task"}, want: true},
		{name: "subtask name", it: IssueType{Name: "Development Subtask"}, want: true},
		{name: "story", it: IssueType{Name: "Story"}, want: false},
		{name: "bug", it: IssueType{Name: "Bug"}, want: false},
		{name: "task", it: IssueType{Name: "Task"}, want: false},
		{name: "epic", it: IssueType{Name: "Epic"}, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.it.IsSubtask(); got != tc.want {
				t.Fatalf("IsSubtask() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestIssueEffectiveStoryPoints(t *testing.T) {
	points := 3
	tests := []struct {
		name  string
		issue Issue
		want  int
	}{
		{name: "explicit points", issue: Issue{StoryPoints: &points}, want: 3},
		{name: "unestimated bug", issue: Issue{IssueType: IssueType{Name: "Bug"}}, want: 1},
		{name: "unestimated defect", issue: Issue{IssueType: IssueType{Name: "Defect"}}, want: 1},
		{name: "unestimated story", issue: Issue{IssueType: IssueType{Name: "Story"}}, want: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.issue.EffectiveStoryPoints(); got != test.want {
				t.Fatalf("EffectiveStoryPoints() = %d, want %d", got, test.want)
			}
		})
	}
}

func TestIssueTypeShowInIssueTable(t *testing.T) {
	story := IssueType{Name: "Story"}
	if !story.ShowInIssueTable() {
		t.Fatal("Story should appear in issue tables")
	}
	subtask := IssueType{Name: "Sub-task", Subtask: true}
	if subtask.ShowInIssueTable() {
		t.Fatal("Sub-task should not appear in issue tables")
	}
}

func TestStatusIsDoneLike(t *testing.T) {
	tests := []struct {
		name   string
		status Status
		want   bool
	}{
		{name: "done category", status: Status{Name: "Shipped", Category: "Done"}, want: true},
		{name: "lowercase done category", status: Status{Name: "Shipped", Category: "done"}, want: true},
		{name: "verified name", status: Status{Name: "Verified"}, want: true},
		{name: "closed name", status: Status{Name: "Closed"}, want: true},
		{name: "resolved name", status: Status{Name: "Resolved"}, want: true},
		{name: "closed lowercase", status: Status{Name: " closed "}, want: true},
		{name: "todo", status: Status{Name: "To Do", Category: "To Do"}, want: false},
		{name: "in progress", status: Status{Name: "In Progress", Category: "In Progress"}, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.status.IsDoneLike(); got != tc.want {
				t.Fatalf("IsDoneLike() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestStatusIsInReviewLike(t *testing.T) {
	inQA := Status{Name: "In QA", Category: "In Progress"}
	if !inQA.IsInReviewLike() {
		t.Fatal("In QA should be in-review styled")
	}
	if inQA.IsInProgressLike() {
		t.Fatal("In QA should not be in-progress styled when review-like")
	}
}

func TestStatusStyleOrder(t *testing.T) {
	inReview := Status{Name: "In Review", Category: "In Progress"}
	if !inReview.IsInReviewLike() {
		t.Fatal("In Review should be review-like")
	}
	if inReview.IsInProgressLike() {
		t.Fatal("In Review should not also match in-progress")
	}
}
