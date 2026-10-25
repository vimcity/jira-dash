package issues

import "testing"

func TestGetJQLContext(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty expects field", input: "", want: "field"},
		{name: "after field expects operator", input: "description ", want: "operator"},
		{name: "after operator expects value", input: "description = ", want: "value"},
		{name: "partial value stays value", input: "assignee = cur", want: "value"},
		{name: "after condition expects keyword", input: "status = Done ", want: "keyword"},
		{name: "after and expects field", input: "status = Done AND ", want: "field"},
		{name: "inside quote expects value", input: "description ~ \"auth", want: "value"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := &Issues{jqlInputValue: tt.input, jqlCursorPos: len([]rune(tt.input))}
			if got := i.getJQLContext(); got != tt.want {
				t.Fatalf("getJQLContext() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUpdateJQLSuggestionsMatchesCurrentUser(t *testing.T) {
	i := &Issues{jqlInputValue: "assignee = cur", jqlCursorPos: len("assignee = cur")}
	i.updateJQLSuggestions()
	if len(i.jqlSuggestions) == 0 {
		t.Fatal("expected suggestions, got none")
	}
	found := false
	for _, suggestion := range i.jqlSuggestions {
		if suggestion == "currentUser()" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected currentUser() in suggestions, got %v", i.jqlSuggestions)
	}
}
