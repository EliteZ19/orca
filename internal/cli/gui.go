package cli

import "github.com/spf13/cobra"

var (
	guiCmd = &cobra.Command{
		Use: "gui",
		Short: "Open GUI in browser",
		Long: ``,
		RunE: func(cmd *cobra.Command, args []string) error {
			println("not implemented yet")
			return nil
		},
	}
)
