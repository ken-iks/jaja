package document

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ken-iks/jaja/utils"
)

/**
 * Things that allow document struct to implement the writeable interface
 */
type DocWriter struct {
	doc *TextDocument
}

func NewDocWriter(t *TextDocument) DocWriter {
	return DocWriter{ doc: t }
}

func (d DocWriter) SendMessage(m tea.KeyMsg) tea.Cmd {
	return tea.Batch(d.doc.Update(m, nil)...)
}

func (d DocWriter) CursorPos() *utils.TerminalCell {
	return d.doc.GetTerminalCoordinates(
		d.doc.cursorPos, 
		d.doc.terminalLookupTable, 
		true,
	)
}

func (d DocWriter) IsInsideBounds(X,Y int) bool {
	return !d.doc.isOutsideBounds(X,Y)
}



