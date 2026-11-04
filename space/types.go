package space

import (
	"image/color"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// This is the number of terminal cells reserved at the start of each
// row for line numbers
const lineNumWidth = 5

const tabWidth = 4

// TextSpace represents the core space on the terminal that
// is used for rendering TerminalRow's. A TextSpace can only
// write terminal rows in the addressable space in the SpaceBounds
type TextSpace struct {
	bounds *SpaceBounds
	showOutline bool
	cursorColor *color.Color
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
func NewTextSpace(showOutline bool) *TextSpace {
	return &TextSpace{
		showOutline: showOutline,
		viewWindow: DocumentCoordinate{ 0, 0 },
		content: NewTextContent([]byte{}) ,
	}
}


func (t *TextSpace) Init() tea.Cmd {
	return func() tea.Msg {
		return message_INIT_SPACE{}
	}
}

func (t *TextSpace) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case message_INIT_SPACE:
			if !t.getIsSessionReady() {
				// in the odd case that we hit an Update without having
				// set our space bounds, directly request it from the
				// framework. This case should likely not be hit
				return t, tea.Batch(tea.RequestCursorColor, tea.RequestWindowSize)
			}
			return t, nil
		case message_SET_CURSOR_POS:
			t.cursorPos = msg.pos
			return t, nil
		case tea.CursorColorMsg:
			t.cursorColor = &msg.Color
			return t, nil
		case tea.WindowSizeMsg:
			t.setSpaceBounds(msg.Width, msg.Height)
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
				case withModifiers([]KeyModifier{KM_CTRL}, 'c'):
					return t, tea.Quit
				case withModifiers([]KeyModifier{KM_SUPER}, 'c'):
					return t, nil // TODO: return a copy command
				case withModifiers([]KeyModifier{KM_SUPER}, 'v'):
					return t, nil // TODO: return a paste command
				
				default:
					// this just means I wrote regular writeable text, so just write it
					t.WriteChar(s)
					return t, nil
			}
	}
	return t, nil
}

func (t *TextSpace) View() tea.View {
	if !t.getIsSessionReady() {
		// dont render anything until session is ready
		return tea.NewView("")
	}
	renderTargetStr := t.renderHandler()
	// TODO: make a footer sytle with this renderTargetStr += "\nPress ctrl+c to quit.\n"
	view := tea.NewView(renderTargetStr)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion
	
	cursorScreenCoords := t.GetTerminalCoordinates(t.cursorPos, t.terminalLookupTable, true)
	if cursorScreenCoords != nil {
		view.Cursor = tea.NewCursor(cursorScreenCoords.X, cursorScreenCoords.Y)
	}
	view.OnMouse = t.mouseHandler()
	return view
}

