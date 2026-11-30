package cli

import "github.com/spf13/cobra"

var (
	statusCmd = &cobra.Command{
		Use: "status",
		Short: "Show orchestrator status",
		Long: ``,
		RunE: func(cmd *cobra.Command, args []string) error {
			println("not implemented yet")
			return nil
		},
	}
)
