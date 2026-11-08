package utils

// Generic object representing the bounds of an area on
// the terminal. TopLeft is the very first addressable terminal
// cell in the space (in its top left)
type TerminalCellArea struct {
	TopLeft TerminalCell
	// maximum number of terminal cells that can
	// be displayed on a given line before horizontal
	// scroll
	SizeX int
	// maximum number of rows that can be displayed
	// without vertical scroll
	SizeY int
}

// TerminalCell represents the terminal coordinates of a single
// terminal cell
type TerminalCell struct {
	X int
	Y int
}