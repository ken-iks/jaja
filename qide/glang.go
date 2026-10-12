package qide

import (
	"log/slog"
	"os"
	"os/exec"

	"github.com/dustinkirkland/golang-petname"
)

func GolangQuickIDE() (*QuickIDE, error) {
	dirName := petname.Generate(2, "-")
	err := os.Mkdir(dirName, 0755)
	if err != nil {
		slog.Error("error creating directory", "error", err)
		return nil, err
	}
	env := QuickIDE{
		directoryName: dirName,
		fileName:      "main.go",
		editor: []EditorLine{
			{indentBuffer: []byte{}, charBuffer: []byte("package main")},
			EMPTY_LINE(),
			{indentBuffer: []byte{}, charBuffer: []byte("import \"fmt\"")},
			EMPTY_LINE(),
			{indentBuffer: []byte{}, charBuffer: []byte("func main() {")},
			{
				indentBuffer: []byte("	"),
				charBuffer:   []byte("fmt.Println(\"hello world\")"),
			},
			{indentBuffer: []byte{}, charBuffer: []byte("}")},
			EMPTY_LINE(),
		},
		lineCount:         8,
		cursorPos:         CursorPos{lineNumber: 8, graphemeOffsetIntoLine: 0},
		execCmd:           exec.Command("go", "run", "."),
		lastProgramOutput: nil,
	}
	_, err = env.runCommand(exec.Command("go", "mod", "init", dirName), false)
	if err != nil {
		slog.Error("error initializing go project", "error", err)
		return nil, err
	}
	_, err = env.runCommand(exec.Command("touch", "main.go"), false)
	if err != nil {
		slog.Error("error creating main.go", "error", err)
		return nil, err
	}
	err = env.Persist()
	if err != nil {
		slog.Error("error writing initial file contents to file", "error", err)
		return nil, err
	}
	return &env, nil
}
