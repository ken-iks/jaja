package files

import (
	"fmt"
	"os"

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
func getGridPositions(bounds utils.TerminalCellArea, optionCount, optionPadding int) []utils.TerminalCellArea {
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

func makeGridClickable(bounds utils.TerminalCellArea, button Button) map[string]Button {
	clicks := map[string]Button{}
	for i := bounds.TopLeft.X; i < bounds.TopLeft.X + bounds.SizeX; i ++ {
		for j := bounds.TopLeft.Y; j < bounds.TopLeft.Y + bounds.SizeY; j++ {
			clicks[getSerialized(i, j)] = button
		}
	}
	return clicks
}

type FileOrDirectory int
const (
	File FileOrDirectory = iota
	Directory
)

type PickerEntry struct {
	// name is not the full path but the relative path
	// to its parent
	name string
	fileType FileOrDirectory
}


func listDirectoryFiles(absolutePath string) ([]PickerEntry, error) {
	dir, err := os.ReadDir(absolutePath) 
	if err != nil {
		return nil, err
	}
	ret := []PickerEntry{}
	for _, entry := range dir {
		var fileType FileOrDirectory
		if entry.IsDir() { fileType = Directory } else { fileType =  File } 
		ret = append(ret, PickerEntry{ name: entry.Name(), fileType: fileType })
	}
	return ret, nil
}

func getSerialized(posX, posY int) string {
	return fmt.Sprintf("%d%d", posX, posY)
}