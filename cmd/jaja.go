package cmd

import (
	tea "charm.land/bubbletea/v2"
	"github.com/ken-iks/jaja/app"
	"github.com/spf13/cobra"
)

var Jaja = &cobra.Command{
	Use: "jaja",
	Aliases: []string{"jj"},
	SuggestFor: []string{"ja", "jaj", "jajs", "jajo"},
	Short: "Root command for the jaja terminal tool suite. Usage jaja [command]",
}

var qide = &cobra.Command{
	Use: "init",
	SuggestFor: []string{"int", "init", "inite"},
	Short: "`jaja init` initializes your jaja workspace",
	RunE: func(cmd *cobra.Command, args []string) error {
		app := app.NewApp(app.DocumentEditor)
		p := tea.NewProgram(app)
		if _, err := p.Run(); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	Jaja.AddCommand(qide)
}
