package cli

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/spf13/cobra"
)

var (
	tokenCmd = &cobra.Command{
		Use:   "token",
		Short: "Token related commands of orca cli",
		Long:  `Token related commands of orca cli`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println(cmd.Long)
			return nil
		},
	}

	showCmd = &cobra.Command{
		Use:   "show",
		Short: "Show bearer token value",
		Long:  ``,
		RunE: func(cmd *cobra.Command, args []string) error {

			req, err := http.NewRequest("POST", "http://localhost:9001/api/v1/token/show", nil)
			if err != nil {
				return err
			}

			res, err := http.DefaultClient.Do(req)
			if err != nil {
				return err
			}

			defer res.Body.Close()

			if res.StatusCode == 401 {
				log.Printf("This command is for the host machine only. Contact the host machine admin for API token")
				return nil
			} else if res.StatusCode > 399 {
				log.Printf("Error: status code %d", res.StatusCode)
				return nil
			}

			var body struct {
				ApiToken string `json:"api_token"`
			}

			decoder := json.NewDecoder(res.Body)
			if err := decoder.Decode(&body); err != nil {
				return err
			}

			fmt.Printf("\nAPI Token : %s\n", body.ApiToken)

			return nil
		},
	}
)

func init() {
	tokenCmd.AddCommand(showCmd)
}
