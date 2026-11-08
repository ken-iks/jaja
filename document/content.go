package document

import (
	"bytes"
	"errors"
	"iter"

	"github.com/rivo/uniseg"
	"github.com/ken-iks/jaja/utils"
)

type TextContent struct {
	lineCount int
	longestLineGraphemes int // number of graphemes in the longest line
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
		longest = max(longest, uniseg.GraphemeClusterCount(string(row)))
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

func (t *TextRow) Chars(startGrapheme int, maxCellCountPerRow int) iter.Seq[TextChar] {
	return func(yield func(TextChar) bool) {
		// iterating over terminal chars is useful since what we render
		// to the screen is not going to be the same bytes that are written
		// to disk 
		cellCount := 0
		idx := 0
		g := uniseg.NewGraphemes(string(t.raw))
		for g.Next() {
			if idx < startGrapheme {
				idx++
				continue
			}
			startOffsetIntoRow, _ := g.Positions()
			cellCount += utils.CellWidth(g.Str())
			if cellCount > maxCellCountPerRow {
				return
			}
			if !yield(TextChar{ g.Str(), t.offset + startOffsetIntoRow, startOffsetIntoRow }) {
				return
			}
			idx ++
		}
	}
}

func (t *TextContent) GetOffset(rowNum, graphemeIdx int) (int, error) {
	row, found := t.getRow(rowNum)
	if !found {
		return 0, errors.New("could not locate row")
	}
	if graphemeIdx == 0 {
		return row.offset, nil
	}
	g := uniseg.NewGraphemes(string(row.raw))
	count := 0
	for g.Next() {
		if count == graphemeIdx {
			offsetIntoRow, _ := g.Positions()
			return row.offset + offsetIntoRow, nil
		}
		count++
	}
	// if there is no char, that means I am inserting to the end of the line
	return row.offset + len(row.raw), nil
}

func (t *TextContent) GetChar(rowNum, graphemeIdx int) (*TextChar, error) {
	row, found := t.getRow(rowNum)
	if !found {
		return nil, errors.New("could not locate row")
	}
	g := uniseg.NewGraphemes(string(row.raw))
	idx := 0
	for g.Next() {
		offsetIntoRow, _ := g.Positions()
		if idx == graphemeIdx {
			return &TextChar{ g.Str(), row.offset + offsetIntoRow, offsetIntoRow }, nil
		}
		idx++
	}
	return nil, errors.New("could not locate that index position")
}


func (t *TextContent) LineLength(rowNum int) int {
	row, found := t.getRow(rowNum)
	if !found {
		return 0
	}
	return uniseg.GraphemeClusterCount(string(row.raw))
}

// returns the number of tab indents on the rowNum up to the graphemeIdx
func (t *TextContent) GetLineIndent(rowNum int, graphemeIdx int) int {
	row, found := t.getRow(rowNum)
	if !found {
		return 0
	}
	g := uniseg.NewGraphemes(string(row.raw))
	count := 0
	for g.Next() {
		if g.Str() != "\t" || count >= graphemeIdx {
			return count
		}
		count++
	}
	return count
}

func (t *TextContent) refreshMetadata() {
	*t = NewTextContent(t.raw)
}

func (t *TextContent) getRow(rowNum int) (TextRow, bool) {
	for i, r := range t.Rows(0, rowNum) {
		if i == rowNum {
			return r, true
		}
	}
	return TextRow{}, false
}
