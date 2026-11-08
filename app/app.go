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
	Children []AppComponent
	// ready gets set to true the first time that
	// all of the global variables are set. The first
	// time this gets flipped to true, we are able to
	// initialize the app children
	ready bool
}

func (a *App) Init() tea.Cmd { return func() tea.Msg { return message_INIT_SPACE{} } }

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch s := msg.String(); s {
				case utils.WithModifiers([]utils.KeyModifier{utils.KM_CTRL}, 'c'):
					return a, tea.Quit
				default:
					return a, a.updateChildren(msg)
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

	view := Render(a.Children, 0)
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion
	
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
	a.Children = []AppComponent{NewPage(r, PageRouteOpts{*a.TerminalBounds, a.CursorColor})}
}

func (a *App) getIsSessionReady() bool {
	return a.TerminalBounds != nil && a.CursorColor != nil
}

func (a *App) updateChildren(msg tea.Msg) tea.Cmd {
	cmds := []tea.Cmd{}
	for _, child := range a.Children {
		_, nextCmd := child.Model().Update(msg)
		cmds = append(cmds, nextCmd)
	}
	return tea.Batch(cmds...)
}
 
func NewApp(startPage PageRoute) *App {
	return &App{
		CurrRoute: startPage,
	}
}
