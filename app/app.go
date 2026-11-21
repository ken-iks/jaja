package app

import (
	"image/color"

	tea "charm.land/bubbletea/v2"
	"github.com/ken-iks/jaja/utils"
)

type App struct {
	TerminalBounds *utils.TerminalCellArea
	CursorColor color.Color
	CurrRoute PageRoute
	Descendents []utils.ComponentNode
	TextFocus utils.Writeable
	// ready gets set to true the first time that
	// all of the global variables are set. The first
	// time this gets flipped to true, we are able to
	// initialize the app children
	ready bool
}

func (a *App) Init() tea.Cmd { return func() tea.Msg { return message_INIT_SPACE{} } }

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case tea.KeyMsg:
			switch s := msg.String(); s {
				case utils.WithModifiers([]utils.KeyModifier{utils.KM_CTRL}, 'c'):
					return a, tea.Quit
				default:
					if a.TextFocus != nil {
						return a, a.TextFocus.SendMessage(msg)
					}
					return a, nil
			}
		case message_REROUT:
			a.route(msg.route)
			return a, nil
		case message_INIT_SPACE:
			if !a.getIsSessionReady() {
				// the session is usually not quite ready to rock when we recieve the
				// space initializer message. We have to wait until we collect all of
				// the global variables, and then the first of the initializer messages
				// for which we have finally recieved all of our variables, we then
				// set ready to true and initialize our child components of the current
				// route
				return a, tea.Batch(tea.RequestCursorColor, tea.RequestWindowSize)
			}
			// in the instance that the app was already ready at the point of
			// this message, we can just directly route
			if !a.ready {
				a.ready = true
				a.route(a.CurrRoute)
			}
			return a, nil
		case tea.CursorColorMsg:
			a.CursorColor = msg.Color
			a.maybeRoute()
			return a, nil
		case tea.WindowSizeMsg:
			terminalBounds := utils.TerminalCellArea{
				TopLeft: utils.TerminalCell{ X: 0, Y: 0 },
				SizeX: msg.Width,
				SizeY: msg.Height,
			}
			resizeMessage := utils.MESSAGE_RESIZE_BOUNDS{ Bounds: terminalBounds }
			a.TerminalBounds = &terminalBounds
			// let the children know the window size changed
			nextCmd := a.updateChildren(resizeMessage)
			a.maybeRoute()
			return a, nextCmd
		default:
			// in the default case, we just forward the message to any children
			// just in case there is anything they need to know
			return a, a.updateChildren(msg)
	}
}

func (a *App) View() tea.View {
	if !a.getIsSessionReady() { return tea.NewView("") }

	view := utils.RenderApp(a)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion

	if a.TextFocus != nil {
		cursor := a.TextFocus.CursorPos()
		if cursor != nil {
			view.Cursor = tea.NewCursor(cursor.X, cursor.Y)
		}
	}

	// NOTE: it may seem a little unintuitive that OnMouse is set on the View. Bubbletea's reasoning
	// for this is basically for things to stay in line with the Elm architecture, where Render is a pure
	// function of state and therefore messages only travel in one direction
	// 
	// Technically, since Update runs before View, any mouse event handled in Update might not be actually
	// accurately representing the current View of the world, since only View has that... hence the logic
	// 
	// Our decision is to have our GetLeaves method **NOT** be a pure computation. When the leaf nodes
	// compute their View, they also propagate state updates back up to their parent, like where components
	// are rendered on the screen. Then, each InternalNode implements its own MouseHandler - which recieves
	// messages and handles them, with up to date state since they are all up to date on the latest View.
	view.OnMouse = func(msg tea.MouseMsg) tea.Cmd {
		// since the children themselves are not actually bubble tea Model objects, we can just have their
		// update handler handle all messages received in one swoop instead of splitting out a separate
		// mouse handler... this is easier to reason about in my opion and isolates the weird rule to just
		// on App state
		a.TextFocus = utils.UpdateFocus(a, msg.Mouse().X, msg.Mouse().Y)
		return a.updateChildren(msg)
	}
	return view
}

// since we use a tea.Batch for our context variables initialization, any of
// them could be the message that deems us 'ready' to render our child components
// 
// maybeRoute will route to the child components if and only if this call will
// be the call that makes us 'ready' to start the app.
func (a *App) maybeRoute() {
	if !a.ready && a.getIsSessionReady() {
		a.ready = true
		a.route(a.CurrRoute)
	}
}

func (a *App) route(r PageRoute) {
	// we assume that child components are not ready to be routed to until the session
	// is 'ready' aka the app level context is set
	if !a.getIsSessionReady() { panic("routing before session is ready") }
	a.CurrRoute = r
	a.Descendents = []utils.ComponentNode{NewPage(r, PageRouteOpts{*a.TerminalBounds, a.CursorColor})}
}

func (a *App) getIsSessionReady() bool {
	return a.TerminalBounds != nil && a.CursorColor != nil
}

func (a *App) updateChildren(msg tea.Msg) tea.Cmd {
	cmds := []tea.Cmd{}
	for _, child :=  range a.Descendents {
		cmds = append(cmds, utils.PropagateUpdate(child, msg)...)
	}
	return tea.Batch(cmds...)
}

// These are just to satisfy the interface it need
func (a *App) Model() tea.Model { return a }
func (a *App) Children() []utils.ComponentNode { return a.Descendents }
 
func NewApp(startPage PageRoute) *App {
	return &App{
		CurrRoute: startPage,
	}
}
