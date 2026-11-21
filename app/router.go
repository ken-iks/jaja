package app

import (
	"image/color"

	"github.com/ken-iks/jaja/files"
	"github.com/ken-iks/jaja/document"
	"github.com/ken-iks/jaja/utils"
)

type PageRoute int
const (
 	FilePicker PageRoute = iota
	DocumentEditor
)

type PageRouteOpts struct {
	bounds utils.TerminalCellArea
	cursorColor color.Color
}

func NewPage(r PageRoute, opts PageRouteOpts) utils.ComponentNode {
	switch r {
		case FilePicker:
			return files.NewFilePickerComponent(opts.bounds)
		case DocumentEditor:
			return document.NewTextDocumentComponent(opts.bounds, opts.cursorColor)
	}
	return nil
}

