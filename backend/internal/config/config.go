package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	"github.com/pouyatavakoli/safe-step/backend/internal/mail"
)

const (
	// defaultHTTPAddr is used when HTTP_ADDR is unset or blank. It listens on
	// loopback only.
	defaultHTTPAddr = "127.0.0.1:8080"
	defaultAppURL   = "http://localhost:3000"
	defaultMailer   = "log"
	smtpMailer      = "smtp"
	defaultSMTPPort = "587"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	DatabaseURL   string
	AdminEmail    string
	AdminPassword string
	HTTPAddr      string
	// CookieSecure limits the session cookie to HTTPS. It defaults to true.
	CookieSecure bool
	AppURL       string
	Mailer       string
	// SMTP is filled when Mailer is smtp.
	SMTP mail.SMTPConfig
	// Payments selects the payment provider: empty disables payments,
	// "test" enables the sample test provider. Anything else is an error.
	Payments string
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
		AppURL:        strings.TrimSpace(os.Getenv("APP_URL")),
		Mailer:        strings.TrimSpace(os.Getenv("MAILER")),
		Payments:      strings.TrimSpace(os.Getenv("PAYMENTS")),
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
	if cfg.AppURL == "" {
		cfg.AppURL = defaultAppURL
	}
	if site, err := url.Parse(cfg.AppURL); err != nil || site.Hostname() == "" || (site.Scheme != "http" && site.Scheme != "https") {
		return Config{}, fmt.Errorf("APP_URL must be a full address such as https://example.com, got %q", cfg.AppURL)
	}
	if cfg.Mailer == "" {
		cfg.Mailer = defaultMailer
	}

	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	switch cfg.Mailer {
	case defaultMailer:
	case smtpMailer:
		if cfg.SMTP, err = loadSMTP(); err != nil {
			return Config{}, err
		}
	default:
		return Config{}, fmt.Errorf("unsupported MAILER %q: use %q or %q", cfg.Mailer, defaultMailer, smtpMailer)
	}

	switch cfg.Payments {
	case "", "test":
	default:
		return Config{}, fmt.Errorf("PAYMENTS %q is not supported: set it to empty or \"test\"", cfg.Payments)
	}

	return cfg, nil
}

// loadSMTP reads and checks the settings of the SMTP server. Its errors name the
// setting, and never contain the password.
func loadSMTP() (mail.SMTPConfig, error) {
	server := mail.SMTPConfig{
		Host:     strings.TrimSpace(os.Getenv("SMTP_HOST")),
		Port:     strings.TrimSpace(os.Getenv("SMTP_PORT")),
		Username: strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
		Password: os.Getenv("SMTP_PASSWORD"),
		From:     strings.TrimSpace(os.Getenv("MAIL_FROM")),
	}
	if server.Port == "" {
		server.Port = defaultSMTPPort
	}
	if port, err := strconv.ParseUint(server.Port, 10, 16); err != nil || port == 0 {
		return mail.SMTPConfig{}, fmt.Errorf("SMTP_PORT must be a port number, got %q", server.Port)
	}
	if _, err := mail.NewSMTPMailer(server); err != nil {
		return mail.SMTPConfig{}, err
	}
	return server, nil
}
