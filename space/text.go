package space

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func withHighlight(s string, c color.Color) string {
	style := lipgloss.NewStyle().Background(c)
	return style.Render(s)
}

func withColor(s string, c color.Color) string {
	style := lipgloss.NewStyle().Foreground(c)
	return style.Render(s)
}

func withRightPad(s string, width int) string {
	style := lipgloss.NewStyle().Width(width)
	return style.Render(s)
}

func withHighlightAndColor(s string, hc, tc color.Color) string {
	style := lipgloss.NewStyle().Background(hc).Foreground(tc)
	return style.Render(s)
}

// returns the number of terminal cells an unstyled grapheme takes up once
// rendered. tabs are special cased since lipgloss expands them to tabWidth
// spaces, but ansi treats them as zero width control chars
func cellWidth(grapheme string) int {
	if grapheme == "\t" {
		return tabWidth
	}
	return ansi.StringWidth(grapheme)
}