package jira

import "testing"

func TestLinkTypeChoiceLabels(t *testing.T) {
	choices := linkTypeChoiceLabels([]issueLinkType{
		{Name: "Relates", Outward: "relates to", Inward: "is related to"},
		{Name: "Blocks", Outward: "blocks", Inward: "is blocked by"},
	})
	if len(choices) != 5 {
		t.Fatalf("got %d choices, want 5: %v", len(choices), choices)
	}
	if choices[0] != "relates to" || choices[1] != "is related to" {
		t.Fatalf("unexpected order: %v", choices)
	}
}

func TestMatchIssueLinkType(t *testing.T) {
	types := []issueLinkType{
		{Name: "Relates", Outward: "relates to", Inward: "is related to"},
		{Name: "Blocks", Outward: "blocks", Inward: "is blocked by"},
	}

	name, rev, ok := matchIssueLinkType(types, "relates to")
	if !ok || name != "Relates" || rev {
		t.Fatalf("relates to: got name=%q rev=%v ok=%v", name, rev, ok)
	}

	name, rev, ok = matchIssueLinkType(types, "is blocked by")
	if !ok || name != "Blocks" || !rev {
		t.Fatalf("is blocked by: got name=%q rev=%v ok=%v", name, rev, ok)
	}

	_, _, ok = matchIssueLinkType(types, "not a real link")
	if ok {
		t.Fatal("expected no match")
	}
}
