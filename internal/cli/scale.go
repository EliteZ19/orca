package cli

import "github.com/spf13/cobra"

var (
	scaleCmd = &cobra.Command{
		Use: "scale",
		Short: "Scale Container Replicas",
		Long: ``,
		RunE: func(cmd *cobra.Command, args []string) error {
			println("not implemented yet")
			return nil
		},
	}
)
