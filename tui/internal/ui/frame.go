package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/cellbuf"
	"github.com/muesli/termenv"
	"github.com/vimcity/jira-dash/internal/ui/styles"
)

// paintThemeDefaults resolves terminal-default colors inside the final frame,
// including defaults restored by nested SGR resets. Explicit colors, highlights,
// and non-SGR escape sequences remain intact; no terminal OSC defaults change.
func paintThemeDefaults(frame string) string {
	profile := lipgloss.ColorProfile() // Includes the renderer's NO_COLOR policy.
	if frame == "" || profile == termenv.Ascii {
		return frame
	}
	foreground := "\x1b[" + profile.Color(string(styles.ColorText)).Sequence(false) + "m"
	background := "\x1b[" + profile.Color(string(styles.ColorBase)).Sequence(true) + "m"
	var output strings.Builder
	output.Grow(len(frame) + len(foreground) + len(background))
	var pen cellbuf.Style
	writeDefaults := func() {
		if pen.Fg == nil {
			output.WriteString(foreground)
		}
		if pen.Bg == nil {
			output.WriteString(background)
		}
	}
	writeDefaults()
	parser := ansi.GetParser()
	defer ansi.PutParser(parser)
	var state byte
	for len(frame) > 0 {
		sequence, _, consumed, nextState := ansi.DecodeSequence(frame, state, parser)
		output.WriteString(sequence)
		if ansi.HasCsiPrefix(sequence) && parser.Command() == 'm' {
			// The style reader understands extended/colon color parameters: RGB
			// components equal to 0, 39 or 49 are not mistaken for resets.
			cellbuf.ReadStyle(parser.Params(), &pen)
			writeDefaults()
		} else if sequence == "\n" {
			// Bubble Tea may redraw individual lines. Re-establish each line's
			// effective style instead of depending on the preceding terminal row.
			output.WriteString(pen.Sequence())
			writeDefaults()
		}
		frame = frame[consumed:]
		state = nextState
	}
	output.WriteString(ansi.ResetStyle)
	return output.String()
}
