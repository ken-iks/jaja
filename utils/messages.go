package utils

import tea "charm.land/bubbletea/v2"

type MESSAGE_RESIZE_BOUNDS struct {
	Bounds TerminalCellArea
}

/**
 * The MouseHandler defines how our app handles
 * incoming mouse events
 * 
 * This is defined on App state, so any Internal node
 * that wants to own the mouse handling for that period
 * of time needs to 
 */
type MESSAGE_SET_MOUSE_HANDLER struct {
	Handle func(tea.MouseMsg) tea.Cmd
}

type MESSAGE_SET_CURSOR_POS struct {
	//TODO
}