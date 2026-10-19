package main

import (
	"os"

	"github.com/ken-iks/jaja/cmd"
)

func main() {
	if err := cmd.Jaja.Execute(); err != nil {
		os.Exit(1)
	}
}
