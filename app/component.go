package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/ken-iks/jaja/utils"
)

/**
 * The AppComponent is an interface for a pointer to a component in
 * the application. This means that in our model, updates occur on
 * the component itself - so components must take pointer recievers
 * for the update method, instead of value recievers
 *
 * Example:
 * func (e *ExampleComponent) Update() to update the ExampleComponent
 * that implements the AppComponent interface.
 *
 * This allows us to ignore the Model copy that gets returned from an
 * Update that is called on a component (since it owns its own state)
 */
type AppComponent interface {
	Model() tea.Model
	Bounds() utils.TerminalCellArea
}

// TODO: think of better solution for the focusIdx...
// thoughts are around who owns the view.Mouse and view.Cursor
func Render(components []AppComponent, focusIdx int) tea.View {
	if len(components) == 0 {
		return tea.NewView("")
	}
	layers := []*lipgloss.Layer{}
	view := tea.View{}
	for i, c := range components {
		componentView := c.Model().View()
		if i == focusIdx {
			view.OnMouse = componentView.OnMouse
			view.Cursor = componentView.Cursor
		}
		// NOTE: the convention is for every component to render their own
		// absolute coordinates. So a parent ALWAYS renders its children
		// at zero zero. BIG TRUST :)
		layers = append(layers, lipgloss.NewLayer(componentView.Content).
			X(0).Y(0))
	}
	compositor := lipgloss.NewCompositor(layers...)
	view.Content = compositor.Render()
	return view
}