package space

import (
	"fmt"
	"image/color"
	"math"

	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/google/btree"
)

// TextContentWindow is the window over the underlying content
// that represents the content being currently viewed on the screen
// This field sets the 'top left' of our content - in that it represents
// the outermost corner of out viewable text box. The total viewable content
// on a given render is [TextContentWindow + SpaceBounds] over the underlying
// content []byte
type TextContentWindow struct {
	// which line into the text content are we starting with
	startLine int
	// for a given rendered line, what byte offset into the line
	// do we start rendering from
	startOffsetIntoLine int
}

// TerminalCell represents the terminal coordinates of a single
// terminal cell
type TerminalCell struct {
	X int
	Y int
}

// This is the number of terminal cells reserved at the start of each
// row for line numbers
const lineNumWidth = 5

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

// Generic object representing a range of cells in a Space
type SpaceRange struct {
	start TerminalCell
	end TerminalCell
}

// TextSpace represents the core space on the terminal that
// is used for rendering TerminalRow's. A TextSpace can only
// write terminal rows in the addressable space in the SpaceBounds
type TextSpace struct {
	bounds *SpaceBounds
	showOutline bool
	cursorColor *color.Color
	cursorPos *TerminalCell
	// activeDrag represents a cursor drag event with start being where
	// the last click event was before the first drag event was seen
	activeDrag *SpaceRange
	baseStyle lipgloss.Style
	content TextContent
	viewWindow TextContentWindow
}

// at this point the text space is not yet ready to be put
// to use - bounds still need to be set
func NewTextSpace(showOutline bool) *TextSpace {
	return &TextSpace{
		showOutline: showOutline,
		viewWindow: TextContentWindow{ 0, 0 },
		content: NewTextContent([]byte{}) ,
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

func (t *TextSpace) getIsSessionReady() bool {
	return t.bounds != nil && t.cursorColor != nil
}

// setSpaceBounds is the core function that intializes our space for writing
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
		BorderTopBackground(lipgloss.White).
		PaddingTop(2).
		PaddingRight(2)
	if t.showOutline {
		t.baseStyle = withBorder
	} else {
		t.baseStyle = withPadding
	}
	t.baseStyle = t.baseStyle.
		Width(terminalWidth - (2 * paddingW)).
		Height(terminalHeight - (2 * paddingH))
	leftBoundX := t.baseStyle.GetBorderLeftSize() + 
					t.baseStyle.GetPaddingLeft() + 
					t.baseStyle.GetMarginLeft()
	topBoundY := t.baseStyle.GetBorderTopSize() + 
					t.baseStyle.GetPaddingTop() + 
					t.baseStyle.GetMarginTop()
	
	rightBoundX := terminalWidth - 
		(t.baseStyle.GetBorderRightSize() + t.baseStyle.GetPaddingRight() + t.baseStyle.GetMarginRight())
	bottomBoundY := terminalHeight - 
		(t.baseStyle.GetBorderBottomSize() + t.baseStyle.GetPaddingBottom() + t.baseStyle.GetMarginBottom())

	t.bounds = &SpaceBounds{
		TopLeft: TerminalCell{ leftBoundX, topBoundY },
		SizeX: rightBoundX - leftBoundX,
		SizeY: bottomBoundY - topBoundY,
	}
	t.cursorPos = &TerminalCell{ leftBoundX + lineNumWidth, topBoundY }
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
			t.updateCursorPos(msg.x, msg.y)
			return t, nil
		case tea.CursorColorMsg:
			t.cursorColor = &msg.Color
			return t, nil
		case tea.WindowSizeMsg:
			t.setSpaceBounds(msg.Width, msg.Height)
			return t, nil
		case tea.KeyPressMsg:
			switch msg.String() {
				// TODO: use a state machine to make it so that its
				// ctrl double c to be able to close program not just
				// regular ctrl c
				case withModifiers([]KeyModifier{KM_CTRL}, 'c'):
					return t, tea.Quit
				case withModifiers([]KeyModifier{KM_SUPER}, 'c'):
					return t, nil // TODO: return a copy command
				case withModifiers([]KeyModifier{KM_SUPER}, 'v'):
					return t, nil // TODO: return a paste command
			}
	}
	return t, nil
}


