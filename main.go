package main

import (
	"fmt"
	"time"

	"github.com/ken-iks/jaja/qide"
)

func main() {
	ide, _ := qide.GolangQuickIDE()
	defer ide.Teardown()
	time.Sleep(time.Second)
	ide.RunCode()
	out, _ := ide.GetLastProgramOutput()
	fmt.Println(out)
}
