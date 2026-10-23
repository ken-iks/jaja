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

func (t *TextContent) Rows(startRow, maxRows int) iter.Seq[TextRow] {
	return func(yield func(TextRow) bool) {
		currOffset := 0
		counter := 0
		// we use splitafter to keep the delimeter at the end of 
		// each row
		for i, row := range bytes.SplitAfter(t.raw, []byte("\n")) {
			if counter > maxRows {
				return
			}
			if i >= startRow {
				if !yield(TextRow{ row, currOffset }) {
					return
				}
			}
			currOffset += len(row)
			counter++
		}
	}
}

func (t *TextRow) Chars(startOffset int, maxRowSize int) iter.Seq[TextChar] {
	return func(yield func(TextChar) bool) {
		// iterating over terminal chars is useful since what we render
		// to the screen is not going to be the same bytes that are written
		// to disk 
		sizeCounter := 0
		g := uniseg.NewGraphemes(string(t.raw))
		for g.Next() {
			startOffsetIntoRow, endOffsetIntoRow := g.Positions()
			sizeCounter += (endOffsetIntoRow - startOffsetIntoRow)
			if sizeCounter > maxRowSize {
				return
			}
			if !yield(TextChar{ g.Str(), t.offset + startOffsetIntoRow }) {
				return
			}
		}
	}
}