func (t *TextSpace) View() tea.View {
	if !t.getIsSessionReady() {
		// dont render anything until session is ready
		return tea.NewView("")
	}
	renderTargetStr, terminalLookupTable := t.renderHandler()
	// TODO: make a footer sytle with this renderTargetStr += "\nPress ctrl+c to quit.\n"
	view := tea.NewView(renderTargetStr)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion
	if t.cursorPos != nil {
		view.Cursor = tea.NewCursor(t.cursorPos.X, t.cursorPos.Y)
	}
	view.OnMouse = t.mouseHandler(terminalLookupTable)
	return view
}

// core render walker that renders the correct 
func (t *TextSpace) renderHandler() (string, terminalScreenLookup) {
	lookupTreeRows := btree.NewG[terminalRow](32, func(a, b terminalRow) bool { return a.pos < b.pos })
	terminalLookupTable := terminalScreenLookup{ rows: lookupTreeRows }
	
	var renderTarget strings.Builder

	// This is the vertical offset in terms of the terminal cells
	currVerticalOffset := t.bounds.TopLeft.Y
	
	for i, row := range t.content.Rows(t.viewWindow.startLine, t.bounds.SizeY) {
		// this is horizontal offset in terms of terminal cells
		currHorizontalOffset := t.bounds.TopLeft.X
		lookupTreeRowChars := btree.NewG[terminalChar](32, func(a, b terminalChar) bool { return a.pos < b.pos })
		// add greyed line number that takes up at most 5 cells
		lineNum := fmt.Sprintf("%d", i+1)
		paddedLineNum := withRightPad(lineNum, lineNumWidth)
		// recall that you can nest stylings in the case where its not
		// different color configs
		coloredLineNum := withColor(paddedLineNum, lipgloss.Blue) // TODO: if cursor is on row make the num white
		renderTarget.WriteString(coloredLineNum)
		currHorizontalOffset += ansi.StringWidth(coloredLineNum)
		
		for char := range row.Chars(t.viewWindow.startOffsetIntoLine, t.textWidth()) {
			toWrite := char.raw
			lookupTreeRowChars.ReplaceOrInsert(terminalChar{ char: toWrite, pos: currHorizontalOffset })
			if t.activeDrag != nil && t.isInsideDragRange(currHorizontalOffset, currVerticalOffset) {
				toWrite = withHighlight(toWrite, *t.cursorColor)
			}
			renderTarget.WriteString(toWrite)
			// NOTE: we directly recompute the number of terminal cells the string takes up
			// because we may have added extra length to it with any extra styling we add for
			// render
			currHorizontalOffset += ansi.StringWidth(toWrite)
		}
		lookupTreeRows.ReplaceOrInsert(terminalRow{ chars: lookupTreeRowChars, pos: currVerticalOffset })
		renderTarget.WriteString("\n") // renderer owns new line rendering so it can handle sizing
		currVerticalOffset ++
	}
	renderTargetStr := t.withFileTitle(t.baseStyle.Render(renderTarget.String()), "ken.txt")
	return t.withScrollBars(renderTargetStr), terminalLookupTable
}

