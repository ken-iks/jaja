package files

import (
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/ken-iks/jaja/utils"
)


type FilePicker struct {
	currDirPathAbsolute string
	bounds utils.TerminalCellArea
	// TODO: think about how you handle selecting a file in the picker
}

func NewFilePickerComponent(bounds utils.TerminalCellArea) *utils.ComponentInteriorNode {
	files, err := listDirectoryFiles("/")
	if err != nil {
		// TODO - figure out error messaging framework
		// but at least dont set the directory to it
		panic("errrrr")
	}
	state := &FilePicker{ currDirPathAbsolute: "/", bounds: bounds }
	headerBounds := utils.TerminalCellArea{ 
		TopLeft: bounds.TopLeft, SizeX: bounds.SizeX, SizeY: 1,
	}
	gridBounds := utils.TerminalCellArea { 
		TopLeft: utils.TerminalCell{ X: bounds.SizeX, Y: bounds.SizeY - 1 }, 
		SizeX: bounds.SizeX, SizeY: bounds.SizeY - 1,
	}
	childComponents := []utils.ComponentNode{
		NewFileGridComponent(gridBounds, files),
		NewFilePickerHeaderComponent(headerBounds, "/"),
	}
	return &utils.ComponentInteriorNode{
		Bounds: bounds,
		Children: childComponents,
		Update: func(m tea.Msg) []tea.Cmd { return state.Update(m, childComponents) },
	}
}

/**
 * The file picker also includes its children in the Update call so it can
 * update them synchronously when needed
 */
func (p *FilePicker) Update(msg tea.Msg, children []utils.ComponentNode) []tea.Cmd {
	switch msg := msg.(type) {
		case message_SETWD:
			newPath := filepath.Join(p.currDirPathAbsolute, msg.dirNameRelative)
			return p.setDirectoryFiles(newPath, children)
		case message_SETWDTOPARENT:
			newPath := filepath.Dir(p.currDirPathAbsolute)
			return p.setDirectoryFiles(newPath, children)
		default:
			return nil
	}
}

/**
 * sets the directory file to path and propagates that update to the provided children
 */
func (p *FilePicker) setDirectoryFiles(path string, children []utils.ComponentNode) []tea.Cmd {
	files, err := listDirectoryFiles(path)
	if err != nil {
		// TODO - figure out error messaging framework
		// but at least dont set the directory to it
		panic("errrrr")
	}
	p.currDirPathAbsolute = path
	cmds := []tea.Cmd{}
	for _, child := range children {
		// update the children synchronously so we beat the next call
		cmds = append(cmds, 
			utils.PropagateUpdate(child, message_SETPICKERFILES{ files: files })...
		)
		cmds = append(cmds,
			utils.PropagateUpdate(child, message_SETPICKERHEADER{ title: p.currDirPathAbsolute })...
		)
	}
	return cmds
}

