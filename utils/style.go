package utils

import "charm.land/lipgloss/v2"

// GetBaseStyle returns the base style for a TerminalCellArea that fills up a given
// percentage of the provided area, optionally including a border around. It also
// returns the inner area that content is able to be rendered in - so you know the position of any text
// that would render inside of the base
func GetBaseStyle(outer TerminalCellArea, pctgFill float64, includeBorder bool) (lipgloss.Style, TerminalCellArea) {
	marginH := int(float64(outer.SizeY) * pctgFill)
	marginW := int(float64(outer.SizeY) * pctgFill)
	base := lipgloss.NewStyle()
	withBorder := base.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.White).
		BorderTopBackground(lipgloss.White).
		PaddingTop(2).
		PaddingRight(2)
	var baseStyle lipgloss.Style
	if includeBorder {
		baseStyle = withBorder
	} else {
		baseStyle = base
	}
	baseStyle = baseStyle.
		Width(outer.SizeX - (2 * marginW)).
		Height(outer.SizeY - (2 * marginH)).
		TabWidth(TAB_WIDTH)

	leftBoundX := baseStyle.GetBorderLeftSize() + 
					baseStyle.GetPaddingLeft() + 
					marginW +
					outer.TopLeft.X
	topBoundY := baseStyle.GetBorderTopSize() + 
					baseStyle.GetPaddingTop() + 
					marginH +
					outer.TopLeft.Y
	
	rightBoundX := (outer.TopLeft.X + outer.SizeX) - 
		(baseStyle.GetBorderRightSize() + baseStyle.GetPaddingRight() + marginW)
	bottomBoundY := (outer.TopLeft.Y + outer.SizeY) - 
		(baseStyle.GetBorderBottomSize() + baseStyle.GetPaddingBottom() + marginH)

	bounds := TerminalCellArea{
		TopLeft: TerminalCell{ leftBoundX, topBoundY },
		SizeX: rightBoundX - leftBoundX,
		SizeY: bottomBoundY - topBoundY,
	}
	return baseStyle, bounds
}