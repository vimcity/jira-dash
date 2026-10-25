package widgets

import "testing"

func TestFormatTableDisplayNameStripsOrgSuffix(t *testing.T) {
	got := FormatTableDisplayName("Example User (Example Org)")
	want := "Example User"
	if got != want {
		t.Fatalf("FormatTableDisplayName() = %q, want %q", got, want)
	}
}

func TestFormatTableDisplayNameLeavesPlainNames(t *testing.T) {
	got := FormatTableDisplayName("Jane Doe")
	if got != "Jane Doe" {
		t.Fatalf("FormatTableDisplayName() = %q, want %q", got, "Jane Doe")
	}
}
