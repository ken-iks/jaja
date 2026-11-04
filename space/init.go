package space

import (
	"charm.land/lipgloss/v2"
)

func (t *TextSpace) getIsSessionReady() bool {
	return t.bounds != nil && t.cursorColor != nil
}

// setSpaceBounds is the core function that intializes our space for writing
func (t *TextSpace) setSpaceBounds(terminalWidth, terminalHeight int) {
	paddingH := terminalHeight * 1 / 8
	paddingW := terminalWidth * 1 / 8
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
	if t.showOutline {
		t.baseStyle = withBorder
	} else {
		t.baseStyle = withPadding
	}
	t.baseStyle = t.baseStyle.
		Width(terminalWidth - (2 * paddingW)).
		Height(terminalHeight - (2 * paddingH)).
		TabWidth(tabWidth)
	leftBoundX := t.baseStyle.GetBorderLeftSize() + 
					t.baseStyle.GetPaddingLeft() + 
					t.baseStyle.GetMarginLeft()
	topBoundY := t.baseStyle.GetBorderTopSize() + 
					t.baseStyle.GetPaddingTop() + 
					t.baseStyle.GetMarginTop()
	
	rightBoundX := terminalWidth - 
		(t.baseStyle.GetBorderRightSize() + t.baseStyle.GetPaddingRight() + t.baseStyle.GetMarginRight())
	bottomBoundY := terminalHeight - 
		(t.baseStyle.GetBorderBottomSize() + t.baseStyle.GetPaddingBottom() + t.baseStyle.GetMarginBottom())

	t.bounds = &SpaceBounds{
		TopLeft: TerminalCell{ leftBoundX, topBoundY },
		SizeX: rightBoundX - leftBoundX,
		SizeY: bottomBoundY - topBoundY,
	}
	t.cursorPos = DocumentCoordinate{ 0, 0 }
}
