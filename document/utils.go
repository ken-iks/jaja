package document

import "github.com/rivo/uniseg"

// this is the maximum width (in terminal cells) that can be given to text
// within the document (bounds.sizeX - the width taken up
// to render the line numbers on the left side)
func (t *TextDocument) textWidth() int {
	return t.bounds.SizeX - lineNumWidth
}

// this is the maximum number of terminal cells that can be scrolled from the
// left side of the document to the right. So when your scroll progress reaches
// this number, then you can no longer move more to the right. Max scroll = 0 means
// that there is not yet any line in the doc that takes up more space than the 
// view window can render horizonatally (so no need to show the scrollbar)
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

func (t *TextDocument) isOutsideBounds(X, Y int) bool {
	return t.bounds.TopLeft.X + t.bounds.SizeX < X || 
	t.bounds.TopLeft.X + lineNumWidth > X ||
	t.bounds.TopLeft.Y + t.bounds.SizeY  < Y ||
	t.bounds.TopLeft.Y > Y
}

/**
 * computes the (horizontal, vertical) scroll bar args for passing to the
 * scrollbar children
 */
func (t *TextDocument) computeScrollBarArgs() (ScrollBar, ScrollBar) {
	horizontal := ScrollBar{ 
		ViewportSize: t.textWidth(), ContentSize: t.content.longestLineGraphemes, 
		ViewportOffset: t.viewWindow.GraphemeIdx, Orientation: HORIZONTAL,  
		NonDominantOffset: t.bounds.TopLeft.Y + t.bounds.SizeY + 1,
	}
	vertical := ScrollBar {
		ViewportSize: t.bounds.SizeY, ContentSize: t.content.lineCount,
		ViewportOffset: t.viewWindow.LineNum, Orientation: VERTICAL,
		NonDominantOffset: t.bounds.TopLeft.X + t.bounds.SizeX + 3,
	}
	return horizontal, vertical
}