package space

import "github.com/rivo/uniseg"

func (t *TextSpace) textWidth() int {
	return t.bounds.SizeX - lineNumWidth
}

func (t *TextSpace) maxHorizontalScroll() int {
	return max(0, t.content.longestLineGraphemes - t.textWidth())
}

func (t *TextSpace) shiftCursorUp(resetHorizontal bool) {
	t.cursorPos.LineNum--
	if resetHorizontal {
		t.cursorPos.GraphemeIdx = t.content.LineLength(t.cursorPos.LineNum)
	}
	t.clampCursor()
}

func (t *TextSpace) shiftCursorDown(resetHorizontal bool) {
	t.cursorPos.LineNum++
	if resetHorizontal {
		t.cursorPos.GraphemeIdx = 0
	}
	t.clampCursor()
}

func (t *TextSpace) shiftCursorRight() {
	t.cursorPos.GraphemeIdx++
	t.clampCursor()
}

func (t *TextSpace) shiftCursorByChars(s string) {
	t.cursorPos.GraphemeIdx += uniseg.GraphemeClusterCount(s)
	t.clampCursor()
}

func (t *TextSpace) shiftCursorLeft() {
	t.cursorPos.GraphemeIdx--
	t.clampCursor()
}

func (t *TextSpace) clampCursor() {
	t.cursorPos.LineNum = max(0, min(t.cursorPos.LineNum, t.content.lineCount - 1))
	t.cursorPos.GraphemeIdx = max(0, min(t.cursorPos.GraphemeIdx, t.content.LineLength(t.cursorPos.LineNum)))
}
