package space

// initialize the space given its starting conditions
type message_INIT_SPACE struct {}

type message_SET_CURSOR_POS struct {
	pos DocumentCoordinate
}