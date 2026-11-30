package cli

import "github.com/spf13/cobra"

var (
	deployCmd = &cobra.Command{
		Use: "deploy",
		Short: "Deploy container",
		Long: ``,
		RunE: func(cmd *cobra.Command, args []string) error {
			println("not implemented yet")
			return nil
		},
	}
)
