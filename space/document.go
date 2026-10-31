package space

type DocumentCoordinate struct {
	LineNum int
	GraphemeIdx int
	GlobalOffset int
}

func (d *DocumentCoordinate) GetTerminalCoordinates(lt *TerminalScreenLookup) *TerminalCell {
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
		return nil
	}
	return &TerminalCell{ X: char.pos, Y: row.pos }
}