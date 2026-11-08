package utils

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// the width of a tab as we chose to render
const TAB_WIDTH = 4

func WithHighlight(s string, c color.Color) string {
	style := lipgloss.NewStyle().Background(c)
	return style.Render(s)
}

func WithColor(s string, c color.Color) string {
	style := lipgloss.NewStyle().Foreground(c)
	return style.Render(s)
}

func WithRightPad(s string, width int) string {
	style := lipgloss.NewStyle().Width(width)
	return style.Render(s)
}

func WithHighlightAndColor(s string, hc, tc color.Color) string {
	style := lipgloss.NewStyle().Background(hc).Foreground(tc)
	return style.Render(s)
}

func WithCentralPlacing(s string, sizeX, sizeY int) string {
	style := lipgloss.NewStyle().Width(sizeX).Height(sizeY).Align(lipgloss.Center, lipgloss.Center)
	return style.Render(s)
}

func WithBorder(s string) string {
	style := lipgloss.NewStyle().BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.White)
	return style.Render(s)
}

// asHeaderText  will render a line with the provided string in the middle of it
func AsHeaderText(s string, sizeX int) string {
	titleStyle := lipgloss.NewStyle().Background(lipgloss.White).Foreground(lipgloss.Black)
	title := WithCentralPlacing(s, sizeX, 1)
	return titleStyle.Render(title)
}

// returns the number of terminal cells an unstyled grapheme takes up once
// rendered. tabs are special cased since lipgloss expands them to tabWidth
// spaces, but ansi treats them as zero width control chars
func CellWidth(grapheme string) int {
	if grapheme == "\t" {
		return TAB_WIDTH
	}
	return ansi.StringWidth(grapheme)
}