package cmd

import (
	"errors"

	tea "charm.land/bubbletea/v2"
	"github.com/ken-iks/jaja/space"
	"github.com/spf13/cobra"
)

var Jaja = &cobra.Command{
	Use: "jaja",
	Aliases: []string{"jj"},
	SuggestFor: []string{"ja", "jaj", "jajs", "jajo"},
	Short: "Root command for the jaja terminal tool suite. Usage jaja [command]",
}

var qide = &cobra.Command{
	Use: "qide",
	SuggestFor: []string{"qid", "quide", "qidee"},
	// this means that each positional argument should be one of these values
	ValidArgs: []cobra.Completion{"test", "golang"},
	Args: cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	Short: "jaja quick ide for an ephemeral ide environment with runnable code",
	Example: "`jaja qide golang` -> will generate a golang quick ide",
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
			case "test":
				s := space.NewTextSpace(200, true)
				p := tea.NewProgram(s)
				if _, err := p.Run(); err != nil {
					return err
				}
				return nil
			case "golang":
				return errors.ErrUnsupported
		}
		return nil
	},
}

func init() {
	Jaja.AddCommand(qide)
}
