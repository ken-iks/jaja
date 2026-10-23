package space

import (
	"github.com/google/btree"
)

type terminalChar struct {
	char string
	pos int
	// byteOffset* are the offsets into the underlying
	// data that this screen is windowing over
	byteOffsetStart int
	byteOffsetEnd int
}

type terminalRow struct {
	chars *btree.BTreeG[terminalChar]
	pos int
}

type terminalScreenLookup struct {
	rows *btree.BTreeG[terminalRow] 
}

// getClosestHorizontalPoint will return the terminal cell (i,j) that is the leftmost
// closest point for which we have characters rendered on the terminal.
// Concretley, this means the greatest (i, j) for which j==y&&i<x
// Will return (nil ,false) if there are no characters rendered on that row
func (t *terminalScreenLookup) getClosestHorizontalPoint(x, y int) (*TerminalCell, bool) {
	// note: we can use a probe key with just our pos set because Get uses
	// our less function for comparison and we only compare that struct field
	row, found := t.rows.Get(terminalRow{ pos: y }) 
	if !found {
		return nil, false
	}
	var closest *terminalChar
	row.chars.Ascend(func(item terminalChar) bool {
		isLess := item.pos < x
		if isLess {
			closest = &item
			return true
		}
		return false
	})
	if closest == nil {
		return nil, false // this means we didnt have any chars in range before us
	}
	return &TerminalCell{ closest.pos, row.pos }, true
}