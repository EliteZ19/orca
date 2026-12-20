package get

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	GetCmd = &cobra.Command{
		Use:   "get",
		Short: "Get Info for the given object",
		Long:  `Get Info for the given object`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println(cmd.Long)
			return nil
		},
	}
)

func init() {
	GetCmd.AddCommand(nodeCmd)
	GetCmd.AddCommand(podCmd)
	GetCmd.AddCommand(serviceCmd)
}
