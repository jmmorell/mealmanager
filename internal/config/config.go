// Package config loads the service configuration from environment variables.
package config

import "errors"

// Config is the service configuration.
type Config struct {
	APIKey string
	Addr   string
	DBPath string
}

// Load reads the configuration through getenv, normally os.Getenv.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		APIKey: getenv("MEALMANAGER_API_KEY"),
		Addr:   getenv("MEALMANAGER_ADDR"),
		DBPath: getenv("MEALMANAGER_DB_PATH"),
	}
	if cfg.APIKey == "" {
		return Config{}, errors.New("MEALMANAGER_API_KEY is required")
	}
	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:8080"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "mealmanager.db"
	}
	return cfg, nil
}
