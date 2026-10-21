package space

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/google/btree"
)

type TerminalRow struct {
	content []byte
}

// TerminalCell represents the terminal coordinates of a single
// terminal cell
type TerminalCell struct {
	X int
	Y int
}

// Generic object representing the bounds of a 'space' on
// the terminal. TopLeft is the very first addressable terminal
// cell in the space (in its top left)
type SpaceBounds struct {
	TopLeft TerminalCell
	// maximum number of terminal cells that can
	// be displayed on a given line before horizontal
	// scroll
	SizeX int
	// maximum number of rows that can be displayed
	// without vertical scroll
	SizeY int
}

// TextSpace represents the core space on the terminal that
// is used for rendering TerminalRow's. A TextSpace can only
// write terminal rows in the addressable space in the SpaceBounds
type TextSpace struct {
	bounds *SpaceBounds
	rows []TerminalRow
	showOutline bool
	cursorPos *TerminalCell
	baseStyle lipgloss.Style
}

// at this point the text space is not yet ready to be put
// to use - bounds still need to be set
func NewTextSpace(maxSize int, showOutline bool) *TextSpace {
	return &TextSpace{
		// NOTE - rows will be appended to in real time instead
		// of pre assigned - and there is no need to 
		showOutline: showOutline,
	}
}

func (t *TextSpace) Init() tea.Cmd {
	return func() tea.Msg {
		return message_INIT_SPACE{}
	}
}

func (t *TextSpace) updateCursorPos(x, y int) {
	t.cursorPos = &TerminalCell{ x, y }
}

func (t *TextSpace) getIsBoundsSet() bool {
	return t.bounds != nil
}

// setSpaceBounds is the core function that intializes our space for writing,
// by set
func (t *TextSpace) setSpaceBounds(terminalWidth, terminalHeight int) {
	paddingH := terminalHeight * 1 / 8
	paddingW := terminalWidth * 1 / 8
	withPadding := lipgloss.NewStyle().MarginTop(paddingH).
		MarginBottom(paddingH).
		MarginLeft(paddingW).
		MarginRight(paddingW)
	withBorder := withPadding.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.White).
		Padding(2)
	if t.showOutline {
		t.baseStyle = withBorder
	} else {
		t.baseStyle = withPadding
	}

	leftBoundX := t.baseStyle.GetBorderLeftSize() + t.baseStyle.GetPaddingLeft() + t.baseStyle.GetMarginLeft()
	topBoundY := t.baseStyle.GetBorderTopSize() + t.baseStyle.GetPaddingTop() + t.baseStyle.GetMarginTop()
	rightBoundX := terminalWidth - (t.baseStyle.GetBorderRightSize() + t.baseStyle.GetPaddingRight() + t.baseStyle.GetMarginRight())
	bottomBoundY := terminalHeight - (t.baseStyle.GetBorderBottomSize() + t.baseStyle.GetPaddingBottom() + t.baseStyle.GetMarginBottom())

	t.bounds = &SpaceBounds{
		TopLeft: TerminalCell{ leftBoundX, topBoundY },
		SizeX: rightBoundX - leftBoundX,
		SizeY: bottomBoundY - topBoundY,
	}
}

func (t *TextSpace) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case message_INIT_SPACE:
			if !t.getIsBoundsSet() {
				// in the odd case that we hit an Update without having
				// set our space bounds, directly request it from the
				// framework. This case should likely not be hit
				return t, tea.RequestWindowSize
			}
			return t, nil
		case message_SET_CURSOR_POS:
			t.updateCursorPos(msg.x, msg.y)
			return t, nil
		case tea.WindowSizeMsg:
			t.setSpaceBounds(msg.Width, msg.Height)
			return t, nil
		case tea.KeyPressMsg:
			switch msg.String() {
				// TODO: use a state machine to make it so that its
				// ctrl double c to be able to close program not just
				// regular ctrl c
				case WithModifiers([]KeyModifier{KM_CTRL}, 'c'):
					return t, tea.Quit
			}
	}
	return t, nil
}


func (t *TextSpace) View() tea.View {
	if !t.getIsBoundsSet() {
		// dont render anything until bounds are set
		return tea.NewView("")
	}
	lookupTreeRows := btree.NewG[terminalRow](32, func(a, b terminalRow) bool { return a.pos < b.pos })
	terminalLookupTable := terminalScreenLookup{ rows: lookupTreeRows }
	
	var renderTarget strings.Builder
	// NOTE: iterating row by row instead of column by column so that we can fill out
	// the lookup tables per row
	currVerticalOffset := t.bounds.TopLeft.Y
	for _ = range t.bounds.SizeY {
		currHorizontalOffset := t.bounds.TopLeft.X
		lookupTreeRowChars := btree.NewG[terminalChar](32, func(a, b terminalChar) bool { return a.pos < b.pos })
		for _ = range t.bounds.SizeX {
			d := "."
			lookupTreeRowChars.ReplaceOrInsert(terminalChar{ char: d, pos: currHorizontalOffset })
			renderTarget.WriteString(d)
			currHorizontalOffset += ansi.StringWidth(d)
		}
		lookupTreeRows.ReplaceOrInsert(terminalRow{ chars: lookupTreeRowChars, pos: currVerticalOffset })
		currVerticalOffset ++
		renderTarget.WriteString("\n")
	}
	renderTargetStr := t.baseStyle.Render(renderTarget.String())
	renderTargetStr += "\nPress ctrl+c to quit.\n"
	view := tea.NewView(renderTargetStr)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion
	if t.cursorPos != nil {
		view.Cursor = tea.NewCursor(t.cursorPos.X, t.cursorPos.Y)
	}
	view.OnMouse = t.mouseHandler(terminalLookupTable)
	return view
}

func (t *TextSpace) mouseHandler(tbl terminalScreenLookup) func(msg tea.MouseMsg) tea.Cmd {
	return func(msg tea.MouseMsg) tea.Cmd {
		// TODO: can add handling for all of the other types
		switch msg.(type) {
			case tea.MouseClickMsg:
				mouse := msg.Mouse()
				switch mouse.Button {
					case tea.MouseLeft:
						if t.bounds.TopLeft.X + t.bounds.SizeX < mouse.X || 
						t.bounds.TopLeft.Y + t.bounds.SizeY  < mouse.Y {
							return nil
						}
						cursor, found := tbl.getClosestHorizontalPoint(mouse.X, mouse.Y)
						if !found {
							return nil
						}
						return func() tea.Msg { 
							return message_SET_CURSOR_POS{ cursor.X, cursor.Y } 
						}
				}
		}
		return nil
	}
}