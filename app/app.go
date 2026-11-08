package app

import (
	"image/color"

	tea "charm.land/bubbletea/v2"
	"github.com/ken-iks/jaja/files"
	"github.com/ken-iks/jaja/space"
	"github.com/ken-iks/jaja/utils"
)

type App struct {
	TerminalBounds *utils.TerminalCellArea
	CursorColor color.Color
	CurrRoute PageRoute
	Children []AppComponent
}

func (a *App) Init() tea.Cmd { return func() tea.Msg { return message_INIT_SPACE{} } }

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch s := msg.String(); s {
				case utils.WithModifiers([]utils.KeyModifier{utils.KM_CTRL}, 'c'):
					return a, tea.Quit
			}
		case message_REROUT:
			a.route(msg.route)
			return a, nil
		case message_INIT_SPACE:
			if !a.getIsSessionReady() {
				// in the odd case that we hit an Update without having
				// set our space bounds, directly request it from the
				// framework. This case should likely not be hit
				return a, tea.Batch(tea.RequestCursorColor, tea.RequestWindowSize)
			}
			return a, nil
		case tea.CursorColorMsg:
			a.CursorColor = msg.Color
			return a, nil
		case tea.WindowSizeMsg:
			a.TerminalBounds = &utils.TerminalCellArea{
				TopLeft: utils.TerminalCell{ X: 0, Y: 0 },
				SizeX: msg.Width,
				SizeY: msg.Height,
			}
			for _, child := range a.Children {
				// let the children know the window size changed
				child.Model().Update(msg)
			}
			return a, nil
	}
	return a, nil
}

func (a *App) View() tea.View {
	if !a.getIsSessionReady() { return tea.NewView("") }

	view := tea.NewView(Render(a.Children))
	view.AltScreen = true
	view.MouseMode = tea.MouseModeAllMotion
	
	return view
}

func (a *App) route(r PageRoute) {
	if !a.getIsSessionReady() { panic("ahhh") }
	a.CurrRoute = r
	switch a.CurrRoute {
		case FilePicker:
			fp := files.NewFilePicker(*a.TerminalBounds)
			a.Children = []AppComponent{fp}
		case DocumentEditor:
			de := space.NewTextSpace(*a.TerminalBounds, a.CursorColor)
			a.Children = []AppComponent{de}
	}
}

func (a *App) getIsSessionReady() bool {
	return a.TerminalBounds != nil && a.CursorColor != nil
}

func (a *App) getAreComponentsReady() bool {
	return len(a.Children) > 0
}

func NewApp(startPage PageRoute) *App {
	return &App{
		CurrRoute: startPage,
	}
}
