package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

func Load() (*Config, error) {
	var cfg Config
	v := viper.New()

	v.SetConfigName("config")
	v.SetConfigType("toml")
	v.AddConfigPath(".")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("Failed to read config.toml: %w", err)
	}

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := v.Unmarshal(&cfg); err != nil {
		if err := cfg.Validate(); err != nil {
			return nil, err
		}
		return &cfg, fmt.Errorf("config unmarshal: %w", err)
	}
	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.App.Name == "" {
		return fmt.Errorf("app.name is required")
	}
	if c.App.Env == "" {
		return fmt.Errorf("app.env is required")
	}
	if c.HTTP.Port == "" {
		return fmt.Errorf("http.port is required")
	}
	if c.Database.Driver == "" {
		return fmt.Errorf("database.driver is required")
	}

	if c.Database.Database == "" {
		return fmt.Errorf("database.name is required")
	}
	if c.Database.DSN == "" {
		return fmt.Errorf("database.dsn is required")
	}
	return nil
}

func NewConfig() (*Config, error) {

	cfg, err := Load()
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
