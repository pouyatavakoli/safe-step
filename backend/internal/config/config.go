package config

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	DatabaseURL   string
	AdminEmail    string
	AdminPassword string
}

// Load reads configuration from environment variables, optionally loading a .env
// file without overriding already-set OS/CI environment variables.
func Load() (Config, error) {
	// godotenv.Load uses os.LookupEnv and never overwrites variables that are
	// already set in the environment, including those set to an empty value.
	err := godotenv.Load()
	if err != nil && !os.IsNotExist(err) && !errors.Is(err, os.ErrNotExist) {
		return Config{}, err
	}

	cfg := Config{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		AdminEmail:    os.Getenv("ADMIN_EMAIL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
	}

	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	return cfg, nil
}
