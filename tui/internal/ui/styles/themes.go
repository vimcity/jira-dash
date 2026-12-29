package styles

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

const DefaultTheme = "catppuccin-frappe"

// Theme identifies a built-in palette independently of its display name.
type Theme struct {
	ID   string
	Name string
}

type palette struct {
	base, mantle, crust, highlight lipgloss.Color
	text, subtext                  lipgloss.Color
	blue, lavender                 lipgloss.Color
	green, greenIcon, yellow, red  lipgloss.Color
	mauve, pink, teal, peach       lipgloss.Color
	maroon, sapphire, overlay0     lipgloss.Color
}

type themeDefinition struct {
	Theme
	colors palette
}

// Every palette maps the same semantic roles, including receding text, elevated
// surfaces, and the darker green used for icons.
var themeCatalog = [...]themeDefinition{
	{
		Theme: Theme{ID: DefaultTheme, Name: "Catppuccin Frappé"},
		colors: palette{
			base: "#303446", mantle: "#292c3c", crust: "#232634", highlight: "#414559",
			text: "#c6d0f5", subtext: "#a5adce", blue: "#8caaee", lavender: "#babbf1",
			green: "#a6d189", greenIcon: "#81b165", yellow: "#e5c890", red: "#e78284",
			mauve: "#ca9ee6", pink: "#f4b8e4", teal: "#81c8be", peach: "#ef9f76",
			maroon: "#ea999c", sapphire: "#85c1dc", overlay0: "#737994",
		},
	},
	{
		Theme: Theme{ID: "catppuccin-mocha", Name: "Catppuccin Mocha"},
		colors: palette{
			base: "#1e1e2e", mantle: "#181825", crust: "#11111b", highlight: "#313244",
			text: "#cdd6f4", subtext: "#a6adc8", blue: "#89b4fa", lavender: "#b4befe",
			green: "#a6e3a1", greenIcon: "#7db575", yellow: "#f9e2af", red: "#f38ba8",
			mauve: "#cba6f7", pink: "#f5c2e7", teal: "#94e2d5", peach: "#fab387",
			maroon: "#eba0ac", sapphire: "#74c7ec", overlay0: "#6c7086",
		},
	},
	{
		Theme: Theme{ID: "catppuccin-latte", Name: "Catppuccin Latte"},
		// Deepen the light palette's bright accents so they remain readable as
		// text on both the base and elevated surfaces, not just as decoration.
		colors: palette{
			base: "#eff1f5", mantle: "#e6e9ef", crust: "#dce0e8", highlight: "#ccd0da",
			text: "#4c4f69", subtext: "#5c5f77", blue: "#1e66f5", lavender: "#5c5fca",
			green: "#357a24", greenIcon: "#306e20", yellow: "#90630d", red: "#b9233e",
			mauve: "#8839ef", pink: "#a33a85", teal: "#137e78", peach: "#b95017",
			maroon: "#b83b47", sapphire: "#176b95", overlay0: "#6c6f85",
		},
	},
	{
		Theme: Theme{ID: "tokyo-night", Name: "Tokyo Night"},
		colors: palette{
			base: "#1a1b26", mantle: "#16161e", crust: "#13141c", highlight: "#292e42",
			text: "#c0caf5", subtext: "#a9b1d6", blue: "#7aa2f7", lavender: "#a9b1ff",
			green: "#9ece6a", greenIcon: "#73aa50", yellow: "#e0af68", red: "#f7768e",
			mauve: "#bb9af7", pink: "#ff9eec", teal: "#73daca", peach: "#ff9e64",
			maroon: "#e06c87", sapphire: "#7dcfff", overlay0: "#737aa2",
		},
	},
	{
		Theme: Theme{ID: "dracula", Name: "Dracula"},
		colors: palette{
			base: "#282a36", mantle: "#21222c", crust: "#191a21", highlight: "#44475a",
			text: "#f8f8f2", subtext: "#bfc1d0", blue: "#8be9fd", lavender: "#c5b4ff",
			green: "#50fa7b", greenIcon: "#39c961", yellow: "#f1fa8c", red: "#ff5555",
			mauve: "#bd93f9", pink: "#ff79c6", teal: "#79e6cb", peach: "#ffb86c",
			maroon: "#ff6e8a", sapphire: "#8be9fd", overlay0: "#7883ad",
		},
	},
	{
		Theme: Theme{ID: "nord", Name: "Nord"},
		colors: palette{
			base: "#2e3440", mantle: "#272c36", crust: "#20252e", highlight: "#3b4252",
			text: "#eceff4", subtext: "#d8dee9", blue: "#81a1c1", lavender: "#b2bdd5",
			green: "#a3be8c", greenIcon: "#88a873", yellow: "#ebcb8b", red: "#bf616a",
			mauve: "#b48ead", pink: "#ce9fc5", teal: "#8fbcbb", peach: "#d08770",
			maroon: "#c97d87", sapphire: "#88c0d0", overlay0: "#818b9f",
		},
	},
	{
		Theme: Theme{ID: "gruvbox-dark", Name: "Gruvbox Dark"},
		colors: palette{
			base: "#282828", mantle: "#1d2021", crust: "#181a1b", highlight: "#3c3836",
			text: "#ebdbb2", subtext: "#bdae93", blue: "#83a598", lavender: "#b4b7a3",
			green: "#b8bb26", greenIcon: "#98971a", yellow: "#fabd2f", red: "#fb4934",
			mauve: "#d3869b", pink: "#e5a6b5", teal: "#8ec07c", peach: "#fe8019",
			maroon: "#cc7065", sapphire: "#83a598", overlay0: "#928374",
		},
	},
}

var (
	currentTheme  = DefaultTheme
	themeRevision uint64
)

func init() {
	applyPalette(themeCatalog[0].colors)
}

// Themes returns the fixed catalog in display order, without exposing its storage.
func Themes() []Theme {
	themes := make([]Theme, len(themeCatalog))
	for i, definition := range themeCatalog {
		themes[i] = definition.Theme
	}
	return themes
}

func CurrentTheme() string { return currentTheme }

// ThemeRevision changes only when a different valid theme is applied.
func ThemeRevision() uint64 { return themeRevision }

// ApplyTheme synchronously replaces all shared colors and styles. Call it only
// on the UI update goroutine, never in a background command or concurrently
// with rendering: the exported style globals are deliberately not synchronized.
// Invalid IDs leave the current theme, styles, and revision unchanged.
func ApplyTheme(id string) error {
	for _, definition := range themeCatalog {
		if definition.ID != id {
			continue
		}
		if id != currentTheme {
			applyPalette(definition.colors)
			currentTheme = id
			themeRevision++
		}
		return nil
	}
	return fmt.Errorf("unknown theme %q", id)
}

func applyPalette(p palette) {
	ColorBase, ColorMantle, ColorCrust, ColorHighlight = p.base, p.mantle, p.crust, p.highlight
	ColorText, ColorSubtext = p.text, p.subtext
	ColorBlue, ColorLavender = p.blue, p.lavender
	ColorGreen, ColorGreenIcon, ColorYellow, ColorRed = p.green, p.greenIcon, p.yellow, p.red
	ColorMauve, ColorPink, ColorTeal, ColorPeach = p.mauve, p.pink, p.teal, p.peach
	ColorMaroon, ColorSapphire, ColorOverlay0 = p.maroon, p.sapphire, p.overlay0
	rebuildSharedStyles()
}
