package space

import (
	"github.com/ken-iks/jaja/utils"
)

// resizes the bounds available for us to write in
func (t *TextSpace) resizeBounds(bounds utils.TerminalCellArea) {
	style, bounds := utils.GetBaseStyle(bounds, 0.125, t.showOutline)
	t.baseStyle = style
	t.bounds = bounds
}
