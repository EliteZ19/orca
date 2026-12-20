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
	serviceCmd = &cobra.Command{
		Use:   "services",
		Short: "Get Service Info",
		Long:  `Get Service Info`,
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
				serviceName, err := cmd.Flags().GetString("name")
				if err != nil {
					return err
				}

				if serviceName == "" {
					err := fmt.Errorf("--name /-n cannot be empty , don't use the flag to get all nodes info or enter a specific node name")
					return err
				}

				url := fmt.Sprintf("http://%s/api/v1/services/%s", cfg.Client.Server, serviceName)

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
					log.Printf("Invalid Service Name")
					return nil
				} else if res.StatusCode == 401 {
					log.Printf("Error: Unauthorized — check --token or the token saved in config file")
					return nil
				} else if res.StatusCode > 399 {
					log.Printf("Error: status code %d", res.StatusCode)
					return nil
				}

				var service types.Service

				decoder := json.NewDecoder(res.Body)
				if err := decoder.Decode(&service); err != nil {
					return err
				}

				config.PrintStruct(service)

			} else {

				url := fmt.Sprintf("http://%s/api/v1/services", cfg.Client.Server)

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
					log.Printf("No Service Found")
					return nil
				} else if res.StatusCode == 401 {
					log.Printf("Error: Unauthorized — check --token or the token saved in config file")
					return nil
				} else if res.StatusCode > 399 {
					log.Printf("Error: status code %d", res.StatusCode)
					return nil
				}

				var services []types.Service

				decoder := json.NewDecoder(res.Body)
				if err := decoder.Decode(&services); err != nil {
					return err
				}

				config.PrintStruct(services)
			}
			return nil
		},
	}
)

func init() {
	serviceCmd.Flags().StringP("name", "n", "", "Enter service name to get specific service's info")
}
