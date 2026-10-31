package space

import "github.com/rivo/uniseg"

func (t *TextSpace) textWidth() int {
	return t.bounds.SizeX - lineNumWidth
}

func (t *TextSpace) maxHorizontalScroll() int {
	return max(0, t.content.longestLine - t.textWidth())
}

func (t *TextSpace) updateCursorPos(x, y int) {
	row, found := t.GetClosestRow(y)
	if !found {
		return
	}
	char, found := t.GetClosestChar(x, y)
	if !found {
		t. cursorPos = row.docPos
		return
	}
	t.cursorPos = char.docPos
}

func (t *TextSpace) shiftCursorUp() {
	t.cursorPos.LineNum--
}

func (t *TextSpace) shiftCursorDown(resetHorizontal bool) {
	t.cursorPos.LineNum++
	if resetHorizontal {
		t.cursorPos.GraphemeIdx = 0
	}
}

func (t *TextSpace) shiftCursorRight() {
	t.cursorPos.GraphemeIdx++
}

func (t *TextSpace) shiftCursorByChars(s string) {
	t.cursorPos.GraphemeIdx += uniseg.StringWidth(s)
}

func (t *TextSpace) shiftCursorLeft() {
	t.cursorPos.GraphemeIdx--
}
