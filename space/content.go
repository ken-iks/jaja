package space

import (
	"bytes"
	"errors"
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
	offsetIntoLine int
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

// Non-optimized iterators for the text content. For the optimized iterators
// see lookup.go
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
			currOffset += len(row) + len("\n")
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
			if !yield(TextChar{ g.Str(), t.offset + startOffsetIntoRow, startOffsetIntoRow }) {
				return
			}
		}
	}
}

func (t *TextContent) GetPrevChar(rowNum, rowOffset int) (*TextChar, error) {
	row, found := t.getRow(rowNum)
	if !found {
		return nil, errors.New("could not locate row")
	}
	char, found := row.getPrevChar(rowOffset)
	if !found {
		return nil, errors.New("could not locate character on row")
	}
	return &char, nil
}
func (t *TextContent) GetNextChar(rowNum, rowOffset int) (*TextChar, error) {
	row, found := t.getRow(rowNum)
	if !found {
		return nil, errors.New("could not locate row")
	}
	char, found := row.getNextChar(rowOffset)
	if !found {
		return nil, errors.New("could not locate character on row")
	}
	return &char, nil
}

func (t *TextContent) getRow(rowNum int) (TextRow, bool) {
	for i, r := range t.Rows(0, rowNum) {
		if i == rowNum {
			return r, true
		}
	}
	return TextRow{}, false
}

func (t *TextRow) getNextChar(startOffset int) (TextChar, bool) {
	g := uniseg.NewGraphemes(string(t.raw))
	for g.Next() {
		offsetIntoRow, _ := g.Positions()
		if offsetIntoRow >= startOffset {
			return TextChar{ g.Str(), t.offset + offsetIntoRow, offsetIntoRow }, true
		}
	}
	return TextChar{}, false
}

func (t *TextRow) getPrevChar(startOffset int) (TextChar, bool) {
	g := uniseg.NewGraphemes(string(t.raw))
	prev := TextChar{}
	for g.Next() {
		offsetIntoRow, _ := g.Positions()
		if offsetIntoRow < startOffset {
			prev = TextChar{ g.Str(), t.offset + offsetIntoRow, offsetIntoRow }
		}
	}
	return prev, prev != TextChar{}
}