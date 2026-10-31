package space

import (
	tea "charm.land/bubbletea/v2"
)

func (t *TextSpace) mouseHandler() func(msg tea.MouseMsg) tea.Cmd {
	return func(msg tea.MouseMsg) tea.Cmd {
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
					tailPosOrNil := t.getClosestTerminalCell(mouse)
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
						cursorOrNil := t.getClosestTerminalCell(mouse)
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


func (t *TextSpace) isInsideDragRange(x,y int) bool {
	return min(t.activeDrag.start.X, t.activeDrag.end.X) <= x &&
			max(t.activeDrag.start.X, t.activeDrag.end.X) >= x &&
			min(t.activeDrag.start.Y, t.activeDrag.end.Y) <= y &&
			max(t.activeDrag.start.Y, t.activeDrag.end.Y) >= y
}

// returns nil if there is no terminal cell on the row that the mouse is
func (t *TextSpace) getClosestTerminalCell(mouse tea.Mouse) *TerminalCell {
	if t.bounds.TopLeft.X + t.bounds.SizeX < mouse.X || 
	t.bounds.TopLeft.X + lineNumWidth > mouse.X ||
	t.bounds.TopLeft.Y + t.bounds.SizeY  < mouse.Y ||
	t.bounds.TopLeft.Y > mouse.Y {
		return nil
	}
	char, found := t.GetClosestChar(mouse.X, mouse.Y)
	if !found {
		return nil
	}
	// this is the char closest to that pos.
	return &TerminalCell{ X: char.pos, Y: mouse.Y }
}