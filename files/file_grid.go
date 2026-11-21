package files

import (
	"maps"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/ken-iks/jaja/utils"
)

type FileGrid struct {
	bounds utils.TerminalCellArea
	// clickable positions on the FilePicker are the terminal
	// coordinates x,y (serialized as string) for which the
	// the buttons onClick() method applies
	clickablePositions map[utils.TerminalCell]Button
	directoryFiles []PickerEntry
}

func NewFileGridComponent(bounds utils.TerminalCellArea, dirFiles []PickerEntry,
) *utils.ComponentInteriorNode {
	state := &FileGrid{ bounds: bounds, directoryFiles: dirFiles, clickablePositions: make(map[utils.TerminalCell]Button) }
	return &utils.ComponentInteriorNode{
		Bounds: bounds,
		Children: []utils.ComponentNode{
			&utils.ComponentLeafNode{
				Draw: func() []*lipgloss.Layer { return state.Draw() },
			},
		},
		Update: func(m tea.Msg) []tea.Cmd { return state.Update(m) },
	}
}

func (g *FileGrid) Update(msg tea.Msg) []tea.Cmd {
	switch msg := msg.(type) {
		case tea.MouseClickMsg:
			mouse := msg.Mouse()
			button, found := g.clickablePositions[utils.TerminalCell{ X: mouse.X, Y: mouse.Y }]
			if found {
				return []tea.Cmd { button.onClick() }
			}
		case message_SETPICKERFILES:
			g.directoryFiles = msg.files
			return nil
	}
	return nil
}

func (g *FileGrid) Draw() []*lipgloss.Layer {
	currHorizontalOffset, currVerticalOffset := g.bounds.TopLeft.X, g.bounds.TopLeft.Y
	entries := g.directoryFiles

	// we will have a 2 cell margin around the rest of our space
	yStart, yEnd := currVerticalOffset + 2, g.bounds.TopLeft.Y + g.bounds.SizeY - 2
	xStart, xEnd := currHorizontalOffset + 2, g.bounds.TopLeft.X + g.bounds.SizeX - 2

	positions := getGridPositions(
		utils.TerminalCellArea{ 
			TopLeft: utils.TerminalCell{ X: xStart, Y: yStart }, 
			SizeX: (xEnd - xStart),
			SizeY: (yEnd - yStart),
		 },
		len(entries),
		1,
	)
	buttonLayers := []*lipgloss.Layer{}
	for i, curr := range entries {
		var button Button
		switch curr.fileType {
			case File:
				button = OpenFile{ name: curr.name }
			case Directory:
				button = OpenDirectory{ name: curr.name }
			default:
				panic("should never reach this case")
		}
		gridPos := positions[i]
		// allow for button to be clicked
		clicks := makeGridClickable(gridPos, button)
		maps.Copy(g.clickablePositions, clicks)

		// place button directly at position
		buttonString := utils.WithBorder(utils.WithCentralPlacing(curr.name, gridPos.SizeX, gridPos.SizeY))
		buttonStringLayer := lipgloss.NewLayer(buttonString).X(gridPos.TopLeft.X).Y(gridPos.TopLeft.Y)
		buttonLayers = append(buttonLayers, buttonStringLayer)
	}
	return buttonLayers
}

