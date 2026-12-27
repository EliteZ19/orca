package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/EliteZ19/orca/internal/config"
	"github.com/EliteZ19/orca/pkg/types"
	"github.com/spf13/cobra"
)

var (
	deployCmd = &cobra.Command{
		Use:   "deploy",
		Short: "Deploy Containers",
		Long:  `Deploy Containers`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return fmt.Errorf("Service Name not provided!")
			}

			image, err := cmd.Flags().GetString("image")
			if err != nil {
				return err
			}
			if image == "" {
				return fmt.Errorf("Image cannot be empty provide and actual container image value")
			}

			service := types.Service{
				Name:  args[0],
				Image: image,
			}

			if cmd.Flags().Changed("port") {
				port, err := cmd.Flags().GetInt("port")
				if err != nil {
					return err
				}

				if port <= 0 {
					return fmt.Errorf("enter a valid port value")
				}

				service.ContainerPort = &port
			}

			replicas, err := cmd.Flags().GetInt("replicas")
			if err != nil {
				return err
			}
			if replicas <= 0 {
				return fmt.Errorf("Number of Replicas cannot be 0 or -ve")
			}
			service.Replicas = replicas

			cpu, err := cmd.Flags().GetInt64("cpu")
			if err != nil {
				return err
			}
			if cpu <= 0 {
				return fmt.Errorf("CPU millicores cannot be 0 or -ve")
			}
			service.CpuMillis = cpu

			memory, err := cmd.Flags().GetInt64("memory")
			if err != nil {
				return err
			}
			if memory <= 0 {
				return fmt.Errorf("Memory bytes cannot be 0 or -ve")
			}
			service.MemoryBytes = memory * 1048576

			if cmd.Flags().Changed("command") {
				command, err := cmd.Flags().GetStringSlice("command")
				if err != nil {
					return err
				}
				if len(command) == 0 {
					return fmt.Errorf("Commands cannot be empty, don't use the flag to use default container commands")
				}
				service.Command = command
			}

			if cmd.Flags().Changed("env") {
				env, err := cmd.Flags().GetStringSlice("env")
				if err != nil {
					return err
				}
				if len(env) == 0 {
					return fmt.Errorf("Environment varaibles cannot be empty, don't use the flag to use default container commands")
				}
				envMap := make(map[string]string)
				for _, pair := range env {
					envPair := strings.Split(pair, "=")
					if len(envPair) != 2 {
						return fmt.Errorf("Invalid format used for Environment Variable")
					}

					envMap[envPair[0]] = envPair[1]
				}
				service.Env = envMap
			}

			pp, err := cmd.Flags().GetString("pull-policy")
			if err != nil {
				return err
			}
			service.PullPolicy = types.PullPolicy(pp)

			rs, err := cmd.Flags().GetString("restart")
			if err != nil {
				return err
			}
			service.RestartPolicy = types.RestartPolicy(rs)

			if cmd.Flags().Changed("initial-delay") {
				delay, err := cmd.Flags().GetInt("initial-delay")
				if err != nil {
					return err
				}
				service.LivenessProbe.InitialDelaySeconds = delay
			}

			if cmd.Flags().Changed("liveness-http-port") {
				httpPort, err := cmd.Flags().GetInt("liveness-http-port")
				if err != nil {
					return err
				}
				service.LivenessProbe.Port = &httpPort
			}

			if cmd.Flags().Changed("liveness-http-path") {
				path, err := cmd.Flags().GetString("liveness-http-path")
				if err != nil {
					return err
				}
				service.LivenessProbe.Path = &path
			}

			if cmd.Flags().Changed("readiness-tcp-port") {
				tcpPort, err := cmd.Flags().GetInt("readiness-tcp-port")
				if err != nil {
					return err
				}
				service.ReadinessProbe.Port = &tcpPort
			}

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

			json, err := json.Marshal(service)
			if err != nil {
				return err
			}

			url := fmt.Sprintf("http://%s/api/v1/services", cfg.Client.Server)

			req, err := http.NewRequest("POST", url, bytes.NewBuffer(json))
			if err != nil {
				return err
			}

			req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", cfg.Client.Token))

			res, err := http.DefaultClient.Do(req)
			if err != nil {
				return err
			}

			if res.StatusCode == 401 {
				err := fmt.Errorf("Error: Unauthorized — check --token or the token saved in config file")
				return err
			} else if res.StatusCode > 399 {
				err := fmt.Errorf("Error: status code %d", res.StatusCode)
				return err
			}

			fmt.Printf("Service (%s) deployed succesfully", service.Name)

			return nil
		},
	}
)

func init() {
	deployCmd.Flags().StringP("image", "i", "", "Required, container image to run")
	deployCmd.Flags().IntP("replicas", "r", 1, "Number of Replicas to run")
	deployCmd.Flags().Int64P("cpu", "c", 1000, "CPU capacity required by each replica, in millicores(m)")
	deployCmd.Flags().Int64P("memory", "m", 512, "Memory capacity required by each required, in MiB")
	deployCmd.Flags().IntP("port", "p", 0, "Container Port, this is the application port inside docker, if none is provided the replica wont have a proxy, it is also required for the probe")
	deployCmd.Flags().StringSliceP("command", "d", []string{}, "Override Container Command")
	deployCmd.Flags().StringSliceP("env", "e", []string{}, "Env variables for the container, format: 'key=value' ")
	deployCmd.Flags().String("pull-policy", string(types.PullIfNotPresent), "Container Pull Policy")
	deployCmd.Flags().String("restart", string(types.Always), "Container Restart Policy")
	deployCmd.Flags().Int("initial-delay", 0, "Delay before the first probe")
	deployCmd.Flags().Int("liveness-http-port", 0, "Port used for the HTTP liveness check")
	deployCmd.Flags().String("liveness-http-path", "", "HTTP path used by the liveness check")
	deployCmd.Flags().Int("readiness-tcp-port", 0, "Port used for the TCP readiness check")

	deployCmd.MarkFlagRequired("image")
}
