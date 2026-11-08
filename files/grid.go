package files

import (
	"github.com/ken-iks/jaja/utils"
)

/**
 * GetGridPositions computes the bounds for optionCount number of square grids that need
 * to fit in the bounds.
 *
 * Each bound will be equally sized, square (b.SizeX == b.SizeY), and will have no overlaps,
 * ensuring to be padded by optionPadding cells in all directions (from eachother, not from the
 * bounds themselves)
 */
func GetGridPositions(bounds utils.TerminalCellArea, optionCount, optionPadding int) []utils.TerminalCellArea {
	grids := []utils.TerminalCellArea{}
	// the size of a given square grid is bounded by the shorter side of the bounds
	gridSize := min(bounds.SizeX, bounds.SizeY) / optionCount
	// if gridSize < optionPadding { // TODO: this should throw or something }
	currPos := bounds.TopLeft
	for _ = range optionCount {
		grids = append(grids, utils.TerminalCellArea{ TopLeft: currPos, SizeX: gridSize - optionPadding, SizeY: gridSize - optionPadding })
		potentialNextX := currPos.X + gridSize
		if potentialNextX + gridSize > bounds.TopLeft.X + bounds.SizeX {
			// this means that this grid would take us over our limit, so start
			// a newline
			currPos.X = bounds.TopLeft.X
			currPos.Y += gridSize
		} else { currPos.X = potentialNextX }
	}
	return grids
}

func MakeGridClickable(bounds utils.TerminalCellArea, button Button) map[string]Button {
	clicks := map[string]Button{}
	for i := bounds.TopLeft.X; i < bounds.TopLeft.X + bounds.SizeX; i ++ {
		for j := bounds.TopLeft.Y; j < bounds.TopLeft.Y + bounds.SizeY; j++ {
			clicks[getSerialized(i, j)] = button
		}
	}
	return clicks
}
