package document

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/ken-iks/jaja/utils"
)

/**
 * The ScrollBar is the render layer for a parent Writeable document. In reality,
 * the scroll bar actually has no power on its own to do any scrolling, it just
 * shows the scroll progress that the viewport has relative to the actual underlying
 * content
 */
type ScrollBar struct {
	ViewportSize int
	ContentSize int
	ViewportOffset int
	Orientation ScollBarOrientation

	// The NonDominantOffset is the offset in the opposite orientation
	// to the scrollbars orientation
	// 
	// So for a vertical bar, this is the X offset, and for a horizontal
	// bar, this is the Y offset. Used for placement not dependent on the
	// bar size itself but controlled by the parent
	NonDominantOffset int
}

type ScollBarOrientation int

const (
	VERTICAL ScollBarOrientation = iota
	HORIZONTAL
)

func NewScrollBarComponent(bar ScrollBar) *utils.ComponentInteriorNode {
	return &utils.ComponentInteriorNode{
		Bounds: bar.computeBounds(),
		Children: []utils.ComponentNode{
			&utils.ComponentLeafNode{
				Draw: func() []*lipgloss.Layer { return bar.Draw() },
			},
		},
		Update: func(m tea.Msg) []tea.Cmd { return bar.Update(m) },
	}
}


func (s *ScrollBar) Update(msg tea.Msg) []tea.Cmd {
	switch msg := msg.(type) {
		case message_UPDATE_SCROLLBAR:
			if s.Orientation == msg.args.Orientation {
				// update args in place
				*s = msg.args
			}
	}
	return nil
}

func (s *ScrollBar) computeBounds() utils.TerminalCellArea {
	viewportRatio := float64(s.ViewportSize) / float64(s.ContentSize)
	if viewportRatio > 1 {
		viewportRatio = 0 // means we wont have a bar
	}
	barSize := int(viewportRatio * float64(s.ViewportSize))
	topLeft := utils.TerminalCell{}
	if s.Orientation == HORIZONTAL {
		topLeft.Y = s.NonDominantOffset
		topLeft.X = int(float64(s.ViewportOffset) * viewportRatio)
		return utils.TerminalCellArea{
			TopLeft: topLeft,
			SizeX: barSize,
			SizeY: 1,
		}
	} else {
		topLeft.X = s.NonDominantOffset
		topLeft.Y = int(float64(s.ViewportOffset) * viewportRatio)
		return utils.TerminalCellArea{
			TopLeft: topLeft,
			SizeX: 1,
			SizeY: barSize,
		}
	}
}

func (s *ScrollBar) Draw() []*lipgloss.Layer {
	viewportRatio := float64(s.ViewportSize) / float64(s.ContentSize)
	if viewportRatio > 1 {
		// if there is less content than viewport size, we dont render the
		// scrollbar yet
		return nil
	}
	scrollBarSize := int(viewportRatio * float64(s.ViewportSize))
	// this is the dominant offset - meaning the offset in whatever orientation the
	// bar is in. So its used for Y pos in a vertical bar, and X pos in a horizontal one
	scrollBarOffset := int(viewportRatio * float64(s.ViewportOffset))
	ret := []*lipgloss.Layer{}
	switch s.Orientation {
		case VERTICAL:
			verticalBar := utils.WithHighlight(strings.Repeat(".\n", scrollBarSize), lipgloss.White)
			verticalBarLayer := lipgloss.NewLayer(verticalBar).X(s.NonDominantOffset).Y(scrollBarOffset).Z(1)
			ret = append(ret, verticalBarLayer)
		case HORIZONTAL:
			horizontalBar := strings.Repeat("▀", int(scrollBarSize))
			horizontalBarLayer := lipgloss.NewLayer(horizontalBar).X(scrollBarOffset).Y(s.NonDominantOffset).Z(1)
			ret = append(ret, horizontalBarLayer)
		default:
			panic("should never hit this case")
	}
	return ret
}
