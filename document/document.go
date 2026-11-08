package document

import "github.com/ken-iks/jaja/utils"

type DocumentCoordinate struct {
	LineNum int
	GraphemeIdx int
}

type DocumentCoordinateRange struct {
	Start DocumentCoordinate
	End DocumentCoordinate
}

func (t *TextDocument) GetTerminalCoordinateRange(d *DocumentCoordinateRange, lt *TerminalScreenLookup) *TerminalCellRange {
	s := t.GetTerminalCoordinates(d.Start, lt, false)
	e := t.GetTerminalCoordinates(d.End, lt, false)
	if s == nil || e == nil {
		return nil
	}
	return &TerminalCellRange{
		start: *s, end: *e,
	}
}

func (t *TextDocument) GetTerminalCoordinates(d DocumentCoordinate, lt *TerminalScreenLookup, isCursor bool) *utils.TerminalCell {
	var row *TerminalRow
	rowIter := func(item TerminalRow) bool {
		if item.docPos.LineNum == d.LineNum {
			row = &item
			return false
		}
		return true
	}
	lt.rows.Ascend(rowIter)
	if row == nil {
		// if its an empty doc, put cursor at first available writing position
		if isCursor && t.content.lineCount == 1 {
			return &utils.TerminalCell{ X: t.bounds.TopLeft.X + lineNumWidth, Y: t.bounds.TopLeft.Y }
		}
		return nil
	}
	var char *TerminalChar
	charIter := func(item TerminalChar) bool {
		if item.docPos.GraphemeIdx == d.GraphemeIdx {
			char = &item
			return false
		}
		return true
	}
	row.chars.Ascend(charIter)
	if char == nil {
		if !isCursor {
			return nil
		}
		last, found := row.chars.Max()
		if !found {
			// this means the row has no chars, so put the cursor at the start
			return &utils.TerminalCell{ X: t.bounds.TopLeft.X + lineNumWidth, Y: row.pos }
		}
		if d.GraphemeIdx == last.docPos.GraphemeIdx + 1 {
			return &utils.TerminalCell{ X: last.pos + utils.CellWidth(last.char), Y: row.pos }
		}
		return nil
	}
	return &utils.TerminalCell{ X: char.pos, Y: row.pos }
}