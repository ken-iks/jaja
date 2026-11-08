package app

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/ken-iks/jaja/utils"
)

type PageRoute int
const (
 	FilePicker PageRoute = iota
	DocumentEditor
)

type AppComponent interface {
	Model() tea.Model
	Bounds() utils.TerminalCellArea
}

func GetComponentLayer(c AppComponent) *lipgloss.Layer {
	view := c.Model().View()
	pos := c.Bounds().TopLeft
	return lipgloss.NewLayer(view.Content).X(pos.X).Y(pos.Y)
}

func Render(components []AppComponent) string {
	if len(components) == 0 {
		return ""
	}
	layers := []*lipgloss.Layer{}
	for _, c := range components {
		layers = append(layers, GetComponentLayer(c))
	}
	compositor := lipgloss.NewCompositor(layers...)
	return compositor.Render()
}