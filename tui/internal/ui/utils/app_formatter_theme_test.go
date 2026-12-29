package utils

import (
	"github.com/vimcity/jira-dash/internal/ui/styles"
	"testing"
)

func TestAppColorMapRetainsRolesAndUsesCurrentPalette(t *testing.T) {
	old := styles.CurrentTheme()
	t.Cleanup(func() { _ = styles.ApplyTheme("catppuccin-latte"); _ = styles.ApplyTheme(old) })
	_ = styles.ApplyTheme(styles.DefaultTheme)
	// Simulate aliased slots: assigning by old-color equality would collapse the
	// two app roles. The role index must survive even when their colors coincide.
	styles.ColorTeal = styles.ColorPeach
	mapper := NewAppColorMap()
	first, second := mapper.GetColorForApp("first"), mapper.GetColorForApp("second")
	if first != second {
		t.Fatal("test requires aliased initial colors")
	}
	if err := styles.ApplyTheme("catppuccin-latte"); err != nil {
		t.Fatal(err)
	}
	if mapper.GetColorForApp("FIRST") != styles.ColorPeach || mapper.GetColorForApp("second") != styles.ColorTeal || mapper.GetColorForApp("first") == mapper.GetColorForApp("second") {
		t.Fatal("cached app-name roles did not resolve current distinct palette slots")
	}
	global := GetGlobalAppColorMap()
	before := global.GetColorForApp("theme-regression-label")
	if err := styles.ApplyTheme("dracula"); err != nil {
		t.Fatal(err)
	}
	after := global.GetColorForApp("theme-regression-label")
	if before == after {
		t.Fatal("singleton retained old app label color")
	}
	if global != GetGlobalAppColorMap() {
		t.Fatal("theme switch reset singleton")
	}
}
