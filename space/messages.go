package space

import "github.com/ken-iks/jaja/utils"

type message_RESIZE_BOUNDS struct {
	bounds utils.TerminalCellArea
}

type message_SET_CURSOR_POS struct {
	pos DocumentCoordinate
}