// Adds the file title overlayed on top of the top border
func (t *TextSpace) withFileTitle(target, fname string) string {
	//padding is 2 TODO: centralize that somewhere
	borderTitleY := t.bounds.TopLeft.Y - 3
	borderCenterX := (t.bounds.TopLeft.X + t.bounds.SizeX) / 2
	// have to shift the title back by half its size so we get
	// valid centered text (layers X/Y sets the top left corner)
	borderTitleX := borderCenterX - (len(fname) / 2)
	titleStyle := lipgloss.NewStyle().Background(lipgloss.White).Foreground(lipgloss.Black)
	// NOTE: between layers the nested color bug doesnt exist - but be cautious
	// not to carelessly do this kind of pattern within a given layer
	titleLayer := lipgloss.NewLayer(titleStyle.Render(fname)).X(borderTitleX).Y(borderTitleY).Z(1)
	baseLayer := lipgloss.NewLayer(target)
	return lipgloss.NewCompositor(baseLayer, titleLayer).Render()
}

func (t *TextSpace) withScrollBars(target string) string {
	// TODO: add cleanup for all the float 64 computation stuff
	baseLayer := lipgloss.NewLayer(target)
	horizontalBarY := t.bounds.TopLeft.Y + t.bounds.SizeY + 3
	trackWidth := t.textWidth()
	horizontalBarSize := max(1, int(math.Floor(min(1.0, float64(trackWidth) / float64(t.content.longestLine)) * float64(trackWidth))))
	scrollProgress := 0.0
	if maxScroll := t.maxHorizontalScroll(); maxScroll > 0 {
		scrollProgress = float64(t.viewWindow.startOffsetIntoLine) / float64(maxScroll)
	}
	horizontalBarX := int(math.Round(scrollProgress * float64(trackWidth - horizontalBarSize))) + t.bounds.TopLeft.X + lineNumWidth
	horizontalBar := withHighlight(strings.Repeat(".", horizontalBarSize), lipgloss.White)
	horizontalBarLayer := lipgloss.NewLayer(horizontalBar).X(horizontalBarX).Y(horizontalBarY).Z(1)
	
	verticalBarX := t.bounds.TopLeft.X + t.bounds.SizeX + 9
	verticalBarY := int(math.Floor(((float64(t.viewWindow.startLine) / float64(t.content.lineCount))) *  float64(t.bounds.SizeY))) + t.bounds.TopLeft.Y
	verticalBarSize := min(1.0, float64(t.bounds.SizeY) / float64(t.content.lineCount)) * float64(t.bounds.SizeY)
	verticalBar := withHighlight(strings.Repeat(".\n", int(math.Floor(verticalBarSize))), lipgloss.White)
	verticalBarLayer := lipgloss.NewLayer(verticalBar).X(verticalBarX).Y(verticalBarY).Z(1)

	return lipgloss.NewCompositor(baseLayer, horizontalBarLayer, verticalBarLayer).Render()
}

func (t *TextSpace) textWidth() int {
	return t.bounds.SizeX - lineNumWidth
}

func (t *TextSpace) maxHorizontalScroll() int {
	return max(0, t.content.longestLine - t.textWidth())
}

func (t *TextSpace) scrollHorizontal(dir bool) {
	if t.maxHorizontalScroll() == 0 {
		return // cant scroll
	}
	if dir {
		// NOTE: I technically need to do this for every line? If a given line has uneven sizes
		// of first chars?
		nextChar, err := t.content.GetNextChar(t.viewWindow.startLine, t.viewWindow.startOffsetIntoLine)
		if err != nil {
			return
		}
		potentialNewStart := nextChar.offsetIntoLine + len(nextChar.raw)
		t.viewWindow.startOffsetIntoLine = min(t.maxHorizontalScroll(), potentialNewStart)
	} else {
		prevChar, err := t.content.GetPrevChar(t.viewWindow.startLine, t.viewWindow.startOffsetIntoLine)
		if err != nil {
			return
		}
		t.viewWindow.startOffsetIntoLine = max(0, prevChar.offsetIntoLine)
	}
}

