package space

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

type StyledString = string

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