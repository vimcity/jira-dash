package styles

import (
	"math"
	"reflect"
	"regexp"
	"strconv"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func restoreDefaultTheme(t *testing.T) {
	t.Helper()
	if err := ApplyTheme(DefaultTheme); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := ApplyTheme(DefaultTheme); err != nil {
			t.Error(err)
		}
	})
}

func currentPalette() palette {
	return palette{
		base: ColorBase, mantle: ColorMantle, crust: ColorCrust, highlight: ColorHighlight,
		text: ColorText, subtext: ColorSubtext, blue: ColorBlue, lavender: ColorLavender,
		green: ColorGreen, greenIcon: ColorGreenIcon, yellow: ColorYellow, red: ColorRed,
		mauve: ColorMauve, pink: ColorPink, teal: ColorTeal, peach: ColorPeach,
		maroon: ColorMaroon, sapphire: ColorSapphire, overlay0: ColorOverlay0,
	}
}

func sharedStyles() []lipgloss.Style {
	return []lipgloss.Style{
		Title, ActiveTab, InactiveTab, AdhocTab, Footer, ScreenContainer, Panel, PanelTitle,
		ListItem, SelectedListItem, StatusTodo, StatusInProgress, StatusInReview, StatusDone,
		PriorityHigh, PriorityMedium, PriorityLow, Success, Error, Warning, Info, Subtle, KeyHint,
	}
}

func TestThemesCatalog(t *testing.T) {
	want := []Theme{
		{ID: "catppuccin-frappe", Name: "Catppuccin Frappé"},
		{ID: "catppuccin-mocha", Name: "Catppuccin Mocha"},
		{ID: "catppuccin-latte", Name: "Catppuccin Latte"},
		{ID: "tokyo-night", Name: "Tokyo Night"},
		{ID: "dracula", Name: "Dracula"},
		{ID: "nord", Name: "Nord"},
		{ID: "gruvbox-dark", Name: "Gruvbox Dark"},
	}
	if got := Themes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Themes() = %#v, want %#v", got, want)
	}
	copy := Themes()
	copy[0] = Theme{ID: "modified", Name: "Modified"}
	if !reflect.DeepEqual(Themes(), want) {
		t.Fatal("Themes exposes mutable catalog storage")
	}
	seen := map[string]bool{}
	hex := regexp.MustCompile(`^#[0-9a-f]{6}$`)
	for _, definition := range themeCatalog {
		if seen[definition.ID] {
			t.Fatalf("duplicate theme ID %q", definition.ID)
		}
		seen[definition.ID] = true
		colors := reflect.ValueOf(definition.colors)
		for i := 0; i < colors.NumField(); i++ {
			if !hex.MatchString(colors.Field(i).String()) {
				t.Errorf("%s.%s is missing or invalid: %s", definition.ID, colors.Type().Field(i).Name, colors.Field(i).String())
			}
		}
	}
}

