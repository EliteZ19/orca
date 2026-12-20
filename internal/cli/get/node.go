package get

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/EliteZ19/orca/internal/config"
	"github.com/EliteZ19/orca/pkg/types"
	"github.com/spf13/cobra"
)

var (
	nodeCmd = &cobra.Command{
		Use:   "nodes",
		Short: "Get Node Info",
		Long:  `Get Node Info`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := &config.Options{}

			if cmd.Flags().Changed("server") {
				server, err := cmd.Flags().GetString("server")
				if err != nil {
					return err
				}
				opts.Server = &server
			}

			if cmd.Flags().Changed("token") {
				token, err := cmd.Flags().GetString("token")
				if err != nil {
					return err
				}
				opts.Token = &token
			}

			cfg, err := config.LoadConfig(opts)
			if err != nil {
				return err
			}

			if cmd.Flags().Changed("name") {
				nodeName, err := cmd.Flags().GetString("name")
				if err != nil {
					return err
				}

				if nodeName == "" {
					err := fmt.Errorf("--name /-n cannot be empty , don't use the flag to get all nodes info or enter a specific node name")
					return err
				}

				url := fmt.Sprintf("http://%s/api/v1/nodes/%s", cfg.Client.Server, nodeName)

				req, err := http.NewRequest("GET", url, nil)
				if err != nil {
					return err
				}

				req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", cfg.Client.Token))

				res, err := http.DefaultClient.Do(req)
				if err != nil {
					return err
				}

				defer res.Body.Close()

				if res.StatusCode == 404 {
					log.Printf("Invalid Node Name")
					return nil
				} else if res.StatusCode == 401 {
					log.Printf("Error: Unauthorized — check --token or the token saved in config file")
					return nil
				} else if res.StatusCode > 399 {
					log.Printf("Error: status code %d", res.StatusCode)
					return nil
				}

				var node types.Node

				decoder := json.NewDecoder(res.Body)
				if err := decoder.Decode(&node); err != nil {
					return err
				}

				config.PrintStruct(node)

			} else {

				url := fmt.Sprintf("http://%s/api/v1/nodes", cfg.Client.Server)

				req, err := http.NewRequest("GET", url, nil)
				if err != nil {
					return err
				}

				req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", cfg.Client.Token))

				res, err := http.DefaultClient.Do(req)
				if err != nil {
					return err
				}

				defer res.Body.Close()

				if res.StatusCode == 404 {
					log.Printf("No Nodes Found")
					return nil
				} else if res.StatusCode == 401 {
					log.Printf("Error: Unauthorized — check --token or the token saved in config file")
					return nil
				} else if res.StatusCode > 399 {
					log.Printf("Error: status code %d", res.StatusCode)
					return nil
				}

				var nodes []types.Node

				decoder := json.NewDecoder(res.Body)
				if err := decoder.Decode(&nodes); err != nil {
					return err
				}

				config.PrintStruct(nodes)
			}
			return nil
		},
	}
)

func init() {
	nodeCmd.Flags().StringP("name", "n", "", "Enter node name to get specific node's info")
}
