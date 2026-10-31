package space

import (
	"slices"

	"github.com/rivo/uniseg"
)

func (t *TextSpace) WriteChar(s string) {
	t.content.raw = slices.Insert(t.content.raw, t.cursorPos.GlobalOffset, []byte(s)...)
	if s == "\n" {
		t.shiftCursorDown(true)
	} else {
		t.shiftCursorByChars(s)
	}
}

func (t *TextSpace) RemoveChar() {
	
	offsets, found := t.GetClosestHorizontalCharBytePos(t.cursorPos.X, t.cursorPos.Y)
	if !found {
		return
	}
	prev, err := t.content.GetPrevChar(t.cursorPos.Y, offsets.offsetIntoRow)
	if err != nil {
		return
	}
	t.content.raw = slices.Delete(t.content.raw, prev.offset, prev.offset + len(prev.raw))
	if prev.raw == "\n" {
		t.updateCursorPos(t.cursorPos.X, t.cursorPos.Y - 1)
	} else {
		t.updateCursorPos(t.cursorPos.X - uniseg.StringWidth(prev.raw), t.cursorPos.Y )
	}
}
