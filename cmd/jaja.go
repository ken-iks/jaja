package cmd

import (
	"github.com/spf13/cobra"
	//q "github.com/ken-iks/jaja/cmd"
)

var Jaja = &cobra.Command{
	Use: "jaja",
	Aliases: []string{"jj"},
	SuggestFor: []string{"ja", "jaj", "jajs", "jajo"},
	Short: "Root command for the jaja terminal tool suite. Usage jaja [command]",
}

func init() {
	Jaja.AddCommand(qide)
}
