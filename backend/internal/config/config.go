package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// defaultHTTPAddr is used when HTTP_ADDR is unset or blank. It listens on
// loopback only.
const defaultHTTPAddr = "127.0.0.1:8080"

// Config holds application configuration loaded from environment variables.
type Config struct {
	DatabaseURL   string
	AdminEmail    string
	AdminPassword string
	HTTPAddr      string
	// CookieSecure limits the session cookie to HTTPS. It defaults to true.
	CookieSecure bool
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
		HTTPAddr:      strings.TrimSpace(os.Getenv("HTTP_ADDR")),
		CookieSecure:  true,
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = defaultHTTPAddr
	}
	if value := strings.TrimSpace(os.Getenv("COOKIE_SECURE")); value != "" {
		secure, err := strconv.ParseBool(value)
		if err != nil {
			return Config{}, fmt.Errorf("COOKIE_SECURE must be true or false, got %q", value)
		}
		cfg.CookieSecure = secure
	}

	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	return cfg, nil
}