func (t *TextSpace) mouseHandler(tbl terminalScreenLookup) func(msg tea.MouseMsg) tea.Cmd {
	return func(msg tea.MouseMsg) tea.Cmd {
		// TODO: can add handling for all of the other types
		switch msg.(type) {
			case tea.MouseWheelMsg:
				mouse := msg.Mouse()
				if mouse.X < t.bounds.TopLeft.X || mouse.Y < t.bounds.TopLeft.Y {
					return nil
				}
				switch mouse.Button {
					case tea.MouseWheelUp, tea.MouseWheelDown:
						// if i am doing a vertical scroll but beneath the bottom of the 
						// document editor - then we count it as a horizontal scroll
						isVerticalScroll := mouse.Y < t.bounds.TopLeft.Y + t.bounds.SizeY
						if isVerticalScroll {
							if t.content.lineCount < t.bounds.SizeY {
								// can only scroll if there is enough lines
								return nil
							}
							if mouse.Button == tea.MouseWheelDown {
								potentialNewStart := t.viewWindow.startLine + 1
								t.viewWindow.startLine = min(potentialNewStart, t.content.lineCount - t.bounds.SizeY)
							} else {
								potentialNewStart := t.viewWindow.startLine - 1
								t.viewWindow.startLine = max(0, potentialNewStart)
							}
							return nil
						} else {
							t.scrollHorizontal(mouse.Button == tea.MouseWheelDown)
						}
					case tea.MouseWheelLeft:
						t.scrollHorizontal(false)
					case tea.MouseWheelRight:
						t.scrollHorizontal(true)
				}
			case tea.MouseMotionMsg:
				// if i have an active click during mouse motion, it means I
				// am in the middle of a highlight drag
				if mouse := msg.Mouse(); mouse.Button == tea.MouseLeft {
					tailPosOrNil := t.getClosestTerminalCell(mouse, tbl)
					if tailPosOrNil == nil {
						return nil
					}
					// if I am already in an active drag, then I just have to update
					// the tail of the highlight range. If not, initalize it from wherever
					// the current cursor is (since this will be where the last mouse click)
					// event put us
					if t.activeDrag != nil {
						t.activeDrag.end = TerminalCell{ tailPosOrNil.X, tailPosOrNil.Y }
						return nil
					}
					// NOTE: assumption here is that I cant be in a drag with an active mouse
					// motion if there is not an acitve cursor set (there must have been a click
					// event first)
					t.activeDrag = &SpaceRange{ 
						start: TerminalCell{ t.cursorPos.X, t.cursorPos.Y },
						end: TerminalCell{ tailPosOrNil.X, tailPosOrNil.Y },
					}
				}
			case tea.MouseClickMsg, tea.MouseReleaseMsg:
				if _, ok := msg.(tea.MouseClickMsg); ok {
					// if its  a regular click then we clear any active drag
					t.activeDrag = nil
				}
				mouse := msg.Mouse()
				switch mouse.Button {
					case tea.MouseLeft:
						cursorOrNil := t.getClosestTerminalCell(mouse, tbl)
						if cursorOrNil == nil {
							return nil
						}
						return func() tea.Msg { 
							return message_SET_CURSOR_POS{ cursorOrNil.X, cursorOrNil.Y } 
						}
				}
		}
		return nil
	}
}

func (t *TextSpace) isInsideDragRange(x,y int) bool {
	return min(t.activeDrag.start.X, t.activeDrag.end.X) <= x &&
			max(t.activeDrag.start.X, t.activeDrag.end.X) >= x &&
			min(t.activeDrag.start.Y, t.activeDrag.end.Y) <= y &&
			max(t.activeDrag.start.Y, t.activeDrag.end.Y) >= y
}

// returns nil if there is no terminal cell on the row that the mouse is
func (t *TextSpace) getClosestTerminalCell(mouse tea.Mouse, tbl terminalScreenLookup) *TerminalCell {
	if t.bounds.TopLeft.X + t.bounds.SizeX < mouse.X ||
	t.bounds.TopLeft.Y + t.bounds.SizeY  < mouse.Y {
		return nil
	}
	cursor, found := tbl.getClosestHorizontalPoint(mouse.X, mouse.Y)
	if !found {
		return nil
	}
	return cursor
}