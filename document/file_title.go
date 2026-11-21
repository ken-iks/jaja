package document

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/ken-iks/jaja/utils"
)

type FileTitle struct {
	Name string
	DocBounds utils.TerminalCellArea
}

func NewFileTitleComponent(fileName string, docBounds utils.TerminalCellArea,
) *utils.ComponentInteriorNode {
	state := &FileTitle{ Name: fileName, DocBounds: docBounds }
	bounds, _ := state.computeTitleCoords()
	return &utils.ComponentInteriorNode{
		Bounds: bounds,
		Children: []utils.ComponentNode{ 
			&utils.ComponentLeafNode{ Draw: func() []*lipgloss.Layer { return state.Draw() } }, 
		},
		Update: func(m tea.Msg) []tea.Cmd { return state.Update(m) },
	}
}

/**
 * returns a pair, the bounds occupied by the file header itslef, and then
 * the int X position where the first character of the title itself will be
 * rendered
 */
func (ft *FileTitle) computeTitleCoords() (utils.TerminalCellArea, int) {
	//padding is 2 TODO: centralize that somewhere
	borderTitleY := ft.DocBounds.TopLeft.Y - 3
	borderCenterX := (ft.DocBounds.TopLeft.X + ft.DocBounds.SizeX) / 2
	// have to shift the title back by half its size so we get
	// valid centered text (layers X/Y sets the top left corner)
	borderTitleX := borderCenterX - (len(ft.Name) / 2)

	return utils.TerminalCellArea{ 
		TopLeft: utils.TerminalCell{ X: ft.DocBounds.TopLeft.X, Y: borderTitleY }, 
		SizeX: ft.DocBounds.SizeX, SizeY: 1, 
	}, borderTitleX
}

func (ft *FileTitle) Draw() []*lipgloss.Layer {
	bounds, borderTitleX := ft.computeTitleCoords()
	titleStyle := lipgloss.NewStyle().Background(lipgloss.White).Foreground(lipgloss.Black)
	// NOTE: between layers the nested color bug doesnt exist - but be cautious
	// not to carelessly do this kind of pattern within a given layer
	titleLayer := lipgloss.NewLayer(titleStyle.Render(ft.Name)).X(borderTitleX).Y(bounds.TopLeft.Y).Z(1)
	return []*lipgloss.Layer{ titleLayer }
}

func (ft *FileTitle) Update(m tea.Msg) []tea.Cmd {
	return nil //TODO!
}