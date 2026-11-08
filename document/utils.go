package document

import "github.com/rivo/uniseg"

func (t *TextDocument) textWidth() int {
	return t.bounds.SizeX - lineNumWidth
}

func (t *TextDocument) maxHorizontalScroll() int {
	return max(0, t.content.longestLineGraphemes - t.textWidth())
}

func (t *TextDocument) shiftCursorUp(resetHorizontal bool) {
	t.cursorPos.LineNum--
	if resetHorizontal {
		t.cursorPos.GraphemeIdx = t.content.LineLength(t.cursorPos.LineNum)
	}
	t.clampCursor()
}

func (t *TextDocument) shiftCursorDown(resetHorizontal bool) {
	t.cursorPos.LineNum++
	if resetHorizontal {
		t.cursorPos.GraphemeIdx = 0
	}
	t.clampCursor()
}

func (t *TextDocument) shiftCursorRight() {
	t.cursorPos.GraphemeIdx++
	t.clampCursor()
}

func (t *TextDocument) shiftCursorByChars(s string) {
	t.cursorPos.GraphemeIdx += uniseg.GraphemeClusterCount(s)
	t.clampCursor()
}

func (t *TextDocument) shiftCursorLeft() {
	t.cursorPos.GraphemeIdx--
	t.clampCursor()
}

func (t *TextDocument) clampCursor() {
	t.cursorPos.LineNum = max(0, min(t.cursorPos.LineNum, t.content.lineCount - 1))
	t.cursorPos.GraphemeIdx = max(0, min(t.cursorPos.GraphemeIdx, t.content.LineLength(t.cursorPos.LineNum)))
}
