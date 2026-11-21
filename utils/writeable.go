package utils

import tea "charm.land/bubbletea/v2"

/**
 * Writeable is an interface for something on a screen that
 * is able to be written to by calling the SendMessage.
 * 
 * It should provide a CursorPos getter such that the App can
 * choose whether or not to render its cursor pos as the global
 * cursor pos for a given frame
 */
type Writeable interface {
	// Sends the Update to the writeable component in place.
	// Component is responsible for properly moving its cursor
	// after write succeeds
	SendMessage(tea.KeyMsg) tea.Cmd
	// Returns true iff terminal cell (x,y) is within the writeable
	// bounds of the component 
	IsInsideBounds(X, Y int) bool
	// Returns the absolute pos of the cursor on this component, if there
	// is an active one
	// 
	// This will be called AFTER the app render, so each writeable component
	// should be up to date with the latest positional updates
	CursorPos() *TerminalCell
}