package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	// Assuming that the config has the same values as the dafaults
	opts := &Options{}
	cfg, err := LoadConfig(opts)
	require.NoError(t, err)
	require.NotNil(t, cfg)
	require.Equal(t, "192.168.1.10:9001", cfg.Client.Server)
	require.Equal(t, "", cfg.Client.Token)

	server := "123.456.7.8:9001"
	token := "qwerty@123456"
	opts = &Options{
		Server: &server,
		Token: &token,
	}
	cfg, err = LoadConfig(opts)
	require.NoError(t, err)
	require.NotNil(t, cfg)
	require.Equal(t, "123.456.7.8:9001", cfg.Client.Server)
	require.Equal(t, "qwerty@123456", cfg.Client.Token)

	configPath := ""
	opts = &Options{
		ConfigPath: &configPath,
	}
	cfg, err = LoadConfig(opts)
	require.Error(t, err)
	require.Nil(t, cfg)
}
