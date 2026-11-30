package cli

import "github.com/spf13/cobra"

var (
	deleteCmd = &cobra.Command{
		Use: "delete",
		Short: "Delete/Remove containers",
		Long: ``,
		RunE: func(cmd *cobra.Command, args []string) error {
			println("not implemented yet")
			return nil
		},
	}
)
