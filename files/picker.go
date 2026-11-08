package files

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/ken-iks/jaja/icons"
	"github.com/ken-iks/jaja/utils"
)

/**
 * The FilePicker is a
 */
type FilePicker struct {
	currDirPathAbsolute string
	// TODO: think about how you handle selecting a file in the picker
	bounds utils.TerminalCellArea
	// clickable positions on the FilePicker are the terminal
	// coordinates x,y (serialized as string) for which the
	// the buttons onClick() method applies
	clickablePositions map[string]Button
}

type FileOrDirectory int
const (
	File FileOrDirectory = iota
	Directory
)

type PickerEntry struct {
	name string
	fileType FileOrDirectory
}

func listDirectoryFiles(absolutePath string) ([]PickerEntry, error) {
	dir, err := os.ReadDir(absolutePath) 
	if err != nil {
		return nil, err
	}
	ret := []PickerEntry{}
	for _, entry := range dir {
		var fileType FileOrDirectory
		if entry.IsDir() { fileType = Directory } else { fileType =  File } 
		ret = append(ret, PickerEntry{ name: entry.Name(), fileType: fileType })
	}
	return ret, nil
}

func getSerialized(posX, posY int) string {
	return fmt.Sprintf("%d%d", posX, posY)
}

func NewFilePicker(bounds utils.TerminalCellArea) *FilePicker {
	return &FilePicker{ currDirPathAbsolute: "/", bounds: bounds }
}

func (p *FilePicker) Init() tea.Cmd {
	return nil
}

func (p *FilePicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
		case tea.MouseClickMsg:
			mouse := msg.Mouse()
			serializedPos := fmt.Sprintf("%d%d", mouse.X, mouse.Y)
			button, found := p.clickablePositions[serializedPos]
			if found {
				return p, button.onClick()
			}
		case message_SETWD:
			p.currDirPathAbsolute = msg.dirNameAbsolute
			return p, nil
	}
	return p, nil
}

func (p *FilePicker) View() tea.View {
	clickables := map[string]Button{}
	entries, err := listDirectoryFiles(p.currDirPathAbsolute)
	if err != nil {
		// print in the middle of the space that unable to list directory files
		// maybe there is a permissions issue - either way check directory exists
		// or something like that
	}
	var retString strings.Builder

	currHorizontalOffset, currVerticalOffset := p.bounds.TopLeft.X, p.bounds.TopLeft.Y

	// write header on top line of the bounds
	backButtonWidth := p.bounds.SizeX / 10
	backDirectoryPath := filepath.Dir(p.currDirPathAbsolute)
	for i := currHorizontalOffset; i < currHorizontalOffset + backButtonWidth; i++ {
		// if i click anywhere over the back button it should send me back to the prev directory
		// this even works with '/' since filepath.Dir will just return itself
		clickables[getSerialized(i, currVerticalOffset)] = OpenDirectory{ path: backDirectoryPath }
	}
	
	backButton := utils.WithBorder(utils.WithCentralPlacing(icons.BACK_ARROW_BASIC, backButtonWidth, 1))
	titleHeaderWidth := p.bounds.SizeX - backButtonWidth
	titleHeader := utils.AsHeaderText(p.currDirPathAbsolute, titleHeaderWidth)

	header := lipgloss.JoinHorizontal(lipgloss.Bottom, backButton, titleHeader)
	
	retString.WriteString(header)
	retString.WriteString("\n")

	currVerticalOffset++

	// we will have a 2 cell margin around the rest of our space
	yStart, yEnd := currVerticalOffset + 2, p.bounds.TopLeft.Y + p.bounds.SizeY - 2
	xStart, xEnd := currHorizontalOffset + 2, p.bounds.TopLeft.X + p.bounds.SizeX - 2

	positions := GetGridPositions(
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
		nextPath := filepath.Join(p.currDirPathAbsolute, curr.name)
		var button Button
		switch curr.fileType {
			case File:
				button = OpenFile{ path: nextPath }
			case Directory:
				button = OpenDirectory{ path: nextPath }
			default:
				// TODO: handle this errror
		}
		gridPos := positions[i]
		// allow for button to be clicked
		clicks := MakeGridClickable(gridPos, button)
		maps.Copy(clickables, clicks)

		// place button directly at position
		buttonString := utils.WithBorder(utils.WithCentralPlacing(curr.name, gridPos.SizeX, gridPos.SizeY))
		buttonStringLayer := lipgloss.NewLayer(buttonString).X(gridPos.TopLeft.X).Y(gridPos.TopLeft.Y)
		buttonLayers = append(buttonLayers, buttonStringLayer)
	}
	compositor := lipgloss.NewCompositor(buttonLayers...)
	retString.WriteString(utils.WithBorder(compositor.Render()))
	view := tea.NewView(retString.String())
	view.AltScreen = true
	// view.MouseMode = tea.MouseModeAllMotion
	return view
}

// messages:
type message_SETWD struct{
	dirNameAbsolute string
}

type message_SETWF struct{
	fNameAbsolute string
}

// COMPONENT DEFINITION:
func (p *FilePicker) Model() tea.Model {
	return p
}

func (p *FilePicker) Bounds() utils.TerminalCellArea {
	return p.bounds
}
