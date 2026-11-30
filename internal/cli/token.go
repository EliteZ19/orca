package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	tokenCmd = &cobra.Command{
		Use: "token",
		Short: "Token related commands of orca cli",
		Long: `Token related commands of orca cli`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println(cmd.Long)
			return nil
		},
	}

	showCmd = &cobra.Command{
		Use: "show",
		Short: "Show bearer token value",
		Long: ``,
		RunE: func(cmd *cobra.Command, args []string) error {
			println("not implemented yet")
			return nil
		},
	}
)

func init() {
	tokenCmd.AddCommand(showCmd)
}
