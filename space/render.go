package space

import (
	"fmt"
	"math"

	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/google/btree"
)

// the renderHandler is the core render walker that renders the screen state
// every tick and updates our lookup table accrodingly
func (t *TextSpace) renderHandler() string {
	lookupTreeRows := btree.NewG[TerminalRow](32, func(a, b TerminalRow) bool { return a.pos < b.pos })
	terminalLookupTable := TerminalScreenLookup{ rows: lookupTreeRows }
	
	var renderTarget strings.Builder

	// This is the vertical offset in terms of the terminal cells
	currVerticalOffset := t.bounds.TopLeft.Y
	
	for i, row := range t.content.Rows(t.viewWindow.startLine, t.bounds.SizeY) {
		// this is horizontal offset in terms of terminal cells
		currHorizontalOffset := t.bounds.TopLeft.X
		lookupTreeRowChars := btree.NewG[TerminalChar](32, func(a, b TerminalChar) bool { return a.pos < b.pos })
		// add greyed line number that takes up at most 5 cells
		lineNum := fmt.Sprintf("%d", i+1)
		paddedLineNum := withRightPad(lineNum, lineNumWidth)
		// recall that you can nest stylings in the case where its not
		// different color configs
		coloredLineNum := withColor(paddedLineNum, lipgloss.Blue) // TODO: if cursor is on row make the num white
		renderTarget.WriteString(coloredLineNum)
		// This is the horizontal offset in terms of the terminal cells
		currHorizontalOffset += ansi.StringWidth(coloredLineNum)
		charCount := 0
		for char := range row.Chars(t.viewWindow.startOffsetIntoLine, t.textWidth()) {
			toWrite := char.raw
			documentPosition := DocumentCoordinate{ LineNum: row.offset, GraphemeIdx: charCount, GlobalOffset: char.offset }
			lookupTreeRowChars.ReplaceOrInsert(TerminalChar{ char: toWrite, pos: currHorizontalOffset, docPos: &documentPosition })
			if t.activeDrag != nil && t.isInsideDragRange(currHorizontalOffset, currVerticalOffset) {
				toWrite = withHighlight(toWrite, *t.cursorColor)
			}
			renderTarget.WriteString(toWrite)
			// NOTE: we directly recompute the number of terminal cells the string takes up
			// because we may have added extra length to it with any extra styling we add for
			// render
			currHorizontalOffset += ansi.StringWidth(toWrite)
			charCount++
		}
		documentPosition := DocumentCoordinate{ LineNum: row.offset, GraphemeIdx: 0 }
		lookupTreeRows.ReplaceOrInsert(TerminalRow{ chars: lookupTreeRowChars, pos: currVerticalOffset, size: charCount, docPos: &documentPosition })
		renderTarget.WriteString("\n") // renderer owns new line rendering so it can handle sizing
		currVerticalOffset ++
	}
	renderTargetStr := t.withFileTitle(t.baseStyle.Render(renderTarget.String()), "ken.txt")
	t.terminalLookupTable = &terminalLookupTable
	return t.withScrollBars(renderTargetStr)
}

// Adds the file title overlayed on top of the top border
func (t *TextSpace) withFileTitle(target, fname string) string {
	//padding is 2 TODO: centralize that somewhere
	borderTitleY := t.bounds.TopLeft.Y - 3
	borderCenterX := (t.bounds.TopLeft.X + t.bounds.SizeX) / 2
	// have to shift the title back by half its size so we get
	// valid centered text (layers X/Y sets the top left corner)
	borderTitleX := borderCenterX - (len(fname) / 2)
	titleStyle := lipgloss.NewStyle().Background(lipgloss.White).Foreground(lipgloss.Black)
	// NOTE: between layers the nested color bug doesnt exist - but be cautious
	// not to carelessly do this kind of pattern within a given layer
	titleLayer := lipgloss.NewLayer(titleStyle.Render(fname)).X(borderTitleX).Y(borderTitleY).Z(1)
	baseLayer := lipgloss.NewLayer(target)
	return lipgloss.NewCompositor(baseLayer, titleLayer).Render()
}

func (t *TextSpace) withScrollBars(target string) string {
	// TODO: add cleanup for all the float 64 computation stuff
	baseLayer := lipgloss.NewLayer(target)
	horizontalBarY := t.bounds.TopLeft.Y + t.bounds.SizeY + 3
	trackWidth := t.textWidth()
	horizontalBarSize := max(1, int(math.Floor(min(1.0, float64(trackWidth) / float64(t.content.longestLine)) * float64(trackWidth))))
	scrollProgress := 0.0
	if maxScroll := t.maxHorizontalScroll(); maxScroll > 0 {
		scrollProgress = float64(t.viewWindow.startOffsetIntoLine) / float64(maxScroll)
	}
	horizontalBarX := int(math.Round(scrollProgress * float64(trackWidth - horizontalBarSize))) + t.bounds.TopLeft.X + lineNumWidth
	horizontalBar := withHighlight(strings.Repeat(".", horizontalBarSize), lipgloss.White)
	horizontalBarLayer := lipgloss.NewLayer(horizontalBar).X(horizontalBarX).Y(horizontalBarY).Z(1)
	
	verticalBarX := t.bounds.TopLeft.X + t.bounds.SizeX + 9
	verticalBarY := int(math.Floor(((float64(t.viewWindow.startLine) / float64(t.content.lineCount))) *  float64(t.bounds.SizeY))) + t.bounds.TopLeft.Y
	verticalBarSize := min(1.0, float64(t.bounds.SizeY) / float64(t.content.lineCount)) * float64(t.bounds.SizeY)
	verticalBar := withHighlight(strings.Repeat(".\n", int(math.Floor(verticalBarSize))), lipgloss.White)
	verticalBarLayer := lipgloss.NewLayer(verticalBar).X(verticalBarX).Y(verticalBarY).Z(1)

	return lipgloss.NewCompositor(baseLayer, horizontalBarLayer, verticalBarLayer).Render()
}