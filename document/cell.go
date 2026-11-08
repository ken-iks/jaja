package document

import "github.com/ken-iks/jaja/utils"

// Generic object representing a range of cells in a Space
type TerminalCellRange struct {
	start utils.TerminalCell
	end utils.TerminalCell
}