func TestApplyThemeRebuildsEverySharedStyle(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	rebuildSharedStyles()
	t.Cleanup(func() {
		lipgloss.SetColorProfile(profile)
		rebuildSharedStyles()
	})
	restoreDefaultTheme(t)
	for _, definition := range themeCatalog {
		if err := ApplyTheme(definition.ID); err != nil {
			t.Fatal(err)
		}
		if CurrentTheme() != definition.ID || currentPalette() != definition.colors {
			t.Errorf("%s did not apply complete palette", definition.ID)
		}
		checks := []struct {
			name  string
			style lipgloss.Style
			color lipgloss.Color
		}{
			{"Title", Title, ColorMauve},
			{"ActiveTab", ActiveTab, ColorBase},
			{"InactiveTab", InactiveTab, ColorLavender},
			{"AdhocTab", AdhocTab, ColorBase},
			{"Footer", Footer, ColorSubtext},
			{"PanelTitle", PanelTitle, ColorBlue},
			{"ListItem", ListItem, ColorText},
			{"SelectedListItem", SelectedListItem, ColorBase},
			{"StatusTodo", StatusTodo, ColorSubtext},
			{"StatusInProgress", StatusInProgress, ColorYellow},
			{"StatusInReview", StatusInReview, ColorBlue},
			{"StatusDone", StatusDone, ColorGreen},
			{"PriorityHigh", PriorityHigh, ColorRed},
			{"PriorityMedium", PriorityMedium, ColorYellow},
			{"PriorityLow", PriorityLow, ColorSubtext},
			{"Success", Success, ColorGreen},
			{"Error", Error, ColorRed},
			{"Warning", Warning, ColorYellow},
			{"Info", Info, ColorBlue},
			{"Subtle", Subtle, ColorSubtext},
			{"KeyHint", KeyHint, ColorMauve},
		}
		for _, check := range checks {
			if check.style.GetForeground() != check.color {
				t.Errorf("%s: %s foreground = %v, want %v", definition.ID, check.name, check.style.GetForeground(), check.color)
			}
		}
		for _, check := range []struct {
			style lipgloss.Style
			color lipgloss.Color
		}{
			{ActiveTab, ColorBlue}, {InactiveTab, ColorHighlight}, {AdhocTab, ColorYellow},
			{Footer, ColorMantle}, {SelectedListItem, ColorBlue},
		} {
			if check.style.GetBackground() != check.color {
				t.Errorf("%s: stale shared background", definition.ID)
			}
		}
		if Panel.GetBorderTopForeground() != ColorBlue {
			t.Errorf("%s: stale panel border", definition.ID)
		}
		if Divider != lipgloss.NewStyle().Foreground(ColorSubtext).Render("─") {
			t.Errorf("%s: stale divider", definition.ID)
		}
		if !reflect.DeepEqual(ScreenContainer, lipgloss.NewStyle().Padding(1, 2)) {
			t.Errorf("%s: changed screen container", definition.ID)
		}
	}
}

func TestApplyThemeRevisionAndInvalidIDs(t *testing.T) {
	restoreDefaultTheme(t)
	start := ThemeRevision()
	if err := ApplyTheme(DefaultTheme); err != nil || ThemeRevision() != start {
		t.Fatal("reapplying current theme must not change revision")
	}
	if err := ApplyTheme("catppuccin-mocha"); err != nil {
		t.Fatal(err)
	}
	if CurrentTheme() != "catppuccin-mocha" || ThemeRevision() != start+1 {
		t.Fatal("changed theme must update current ID and increment revision once")
	}
	beforePalette, beforeStyles, beforeDivider := currentPalette(), sharedStyles(), Divider
	for _, id := range []string{"", "unknown", "Catppuccin Mocha", "CATPPUCCIN-MOCHA", " catppuccin-mocha "} {
		if err := ApplyTheme(id); err == nil {
			t.Errorf("ApplyTheme(%q) unexpectedly succeeded", id)
		}
		if CurrentTheme() != "catppuccin-mocha" || ThemeRevision() != start+1 || currentPalette() != beforePalette || !reflect.DeepEqual(sharedStyles(), beforeStyles) || Divider != beforeDivider {
			t.Errorf("ApplyTheme(%q) mutated state", id)
		}
	}
	if err := ApplyTheme(DefaultTheme); err != nil || ThemeRevision() != start+2 {
		t.Fatal("restoring previous theme must monotonically increment revision")
	}
}

