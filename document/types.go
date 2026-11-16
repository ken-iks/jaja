package document

import (
	"image/color"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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

func (t *TextDocument) Bounds() utils.TerminalCellArea { return t.bounds }

func (t *TextDocument) Init() tea.Cmd { return nil }

func (t *TextDocument) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case message_SET_CURSOR_POS:
			t.cursorPos = msg.pos
			return t, nil
		case utils.MESSAGE_RESIZE_BOUNDS:
			t.resizeBounds(msg.Bounds)
			return t, nil
		case tea.KeyPressMsg:
			switch s :=msg.String(); s {
				// TODO: use a state machine to make it so that its
				// ctrl double c to be able to close program not just
				// regular ctrl c
				case "enter":
					t.WriteChar("\n")
					return t, nil
				case "tab":
					t.WriteChar("\t")
					return t, nil
				case "space":
					t.WriteChar(" ")
				case "backspace":
					t.RemoveChar()
					return t, nil
				case "up":
					t.shiftCursorUp(false)
					return t, nil
				case "down":
					t.shiftCursorDown(false)
					return t, nil
				case "right":
					t.shiftCursorRight()
					return t, nil
				case "left":
					t.shiftCursorLeft()
					return t, nil
				case "esc":
					// TODO: something
					return t, nil
				case utils.WithModifiers([]utils.KeyModifier{utils.KM_SUPER}, 'c'):
					return t, nil // TODO: return a copy command
				case utils.WithModifiers([]utils.KeyModifier{utils.KM_SUPER}, 'v'):
					return t, nil // TODO: return a paste command
				
				default:
					// this just means I wrote regular writeable text, so just write it
					t.WriteChar(s)
					return t, nil
			}
	}
	return t, nil
}

func (t *TextDocument) View() tea.View {
	renderTargetStr := t.renderHandler()
	// TODO: make a footer sytle with this renderTargetStr += "\nPress ctrl+c to quit.\n"
	view := tea.NewView(renderTargetStr)
	
	cursorScreenCoords := t.GetTerminalCoordinates(t.cursorPos, t.terminalLookupTable, true)
	if cursorScreenCoords != nil {
		view.Cursor = tea.NewCursor(cursorScreenCoords.X, cursorScreenCoords.Y)
	}
	// NOTE: OnMouse is set on the View because hit-testing depends on the layout, which is
	// only known during render not during update (since Update runs before render)
	// 
	// If you wanted to handle the mouse events directly in Update, View would need to send
	// layout information back up to the Model... which breaks the contract of View being a
	// pure function of the Model state
	view.OnMouse = t.mouseHandler()
	return view
}

// COMPONENT DEFINITION:
func (p *TextDocument) Model() tea.Model {
	return p
}

func (p *TextDocument) Bounds() utils.TerminalCellArea {
	return p.bounds
}
