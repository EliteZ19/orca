package config

type Config struct {
	Daemon DaemonConfig `yaml:"daemon"`
	Client ClientConfig `yaml:"client"`
}

type DaemonConfig struct {
	BindAddress      string `yaml:"bind_address"`
	AdvertiseAddress string `yaml:"advertise_address"`
	GUIBindAddress   string `yaml:"gui_bind_address"`
	DataDir          string `yaml:"data_dir"`
	ServicePortRange string `yaml:"service_port_range"`
}

type ClientConfig struct {
	Server string `yaml:"server"`
	Token  string `yaml:"token"`
}

type Options struct {
	Server           *string
	Token            *string
	BindAddress      *string
	AdvertiseAddress *string
	DataDir          *string
	ConfigPath       *string
}