func TestDefaultThemePreservesFrappe(t *testing.T) {
	restoreDefaultTheme(t)
	if DefaultTheme != "catppuccin-frappe" || CurrentTheme() != DefaultTheme {
		t.Fatal("incorrect default theme")
	}
	want := palette{
		base: "#303446", mantle: "#292c3c", crust: "#232634", highlight: "#414559",
		text: "#c6d0f5", subtext: "#a5adce", blue: "#8caaee", lavender: "#babbf1",
		green: "#a6d189", greenIcon: "#81b165", yellow: "#e5c890", red: "#e78284",
		mauve: "#ca9ee6", pink: "#f4b8e4", teal: "#81c8be", peach: "#ef9f76",
		maroon: "#ea999c", sapphire: "#85c1dc", overlay0: "#737994",
	}
	if currentPalette() != want {
		t.Fatal("original Frappé colors changed")
	}
	// Compare complete styles, including all original spacing and borders.
	expected := []lipgloss.Style{
		lipgloss.NewStyle().Bold(true).Foreground(ColorMauve).Padding(0, 1).MarginBottom(1),
		lipgloss.NewStyle().Bold(true).Foreground(ColorBase).Background(ColorBlue).Padding(0, 1).MarginRight(1),
		lipgloss.NewStyle().Foreground(ColorLavender).Background(ColorHighlight).Padding(0, 1).MarginRight(1),
		lipgloss.NewStyle().Bold(true).Foreground(ColorBase).Background(ColorYellow).Padding(0, 1).MarginRight(1),
		lipgloss.NewStyle().Foreground(ColorSubtext).Background(ColorMantle).Padding(0, 1).MarginTop(1),
		lipgloss.NewStyle().Padding(1, 2),
		lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ColorBlue).Padding(1, 2),
		lipgloss.NewStyle().Bold(true).Foreground(ColorBlue).MarginBottom(1),
		lipgloss.NewStyle().Foreground(ColorText).PaddingLeft(2),
		lipgloss.NewStyle().Foreground(ColorBase).Background(ColorBlue).Bold(true).PaddingLeft(2),
		lipgloss.NewStyle().Foreground(ColorSubtext).Bold(true),
		lipgloss.NewStyle().Foreground(ColorYellow).Bold(true),
		lipgloss.NewStyle().Foreground(ColorBlue).Bold(true),
		lipgloss.NewStyle().Foreground(ColorGreen).Bold(true),
		lipgloss.NewStyle().Foreground(ColorRed).Bold(true),
		lipgloss.NewStyle().Foreground(ColorYellow).Bold(true),
		lipgloss.NewStyle().Foreground(ColorSubtext),
		lipgloss.NewStyle().Foreground(ColorGreen).Bold(true),
		lipgloss.NewStyle().Foreground(ColorRed).Bold(true),
		lipgloss.NewStyle().Foreground(ColorYellow).Bold(true),
		lipgloss.NewStyle().Foreground(ColorBlue),
		lipgloss.NewStyle().Foreground(ColorSubtext),
		lipgloss.NewStyle().Foreground(ColorMauve).Bold(true),
	}
	if !reflect.DeepEqual(sharedStyles(), expected) {
		t.Fatal("original Frappé shared styles changed")
	}
}

func TestLatteTextContrast(t *testing.T) {
	restoreDefaultTheme(t)
	if err := ApplyTheme("catppuccin-latte"); err != nil {
		t.Fatal(err)
	}
	for _, background := range []lipgloss.Color{ColorBase, ColorHighlight} {
		for _, foreground := range []lipgloss.Color{
			ColorText, ColorSubtext, ColorBlue, ColorLavender, ColorGreen, ColorGreenIcon,
			ColorYellow, ColorRed, ColorMauve, ColorPink, ColorTeal, ColorPeach,
			ColorMaroon, ColorSapphire, ColorOverlay0,
		} {
			if contrast := contrastRatio(foreground, background); contrast < 3 {
				t.Errorf("Latte %s on %s has low contrast %.2f", foreground, background, contrast)
			}
		}
	}
}

func contrastRatio(a, b lipgloss.Color) float64 {
	luminance := func(color lipgloss.Color) float64 {
		value, _ := strconv.ParseUint(string(color)[1:], 16, 32)
		var sum float64
		for i, weight := range []float64{0.2126, 0.7152, 0.0722} {
			channel := float64((value>>uint(16-8*i))&255) / 255
			if channel <= 0.04045 {
				channel /= 12.92
			} else {
				channel = math.Pow((channel+0.055)/1.055, 2.4)
			}
			sum += channel * weight
		}
		return sum
	}
	first, second := luminance(a), luminance(b)
	return (math.Max(first, second) + 0.05) / (math.Min(first, second) + 0.05)
}
