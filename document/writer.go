package document

import (
	"slices"
)

func (t *TextDocument) WriteChar(s string) {
	offset, err := t.content.GetOffset(t.cursorPos.LineNum, t.cursorPos.GraphemeIdx)
	if err != nil {
		return //TODO?
	}
	t.content.raw = slices.Insert(t.content.raw, offset, []byte(s)...)
	t.content.refreshMetadata()
	if s == "\n" {
		// measure the indent before moving, while the cursor is still on the
		// line enter was pressed on
		indent := t.content.GetLineIndent(t.cursorPos.LineNum, t.cursorPos.GraphemeIdx)
		t.shiftCursorDown(true)
		for _ = range indent {
			t.WriteChar("\t")
		}
	} else {
		t.shiftCursorByChars(s)
	}
}

func (t *TextDocument) RemoveChar() {
	prevChar, err := t.content.GetChar(t.cursorPos.LineNum, t.cursorPos.GraphemeIdx - 1)
	if err != nil {
		prevRow, found := t.content.getRow(t.cursorPos.LineNum-1)
		if !found {
			// this means that there is no character prior to the cursor and I don't even
			// have a previous row, so remove is a no op
			return
		}
		// in this case, I need to delete a newline at the end of the line above this
		// one
		t.shiftCursorUp(true)
		if t.cursorPos.LineNum != 0 {
			t.content.raw = slices.Delete(
				t.content.raw, prevRow.offset + len(prevRow.raw) - len("\n"), 
				prevRow.offset + len(prevRow.raw),
			)
			t.content.refreshMetadata()
			t.shiftCursorLeft()
		}
		return
	}
	t.content.raw = slices.Delete(t.content.raw, prevChar.offset, prevChar.offset + len(prevChar.raw))
	t.content.refreshMetadata()
	t.shiftCursorLeft()
}
