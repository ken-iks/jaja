package space

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/google/btree"
)

type SpaceRow struct {
	content []byte
} 

type SpaceSize struct {
	// maximum number of logical characters that can
	// be displayed on a given line before horizontal
	// scroll
	SizeX int
	// maximum number of rows that can be displayed
	// without vertical scroll
	SizeY int
}

// the SpaceCursor operates on the terminal view of the world
// and not the document one. See lookup tree logic in View() to
// see the difference
type SpaceCursor struct {
	PosX int
	PosY int
}

type TextSpace struct {
	rows []SpaceRow
	size SpaceSize
	showOutline bool
	cursor *SpaceCursor
}

func NewTextSpace(size int, showOutline bool) *TextSpace {
	return &TextSpace{
		rows: make([]SpaceRow, size),
		size: SpaceSize{ SizeX: size, SizeY: size },
		showOutline: showOutline,
	}
}

func (t *TextSpace) Init() tea.Cmd {
	return func() tea.Msg {
		return message_INIT_SPACE{}
	}
}

func (t *TextSpace) updateCursorPos(x, y int) {
	t.cursor = &SpaceCursor{ x, y }
}

func (t *TextSpace) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case message_INIT_SPACE:
			// Q: what do I actually want to do on init?
			return t, nil
		case message_SET_CURSOR_POS:
			t.updateCursorPos(msg.x, msg.y)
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
	withBorder := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.White).
		Padding(2)
	// NOTE: all sizes returned from lipgloss package are ansi adjusted and so
	// can be used as is
	horizontalOffsetOriginal := withBorder.GetBorderLeftSize() + withBorder.GetPaddingLeft() + withBorder.GetMarginLeft()
	verticalOffset := withBorder.GetBorderTopSize() + withBorder.GetPaddingTop() + withBorder.GetMarginTop()
	lookupTreeRows := btree.NewG[terminalRow](32, func(a, b terminalRow) bool { return a.pos < b.pos })
	terminalLookupTree := terminalScreenLookup{ rows: lookupTreeRows }
	
	var renderTarget strings.Builder
	// NOTE: iterating row by row instead of column by column so that we can fill out
	// the lookup tables per row
	for _ = range t.size.SizeY {
		currHorizontalOffset := horizontalOffsetOriginal
		lookupTreeRowChars := btree.NewG[terminalChar](32, func(a, b terminalChar) bool { return a.pos < b.pos })
		for _ = range t.size.SizeX {
			c := " · "
			lookupTreeRowChars.ReplaceOrInsert(terminalChar{ char: c, pos: currHorizontalOffset })
			renderTarget.WriteString(c)
			currHorizontalOffset += ansi.StringWidth(c)
		}
		lookupTreeRows.ReplaceOrInsert(terminalRow{ chars: lookupTreeRowChars, pos: verticalOffset })
		verticalOffset ++
		renderTarget.WriteString("\n")
	}
	renderTargetStr := withBorder.Render(renderTarget.String())
	renderTargetStr += "\nPress ctrl+c to quit.\n"
	view := tea.NewView(renderTargetStr)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion
	if t.cursor != nil {
		view.Cursor = tea.NewCursor(t.cursor.PosX, t.cursor.PosY)
	}
	view.OnMouse = func(msg tea.MouseMsg) tea.Cmd {
		// TODO: can add handling for all of the other types
		switch msg.(type) {
			case tea.MouseClickMsg:
				mouse := msg.Mouse()
				switch mouse.Button {
					case tea.MouseLeft:
						if lipgloss.Width(renderTargetStr) < mouse.X || lipgloss.Height(renderTargetStr) < mouse.Y {
							return nil
						}
						cursor, found := terminalLookupTree.getClosestHorizontalPoint(mouse.X, mouse.Y)
						if !found {
							return nil
						}
						return func() tea.Msg { 
							return message_SET_CURSOR_POS{ cursor.PosX, cursor.PosY} 
						}
				}
		}
		return nil
	}
	return view
}