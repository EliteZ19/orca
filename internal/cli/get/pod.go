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
	podCmd = &cobra.Command{
		Use:   "pods",
		Short: "Get Pod/Replica Info",
		Long:  `Get Pod/Replica Info`,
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

			if cmd.Flags().Changed("id") {
				replicaID, err := cmd.Flags().GetString("id")
				if err != nil {
					return err
				}

				if replicaID == "" {
					err := fmt.Errorf("--id /-i cannot be empty , don't use the flag to get all pods info or enter a specific pod/replica ID")
					return err
				}

				url := fmt.Sprintf("http://%s/api/v1/pods/%s", cfg.Client.Server, replicaID)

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
					log.Printf("Invalid Replica ID")
					return nil
				} else if res.StatusCode == 401 {
					log.Printf("Error: Unauthorized — check --token or the token saved in config file")
					return nil
				} else if res.StatusCode > 399 {
					log.Printf("Error: status code %d", res.StatusCode)
					return nil
				}

				var replica types.Replica

				decoder := json.NewDecoder(res.Body)
				if err := decoder.Decode(&replica); err != nil {
					return err
				}

				config.PrintStruct(replica)

			} else {

				url := fmt.Sprintf("http://%s/api/v1/pods", cfg.Client.Server)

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
					log.Printf("No Pod/Replica Found")
					return nil
				} else if res.StatusCode == 401 {
					log.Printf("Error: Unauthorized — check --token or the token saved in config file")
					return nil
				} else if res.StatusCode > 399 {
					log.Printf("Error: status code %d", res.StatusCode)
					return nil
				}

				var replicas []types.Replica

				decoder := json.NewDecoder(res.Body)
				if err := decoder.Decode(&replicas); err != nil {
					return err
				}

				config.PrintStruct(replicas)
			}
			return nil
		},
	}
)

func init() {
	podCmd.Flags().StringP("id", "i", "", "Enter pod/replica ID to get specific pod/replica's info")
}
