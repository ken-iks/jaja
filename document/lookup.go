package document

import (
	"github.com/google/btree"
	"github.com/ken-iks/jaja/utils"
)

type TerminalChar struct {
	char string
	// pos is the terminal screen cell offset into this row at the start
	// of the character, which is mostly not the actual grapheme offset into
	// the line (since we will render other things on the screen like line num)
	pos int

	// the position of the start of this char into the underlying document
	docPos *DocumentCoordinate
}

type TerminalRow struct {
	chars *btree.BTreeG[TerminalChar]
	// pos is the terminal screen row number, which is not necessarily
	// the row in the underlying data
	pos int 

	// size is the number of characters (grapheme clusters) rendered on the
	// line
	size int

	// the position of the start of the row into the underlying document
	docPos *DocumentCoordinate
}

type TerminalScreenLookup struct {
	rows *btree.BTreeG[TerminalRow] 
}
 
// returns the character that is the rightmost closest to the input x,y screen
// coordinates
func (t *TextDocument) GetClosestChar(x, y int) (*TerminalChar, bool) {
	// note: we can use a probe key with just our pos set because Get uses
	// our less function for comparison and we only compare that struct field
	row, found := t.terminalLookupTable.rows.Get(TerminalRow{ pos: y }) 
	if !found {
		return nil, false
	}
	var closest *TerminalChar
	row.chars.Ascend(func(item TerminalChar) bool {
		isLess := item.pos <= x
		if isLess {
			return true
		}
		// this gets the first item that is not less than the
		// x, y pos
		closest = &item
		return false
	})
	
	if closest == nil {
		lastCharOnLine, found := row.chars.Max()
		if !found {
			// this means the line is empty! so use the offset of the byte
			// offset of the row itself, so char is empty string at the start
			// of the line!
			return &TerminalChar{
				"",
				t.bounds.TopLeft.X + lineNumWidth,
				row.docPos,
			}, true
		}
		endOfLine := DocumentCoordinate{
			LineNum: lastCharOnLine.docPos.LineNum,
			GraphemeIdx: lastCharOnLine.docPos.GraphemeIdx + 1,
		}
		closest = &TerminalChar{
			"",
			lastCharOnLine.pos + utils.CellWidth(lastCharOnLine.char),
			&endOfLine,
		}
	}
	return closest, true
}

func (t *TextDocument) GetClosestRow(y int) (*TerminalRow, bool) {
	row, found := t.terminalLookupTable.rows.Get(TerminalRow{ pos: y }) 
	return &row, found
}