package app

// initialize the space given its starting conditions
type message_INIT_SPACE struct {}

// re route the app to a new page
type message_REROUT struct {
	route PageRoute
}