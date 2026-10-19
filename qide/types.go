package qide

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/rivo/uniseg"
)

type CursorPos struct {
	lineNumber int
	// a 'grapheme' cluster is a logical character as
	// perceived on the screen by the user, which could
	// represent a varying number of bytes in our text
	graphemeOffsetIntoLine int
}

type QuickIDE struct {
	directoryName string
	fileName      string
	editor        []EditorLine
	lineCount     int
	cursorPos     CursorPos
	// execCmd is the that will execute the code
	execCmd           *exec.Cmd
	lastProgramOutput []byte
}

type EditorLine struct {
	charBuffer   []byte
	indentBuffer []byte
}

func EMPTY_LINE() EditorLine {
	return EditorLine{indentBuffer: []byte{}, charBuffer: []byte{}}
}

func (qi *QuickIDE) NewLine(fromLine *int) error {
	var lastLine EditorLine
	var fromLineInt int
	if fromLine == nil {
		lastLine = qi.editor[qi.lineCount-1]
		fromLineInt = qi.lineCount
	} else {
		fromLineInt = *fromLine // can deref
		if fromLineInt > qi.lineCount {
			return errors.New("illegal new line operation")
		}
		lastLine = qi.editor[fromLineInt-1]
	}
	// use the same indent as whatever the line before it was
	// TODO: if I start with comment would be nice for comment to follow
	// onto newline like zed does
	qi.editor = slices.Insert(qi.editor, fromLineInt, EditorLine{
		indentBuffer: lastLine.indentBuffer, charBuffer: []byte{},
	})
	qi.lineCount++
	return nil
}

func (qi *QuickIDE) WriteChar(char string) error {
	return qi.writeOrRemoveChar(&char)
}

func (qi *QuickIDE) RemoveChar() error {
	return qi.writeOrRemoveChar(nil)
}

// if char is nil, will delete the char to the left of the cursor,
// if not, will write the char at the cursor pos
func (qi *QuickIDE) writeOrRemoveChar(char *string) error {
	lineBuffer := qi.editor[qi.cursorPos.lineNumber].charBuffer
	g := uniseg.NewGraphemes(string(lineBuffer))
	var counter, targetStartPos, targetEndPos int
	var found bool
	for g.Next() {
		if (char != nil && counter == qi.cursorPos.graphemeOffsetIntoLine) ||
			(char == nil && counter == qi.cursorPos.graphemeOffsetIntoLine-1) {
			targetStartPos, targetEndPos = g.Positions()
			found = true
			break
		}
		counter++
	}
	if !found {
		return errors.New("could not locate start pos")
	}
	if char != nil {
		qi.editor[qi.cursorPos.lineNumber].charBuffer = slices.Insert(
			lineBuffer, targetStartPos, []byte(*char)...,
		)
		qi.cursorPos.graphemeOffsetIntoLine++
		return nil
	}
	qi.editor[qi.cursorPos.lineNumber].charBuffer = slices.Delete(
		lineBuffer, targetStartPos, targetEndPos+1,
	)
	qi.cursorPos.graphemeOffsetIntoLine--
	return nil
}

func (qi *QuickIDE) RunCode() error {
	out, err := qi.runCommand(qi.execCmd, true)
	if err != nil {
		slog.Error("error running code", "error", err)
		return err
	}
	qi.lastProgramOutput = out
	return nil
}

func (qi *QuickIDE) GetLastProgramOutput() (string, error) {
	if qi.lastProgramOutput != nil {
		return string(qi.lastProgramOutput), nil
	}
	return "", errors.New("no last program output")
}

func (qi *QuickIDE) runCommand(
	command *exec.Cmd,
	withOutput bool,
) ([]byte, error) {
	command.Dir = qi.directoryName
	if !withOutput {
		return nil, command.Run()
	}
	out, err := command.Output()
	qi.lastProgramOutput = out
	return out, err
}

// persist the lines written to the in memory buffer. remeber to
// call persist before run!
func (qi *QuickIDE) Persist() error {
	var retStr strings.Builder
	for _, editorLine := range qi.editor {
		retStr.Write(editorLine.indentBuffer)
		retStr.Write(editorLine.charBuffer)
		retStr.WriteString("\n")
	}
	err := os.WriteFile(
		fmt.Sprintf("%s/%s", qi.directoryName, qi.fileName),
		[]byte(retStr.String()),
		0644,
	)
	if err != nil {
		slog.Error("error writing content to file", "error", err)
		return err
	}
	return nil
}

// TODO: implement cursor movement

func (qi *QuickIDE) Teardown() error {
	return os.RemoveAll(qi.directoryName)
}
