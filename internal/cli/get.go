package cli

import "github.com/spf13/cobra"

var (
	getCmd = &cobra.Command{
		Use: "get",
		Short: "Get container info",
		Long: ``,
		RunE: func(cmd *cobra.Command, args []string) error {
			println("not implemented yet")
			return nil
		},
	}
)
