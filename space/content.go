package space

import (
	"bytes"
	"iter"

	"github.com/rivo/uniseg"
)

type TextContent struct {
	lineCount int
	longestLine int // size (in bytes) of longest line
	raw []byte
}

type TextRow struct {
	raw []byte
	offset int
}

type TextChar struct {
	raw string
	offset int
}

func NewTextContent(content []byte) TextContent {
	longest := 0
	counter := 0
	for row := range bytes.SplitSeq(content, []byte("\n")) {
		longest = max(longest, len(row))
		counter++
	}
	return TextContent{ counter, longest, content  }
}

func (t *TextContent) Rows(startRow, maxRows int) iter.Seq2[int, TextRow] {
	return func(yield func(int, TextRow) bool) {
		currOffset := 0
		counter := 0
		// NOTE: we purposely drop the new line from each of our lines
		// because we let the renderer own when it wants to put new lines
		// per render cycle
		for i, row := range bytes.Split(t.raw, []byte("\n")) {
			if counter > maxRows {
				return
			}
			if i >= startRow {
				counter++
				if !yield(i, TextRow{ row, currOffset }) {
					return
				}
			}
			currOffset += len(row)
		}
	}
}

func (t *TextRow) Chars(startOffset int, maxCellCountPerRow int) iter.Seq[TextChar] {
	return func(yield func(TextChar) bool) {
		// iterating over terminal chars is useful since what we render
		// to the screen is not going to be the same bytes that are written
		// to disk 
		cellCount := 0
		g := uniseg.NewGraphemes(string(t.raw))
		for g.Next() {
			startOffsetIntoRow, _ := g.Positions()
			cellCount += g.Width()
			if cellCount > maxCellCountPerRow {
				return
			}
			if !yield(TextChar{ g.Str(), t.offset + startOffsetIntoRow }) {
				return
			}
		}
	}
}