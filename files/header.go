package files

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/ken-iks/jaja/icons"
	"github.com/ken-iks/jaja/utils"
)

type FilePickerHeader struct {
	bounds utils.TerminalCellArea
	title string // relative directory name
	// clickable positions on the FilePicker are the terminal
	// coordinates x,y (serialized as string) for which the
	// the buttons onClick() method applies
	clickablePositions map[utils.TerminalCell]Button
}


func NewFilePickerHeaderComponent(bounds utils.TerminalCellArea, title string,
) *utils.ComponentInteriorNode {
	state := &FilePickerHeader{ bounds: bounds, title: title, clickablePositions: make(map[utils.TerminalCell]Button) }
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

func (h *FilePickerHeader) Update(msg tea.Msg) []tea.Cmd {
	switch msg := msg.(type) {
		case tea.MouseClickMsg:
			mouse := msg.Mouse()
			button, found := h.clickablePositions[utils.TerminalCell{ X: mouse.X, Y: mouse.Y }]
			if found {
				return []tea.Cmd { button.onClick() }
			}
		case message_SETPICKERHEADER:
			h.title = msg.title
			return nil
	}
	return nil
}

func (h *FilePickerHeader) Draw() []*lipgloss.Layer {
	currHorizontalOffset, currVerticalOffset := h.bounds.TopLeft.X, h.bounds.TopLeft.Y
	// write header on top line of the bounds
	backButtonWidth := h.bounds.SizeX / 10
	for i := currHorizontalOffset; i < currHorizontalOffset + backButtonWidth; i++ {
		// if i click anywhere over the back button it should send me back to the prev directory
		// this even works with '/' since filepath.Dir will just return itself
		h.clickablePositions[utils.TerminalCell{X: i, Y: currVerticalOffset}] = PopDirectory{}
	}
	
	backButton := utils.WithCentralPlacing(icons.BACK_ARROW_BASIC, backButtonWidth, 1)

	titleHeaderWidth := h.bounds.SizeX - backButtonWidth
	titleHeader := utils.AsHeaderText(h.title, titleHeaderWidth)

	header := lipgloss.JoinHorizontal(lipgloss.Bottom, backButton, titleHeader)
	headerLayer := lipgloss.NewLayer(header).X(currHorizontalOffset).Y(currVerticalOffset)

	return []*lipgloss.Layer{ headerLayer }
}
