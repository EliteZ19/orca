package cli

import (
	"github.com/spf13/cobra"
)

var (
	daemonCmd = &cobra.Command{
		Use: "daemon",
		Short: "Start orchestrator daemon",
		Long: ``,
		RunE: func(cmd *cobra.Command, args []string) error {
			println("not implemented yet")
			return nil
		},
	}

	noGUI            bool
	bindAddress      string
	advertiseAddress string
	dataDir          string
	configPath          string
)

func init() {
	daemonCmd.Flags().BoolVarP(&noGUI, "no-gui", "n", false, "Start daemon without GUI")
	daemonCmd.Flags().StringVarP(&bindAddress, "bind-address", "b", "", "Daemon bind address")
	daemonCmd.Flags().StringVarP(&advertiseAddress, "advertise-address", "a", "", "Daemon advertise address")
	daemonCmd.Flags().StringVarP(&dataDir, "data-dir", "d", "", "Daemon data directory")
	daemonCmd.Flags().StringVarP(&configPath, "config", "c", "", "Config path")
}
