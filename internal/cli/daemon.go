package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/EliteZ19/orca/internal/api"
	"github.com/EliteZ19/orca/internal/config"
	"github.com/EliteZ19/orca/internal/gui"
	"github.com/EliteZ19/orca/internal/liveness"
	"github.com/EliteZ19/orca/internal/proxy"
	"github.com/EliteZ19/orca/internal/storage"
	"github.com/EliteZ19/orca/pkg/bitmap"
	"github.com/spf13/cobra"
)

var (
	daemonCmd = &cobra.Command{
		Use:   "daemon",
		Short: "Start orchestrator daemon",
		Long:  ``,
		RunE: func(cmd *cobra.Command, args []string) error {

			opts, err := initParams(cmd)
			if err != nil {
				return err
			}

			cfg, err := config.LoadConfig(opts)
			if err != nil {
				return err
			}

			portMap := bitmap.NewBitMap(2768)

			// NOTE: starting servers
			ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer cancel()

			storage, err := storage.NewSQLiteStorage(cfg.Daemon.DataDir)
			if err != nil {
				return err
			}
			defer storage.Close()

			token, err := storage.GetToken(ctx)
			if err != nil {
				return err
			}

			if token == "" {
				bytes := make([]byte, 32)

				if _, err := rand.Read(bytes); err != nil {
					return err
				}

				token = hex.EncodeToString(bytes)

				if err := storage.SetToken(ctx, token); err != nil {
					return err
				}

				log.Printf("Generated API token: %s. Save this — orclet and CLI need it.", token)
			}

			serverOptions := api.ServerOptions{
				BindAddress: cfg.Daemon.BindAddress,
				Storage:     storage,
				PortMap:     portMap,
				Token:       token,
			}

			apiServer, err := api.NewAPIServer(serverOptions)
			if err != nil {
				return err
			}
			log.Printf("API listening on %s", cfg.Daemon.BindAddress)
			go apiServer.ListenAndServe()
			defer apiServer.Close()

			guiServer, err := gui.NewGUIServer(cfg.Daemon.GUIBindAddress)
			if err != nil {
				return err
			}
			if !noGUI {
				log.Printf("GUI listening on %s", cfg.Daemon.GUIBindAddress)
				go guiServer.ListenAndServe()
				defer guiServer.Close()
			}

			log.Printf("Advertise address: %s", cfg.Daemon.AdvertiseAddress)

			services, err := storage.ListServices(ctx)
			if err != nil {
				return err
			}

			for _, service := range services {
				if service.ServicePort != nil {
					if *service.ServicePort < 30000 {
						log.Printf("Invalid Service Port for service: %s", service.Name)
						continue
					}
					portMap.MarkUsed(*service.ServicePort - 30000)
				}
			}

			wg := sync.WaitGroup{}
			done := make(chan struct{})
			go func() {
				defer close(done)
				wg.Wait()
			}()

			wg.Go(func() {
				liveness.LivenessLoop(ctx, storage)
			})

			cTime := time.Now()
			graceTime := cTime.Add(3 * time.Second)
			wg.Go(func() {
				proxy.ManageListners(ctx, storage, graceTime)
			})

			// NOTE: closing servers
			<-ctx.Done()

			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer shutdownCancel()

			apiServer.Shutdown(shutdownCtx)
			guiServer.Shutdown(shutdownCtx)

			select {
			case <-shutdownCtx.Done():
			case <-done:
			}

			return nil
		},
	}

	noGUI bool
)

func init() {
	daemonCmd.Flags().BoolVarP(&noGUI, "no-gui", "n", false, "Start daemon without GUI")
	daemonCmd.Flags().StringP("bind-address", "b", "", "Daemon bind address")
	daemonCmd.Flags().StringP("advertise-address", "a", "", "Daemon advertise address")
	daemonCmd.Flags().StringP("data-dir", "d", "", "Daemon data directory")
	daemonCmd.Flags().StringP("config", "c", "", "Config path")
}

func initParams(cmd *cobra.Command) (*config.Options, error) {
	opts := config.Options{}

	if cmd.Flags().Changed("server") {
		server, err := cmd.Flags().GetString("server")
		if err != nil {
			return nil, err
		}
		opts.Server = &server
	}

	if cmd.Flags().Changed("token") {
		token, err := cmd.Flags().GetString("token")
		if err != nil {
			return nil, err
		}
		opts.Token = &token
	}

	if cmd.Flags().Changed("bind-address") {
		bindAddress, err := cmd.Flags().GetString("bind-address")
		if err != nil {
			return nil, err
		}
		opts.BindAddress = &bindAddress
	}

	if cmd.Flags().Changed("advertise-address") {
		advertiseAddress, err := cmd.Flags().GetString("advertise-address")
		if err != nil {
			return nil, err
		}
		opts.AdvertiseAddress = &advertiseAddress
	}

	if cmd.Flags().Changed("data-dir") {
		dataDir, err := cmd.Flags().GetString("data-dir")
		if err != nil {
			return nil, err
		}
		opts.DataDir = &dataDir
	}

	if cmd.Flags().Changed("config") {
		config, err := cmd.Flags().GetString("config")
		if err != nil {
			return nil, err
		}
		opts.ConfigPath = &config
	}

	return &opts, nil

}
