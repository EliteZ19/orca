package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

func PrintStruct(v any) error {

	pretty, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	fmt.Println(string(pretty))

	return nil
}

func LoadConfig(opts *Options) (*Config, error) {
	cfg := &Config{}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	path := ""
	if opts.ConfigPath != nil {
		if *opts.ConfigPath == "" {
			return nil, fmt.Errorf("Config path connot be empty, don't use the --config / -c flag to use default config path")
		}
		path = *opts.ConfigPath
	} else {
		path = filepath.Join(homeDir, ".orca", "config.yaml")
	}

	cfg.Daemon = DaemonConfig{
		BindAddress:      "0.0.0.0:9001",
		GUIBindAddress:   "127.0.0.1:9000",
		AdvertiseAddress: "192.168.1.10:9001",
		DataDir:          filepath.Join(homeDir, ".orca", "data"),
		ServicePortRange: "30000–32767",
	}

	cfg.Client = ClientConfig{
		Server: "192.168.1.10:9001",
		Token:  "",
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
	}

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	if serverENV, ok := os.LookupEnv("ORCA_SERVER"); ok {
		if serverENV != "" {
			cfg.Client.Server = serverENV
		}
	}
	if tokenENV, ok := os.LookupEnv("ORCA_TOKEN"); ok {
		if tokenENV != "" {
			cfg.Client.Token = tokenENV
		}
	}

	if opts.Server != nil {
		if *opts.Server == "" {
			return nil, fmt.Errorf("Server Address cannot be empty, don't use the --server / -s option to use default address")
		}
		cfg.Client.Server = *opts.Server
	}

	if opts.Token != nil {
		if *opts.Token == "" {
			return nil, fmt.Errorf("Token cannot be empty, don't use the --token / -t flag to use token value stored in config")
		}
		cfg.Client.Token = *opts.Token
	}

	if opts.AdvertiseAddress != nil {
		if *opts.AdvertiseAddress == "" {
			return nil, fmt.Errorf("Advertise Address cannot be empty, don't use the --advertise-adress / -a flag to use default address")
		}
		cfg.Daemon.AdvertiseAddress = *opts.AdvertiseAddress
	}

	if opts.BindAddress != nil {
		if *opts.BindAddress == "" {
			return nil, fmt.Errorf("Bind Address cannot be empty, don't use the --bind-address / -b flag to use default address")
		}
		cfg.Daemon.BindAddress = *opts.BindAddress
	}

	if opts.DataDir != nil {
		if *opts.DataDir == "" {
			return nil, fmt.Errorf("Data Direcotory cannot be empty, don't use the --data-dir / -d flag to use default data direcotory")
		}
		cfg.Daemon.DataDir = *opts.DataDir
	}

	if strings.Contains(cfg.Daemon.DataDir, "$") {
		cfg.Daemon.DataDir = os.ExpandEnv(cfg.Daemon.DataDir)
	} else if strings.Contains(cfg.Daemon.DataDir, "%") {
		start := strings.Index(cfg.Daemon.DataDir, "%")
		end := strings.Index(cfg.Daemon.DataDir[start+1:], "%")

		variable := ""
		if start != -1 && end != -1 {
			variable = cfg.Daemon.DataDir[start+1 : start+1+end]
		}
		cfg.Daemon.DataDir = strings.ReplaceAll(cfg.Daemon.DataDir, "%"+variable+"%", os.Getenv(variable))
	}

	// fmt.Printf("\n%#v\n", cfg)

	return cfg, nil
}
