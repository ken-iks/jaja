package document

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ken-iks/jaja/utils"
)

func (t *TextDocument) mouseHandler(msg tea.MouseMsg, children []utils.ComponentNode) []tea.Cmd {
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
							potentialNewStart := t.viewWindow.LineNum + 1
							t.viewWindow.LineNum = min(potentialNewStart, t.content.lineCount - t.bounds.SizeY)
						} else {
							potentialNewStart := t.viewWindow.LineNum - 1
							t.viewWindow.LineNum = max(0, potentialNewStart)
						}
					} else {
						t.scrollHorizontal(mouse.Button == tea.MouseWheelDown)
					}
				case tea.MouseWheelLeft:
					t.scrollHorizontal(false)
				case tea.MouseWheelRight:
					t.scrollHorizontal(true)
			}
			// after every scroll we update our children to the latest state
			horiz, vert := t.computeScrollBarArgs()
			cmds := []tea.Cmd{}
			for _, child := range children {
				cmds = append(cmds, utils.PropagateUpdate(child, message_UPDATE_SCROLLBAR{ args: horiz })...)
				cmds = append(cmds, utils.PropagateUpdate(child, message_UPDATE_SCROLLBAR{ args: vert })...)
			}
			return cmds
		
		case tea.MouseMotionMsg:
			// if i have an active click during mouse motion, it means I
			// am in the middle of a highlight drag
			if mouse := msg.Mouse(); mouse.Button == tea.MouseLeft {
				tailCharOrNil := t.getClosestTerminalCell(mouse)
				if tailCharOrNil == nil {
					return nil
				}
				// if I am already in an active drag, then I just have to update
				// the tail of the highlight range. If not, initalize it from wherever
				// the current cursor is (since this will be where the last mouse click)
				// event put us
				if t.activeDrag != nil {
					t.activeDrag.End = *tailCharOrNil.docPos
					return nil
				}
				// NOTE: assumption here is that I cant be in a drag with an active mouse
				// motion if there is not an acitve cursor set (there must have been a click
				// event first)
				t.activeDrag = &DocumentCoordinateRange{
					Start: t.cursorPos,
					End: *tailCharOrNil.docPos,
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
					charOrNil := t.getClosestTerminalCell(mouse)
					if charOrNil == nil {
						return nil
					}
					t.cursorPos = *charOrNil.docPos 
			}
	}
	return nil
}

func (t *TextDocument) scrollHorizontal(dir bool) {
	if t.maxHorizontalScroll() == 0 {
		return // cant scroll
	}
	if dir {
		t.viewWindow.GraphemeIdx = min(t.maxHorizontalScroll(), t.viewWindow.GraphemeIdx + 1)
	} else {
		t.viewWindow.GraphemeIdx = max(0, t.viewWindow.GraphemeIdx - 1)
	}
}


func (t *TextDocument) isInsideDragRange(x,y int) bool {
	activeDrag := t.GetTerminalCoordinateRange(t.activeDrag, t.terminalLookupTable)
	if activeDrag == nil {
		return false
	}
	return min(activeDrag.start.X, activeDrag.end.X) <= x &&
			max(activeDrag.start.X, activeDrag.end.X) >= x &&
			min(activeDrag.start.Y, activeDrag.end.Y) <= y &&
			max(activeDrag.start.Y, activeDrag.end.Y) >= y
}

// returns nil if there is no terminal cell on the row that the mouse is
func (t *TextDocument) getClosestTerminalCell(mouse tea.Mouse) *TerminalChar {
	if t.isOutsideBounds(mouse.X, mouse.Y) {
		return nil
	}
	char, found := t.GetClosestChar(mouse.X, mouse.Y)
	if !found {
		return nil
	}
	// this is the char closest to that pos.
	return char
}