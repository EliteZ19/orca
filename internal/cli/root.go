package cli

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
)

var(
	rootCmd = &cobra.Command{
		Use: "orca",
		Short: "Orca is a Container Orchestrator Control Plane CLI tool, Use -h or --help to learn more",
		Long: `Orca is Control Plane CLI for a Container Orchestrator that works with the Worker Node 'Orclet' 
The Orca control plane CLI only works with the Orclet worker node, so it is necessary to set up machines with Orclet to use the orchestrator
Orca comes with a GUI that can be accessed using '$ orca gui' command
		`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println(cmd.Long)
			return nil
		},
	}

	serverAddr  string
	tokenString string
)

func init() {
	rootCmd.PersistentFlags().StringVarP(&serverAddr, "server", "s", "","Server Address")
	rootCmd.PersistentFlags().StringVarP(&tokenString, "token", "t", "", "Bearer Token")

	rootCmd.AddCommand(daemonCmd)
	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(getCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(scaleCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(tokenCmd)
	rootCmd.AddCommand(guiCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
