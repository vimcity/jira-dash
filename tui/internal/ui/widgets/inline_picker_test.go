package widgets

import "testing"

func TestInlinePickerResolvedChoice(t *testing.T) {
	p := NewInlinePicker("search")
	p.SetChoices([]string{"relates to", "blocks", "is blocked by"})

	p.textInput.SetValue("block")
	p.filter()
	if choice, ok := p.ResolvedChoice(); !ok || choice != "blocks" {
		t.Fatalf("ResolvedChoice() = %q, %v; want blocks, true", choice, ok)
	}

	p.textInput.SetValue("is blocked by")
	p.filter()
	if choice, ok := p.ResolvedChoice(); !ok || choice != "is blocked by" {
		t.Fatalf("exact match = %q, %v", choice, ok)
	}
}
