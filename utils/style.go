package utils

import "charm.land/lipgloss/v2"

// GetBaseStyle returns the base style for a TerminalCellArea that fills up a given
// percentage of the provided area, optionally including a border around. It also
// returns the inner area that content is able to be rendered in - so you know the position of any text
// that would render inside of the base
func GetBaseStyle(outer TerminalCellArea, pctgFill float64, includeBorder bool) (lipgloss.Style, TerminalCellArea) {
	paddingH := int(float64(outer.SizeY) * pctgFill)
	paddingW := int(float64(outer.SizeY) * pctgFill)
	withPadding := lipgloss.NewStyle().MarginTop(paddingH).
		MarginBottom(paddingH).
		MarginLeft(paddingW).
		MarginRight(paddingW)
	withBorder := withPadding.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.White).
		BorderTopBackground(lipgloss.White).
		PaddingTop(2).
		PaddingRight(2)
	var baseStyle lipgloss.Style
	if includeBorder {
		baseStyle = withBorder
	} else {
		baseStyle = withPadding
	}
	baseStyle = baseStyle.
		Width(outer.SizeX - (2 * paddingW)).
		Height(outer.SizeY - (2 * paddingH)).
		TabWidth(TAB_WIDTH)

	leftBoundX := baseStyle.GetBorderLeftSize() + 
					baseStyle.GetPaddingLeft() + 
					baseStyle.GetMarginLeft() +
					outer.TopLeft.X
	topBoundY := baseStyle.GetBorderTopSize() + 
					baseStyle.GetPaddingTop() + 
					baseStyle.GetMarginTop() +
					outer.TopLeft.Y
	
	rightBoundX := (outer.TopLeft.X + outer.SizeX) - 
		(baseStyle.GetBorderRightSize() + baseStyle.GetPaddingRight() + baseStyle.GetMarginRight())
	bottomBoundY := (outer.TopLeft.Y + outer.SizeY) - 
		(baseStyle.GetBorderBottomSize() + baseStyle.GetPaddingBottom() + baseStyle.GetMarginBottom())

	bounds := TerminalCellArea{
		TopLeft: TerminalCell{ leftBoundX, topBoundY },
		SizeX: rightBoundX - leftBoundX,
		SizeY: bottomBoundY - topBoundY,
	}
	return baseStyle, bounds
}