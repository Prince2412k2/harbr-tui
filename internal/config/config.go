package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	BaseURL    string `toml:"base_url"`
	DefaultApp string `toml:"default_app"`
}

func Defaults() *Config {
	return &Config{BaseURL: "http://localhost:2282", DefaultApp: ""}
}

func Load() (*Config, error) {
	cfg := Defaults()
	home, err := os.UserHomeDir()
	if err != nil {
		return cfg, nil
	}
	path := filepath.Join(home, ".harbr", "config.toml")
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, nil
	}
	_, err = toml.Decode(string(b), cfg)
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:2282"
	}
	return cfg, err
}
