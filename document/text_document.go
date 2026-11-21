package document

import (
	"image/color"
	"fmt"
	"strings"
	
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/charmbracelet/x/ansi"
	"github.com/google/btree"
	"github.com/ken-iks/jaja/utils"
)

// This is the number of terminal cells reserved at the start of each
// row for line numbers
const lineNumWidth = 5

// TextDocument represents the core space on the terminal that
// is used for rendering TerminalRow's. A TextDocument can only
// write terminal rows in the addressable space in the SpaceBounds
type TextDocument struct {
	bounds utils.TerminalCellArea
	showOutline bool
	cursorColor color.Color
	cursorPos DocumentCoordinate
	// activeDrag represents a cursor drag event with start being where
	// the last click event was before the first drag event was seen
	activeDrag *DocumentCoordinateRange
	baseStyle lipgloss.Style
	content TextContent
	// viewWindow is the window over the underlying content
	// that represents the content being currently viewed on the screen
	// This field sets the 'top left' of our content - in that it represents
	// the outermost corner of out viewable text box. The total viewable content
	// on a given render is [viewWindow + SpaceBounds] over the underlying
	// content []byte
	viewWindow DocumentCoordinate
	// the terminal lookup table can be used to efficiently traverse the
	// terminal screen coordinate space and also convert that into the
	// underlying byte offsets into the data
	terminalLookupTable *TerminalScreenLookup
}

// at this point the text space is not yet ready to be put
// to use - bounds still need to be set
func NewTextDocument(bounds utils.TerminalCellArea ,cursorColor color.Color) *TextDocument {
	ts := &TextDocument{
		showOutline: true,
		viewWindow: DocumentCoordinate{ 0, 0 },
		content: NewTextContent([]byte{}) ,
		bounds: bounds,
		cursorColor: cursorColor,
		cursorPos: DocumentCoordinate{ 0, 0 },
	}
	// sets the core bounds for the editor and defines the base style
	ts.resizeBounds(ts.bounds)
	return ts
}

func NewTextDocumentComponent(bounds utils.TerminalCellArea, cursorColor color.Color,
) *utils.ComponentInteriorNode {
	state := &TextDocument{
		showOutline: true,
		viewWindow: DocumentCoordinate{ 0, 0 },
		content: NewTextContent([]byte{}) ,
		bounds: bounds,
		cursorColor: cursorColor,
		cursorPos: DocumentCoordinate{ 0, 0 },
	}
	// sets the core bounds for the editor and defines the base style
	state.resizeBounds(bounds)
	writer := NewDocWriter(state)

	horiz, vert := state.computeScrollBarArgs()
	children := []utils.ComponentNode{ 
		NewFileTitleComponent("ken.txt", bounds),
		NewScrollBarComponent(horiz),
		NewScrollBarComponent(vert),
		&utils.ComponentLeafNode{
			Draw: func() []*lipgloss.Layer { return state.Draw() },
		},
	}

	return &utils.ComponentInteriorNode{
		Bounds: bounds,
		Children: children,
		Update: func(m tea.Msg) []tea.Cmd { return state.Update(m, children) },
		Writer: writer,
	}
}

func (t *TextDocument) Update(msg tea.Msg, children []utils.ComponentNode) []tea.Cmd {
	switch msg := msg.(type) {
		case tea.MouseMsg:
			return t.mouseHandler(msg, children) 
		case utils.MESSAGE_RESIZE_BOUNDS:
			t.resizeBounds(msg.Bounds)
			return nil
		case tea.KeyPressMsg:
			switch s :=msg.String(); s {
				case "enter":
					t.WriteChar("\n")
					return nil
				case "tab":
					t.WriteChar("\t")
					return nil
				case "space":
					t.WriteChar(" ")
				case "backspace":
					t.RemoveChar()
					return nil
				case "up":
					t.shiftCursorUp(false)
					return nil
				case "down":
					t.shiftCursorDown(false)
					return nil
				case "right":
					t.shiftCursorRight()
					return nil
				case "left":
					t.shiftCursorLeft()
					return nil
				case "esc":
					// TODO: something
					return nil
				case utils.WithModifiers([]utils.KeyModifier{utils.KM_SUPER}, 'c'):
					return nil // TODO: return a copy command
				case utils.WithModifiers([]utils.KeyModifier{utils.KM_SUPER}, 'v'):
					return nil // TODO: return a paste command
				
				default:
					// this just means I wrote regular writeable text, so just write it
					t.WriteChar(s)
					return nil
			}
	}
	return nil
}

func (t *TextDocument) Draw() []*lipgloss.Layer {
	lookupTreeRows := btree.NewG[TerminalRow](32, func(a, b TerminalRow) bool { return a.pos < b.pos })
	terminalLookupTable := TerminalScreenLookup{ rows: lookupTreeRows }
	
	var renderTarget strings.Builder

	// This is the vertical offset in terms of the terminal cells
	currVerticalOffset := t.bounds.TopLeft.Y
	
	for i, row := range t.content.Rows(t.viewWindow.LineNum, t.bounds.SizeY) {
		// this is horizontal offset in terms of terminal cells
		currHorizontalOffset := t.bounds.TopLeft.X
		lookupTreeRowChars := btree.NewG[TerminalChar](32, func(a, b TerminalChar) bool { return a.pos < b.pos })
		// add greyed line number that takes up at most 5 cells
		lineNum := fmt.Sprintf("%d", i+1)
		paddedLineNum := utils.WithRightPad(lineNum, lineNumWidth)
		// recall that you can nest stylings in the case where its not
		// different color configs
		coloredLineNum := utils.WithColor(paddedLineNum, lipgloss.Blue) // TODO: if cursor is on row make the num white
		renderTarget.WriteString(coloredLineNum)
		// This is the horizontal offset in terms of the terminal cells
		currHorizontalOffset += ansi.StringWidth(coloredLineNum)
		charCount := 0
		for char := range row.Chars(t.viewWindow.GraphemeIdx, t.textWidth()) {
			toWrite := char.raw
			documentPosition := DocumentCoordinate{ LineNum: i, GraphemeIdx: t.viewWindow.GraphemeIdx + charCount }
			lookupTreeRowChars.ReplaceOrInsert(TerminalChar{ char: toWrite, pos: currHorizontalOffset, docPos: &documentPosition })
			if t.activeDrag != nil && t.isInsideDragRange(currHorizontalOffset, currVerticalOffset) {
				toWrite = utils.WithHighlight(toWrite, t.cursorColor)
			}
			renderTarget.WriteString(toWrite)
			currHorizontalOffset += utils.CellWidth(char.raw)
			charCount++
		}
		documentPosition := DocumentCoordinate{ LineNum: i, GraphemeIdx: t.viewWindow.GraphemeIdx }
		lookupTreeRows.ReplaceOrInsert(TerminalRow{ chars: lookupTreeRowChars, pos: currVerticalOffset, size: charCount, docPos: &documentPosition })
		renderTarget.WriteString("\n") // renderer owns new line rendering so it can handle sizing
		currVerticalOffset ++
	}
	t.terminalLookupTable = &terminalLookupTable
	renderTargetStr := t.baseStyle.Render(renderTarget.String())
	return []*lipgloss.Layer{ lipgloss.NewLayer(renderTargetStr).X(t.bounds.TopLeft.X).Y(t.bounds.TopLeft.Y) }
}



