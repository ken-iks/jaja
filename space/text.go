package space

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

func withHighlight(s string, c color.Color) string {
	style := lipgloss.NewStyle().Background(c)
	return style.Render(s)
}