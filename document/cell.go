package document

import "github.com/ken-iks/jaja/utils"

// Generic object representing a range of cells in the terminal
type TerminalCellRange struct {
	start utils.TerminalCell
	end utils.TerminalCell
}

// Generic object representing a range of bytes in a document
type DocumentPosRange struct {
	startOffset int
	endOffset int
}