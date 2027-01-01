package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// unsetEnv clears a variable for the test and restores its previous value.
func unsetEnv(t *testing.T, key string) {
	t.Helper()
	prev, had := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("unset %s: %v", key, err)
	}
	t.Cleanup(func() {
		if had {
			os.Setenv(key, prev)
		} else {
			os.Unsetenv(key)
		}
	})
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Cleanup(func() { os.Unsetenv("DATABASE_URL") })

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for missing DATABASE_URL, got nil")
	}
	if err.Error() != "DATABASE_URL is required" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoad_WhitespaceDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "   ")
	t.Cleanup(func() { os.Unsetenv("DATABASE_URL") })

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for whitespace-only DATABASE_URL, got nil")
	}
}

func TestLoad_EnvValuesAndNonOverride(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable")
	t.Setenv("ADMIN_EMAIL", "admin@example.test")
	t.Setenv("ADMIN_PASSWORD", "test-dummy-password")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable" {
		t.Fatalf("expected DatabaseURL to keep OS env value, got %q", cfg.DatabaseURL)
	}
	if cfg.AdminEmail != "admin@example.test" {
		t.Fatalf("expected AdminEmail %q, got %q", "admin@example.test", cfg.AdminEmail)
	}
	if cfg.AdminPassword != "test-dummy-password" {
		t.Fatalf("expected AdminPassword %q, got %q", "test-dummy-password", cfg.AdminPassword)
	}
}

func TestLoad_DotenvDoesNotOverrideExistingEnv(t *testing.T) {
	// Set env vars before loading .env. godotenv.Load must not overwrite them,
	// including when they are set to an empty value.
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/from_env?sslmode=disable")
	t.Setenv("ADMIN_EMAIL", "")
	t.Setenv("ADMIN_PASSWORD", "")

	// Write a .env in a temp directory with different values.
	tmp := t.TempDir()
	envFile := filepath.Join(tmp, ".env")
	if err := os.WriteFile(envFile, []byte(
		"DATABASE_URL=postgres://user:pass@localhost:5432/from_dotenv?sslmode=disable\n"+
			"ADMIN_EMAIL=from_dotenv@example.test\n"+
			"ADMIN_PASSWORD=from_dotenv_secret\n",
	), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	// Change working directory so godotenv finds our temp .env.
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	// Env values must be preserved, not overwritten by .env.
	if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/from_env?sslmode=disable" {
		t.Fatalf("expected DatabaseURL from env, got %q", cfg.DatabaseURL)
	}
	if cfg.AdminEmail != "" {
		t.Fatalf("expected AdminEmail to remain empty (env set), got %q", cfg.AdminEmail)
	}
	if cfg.AdminPassword != "" {
		t.Fatalf("expected AdminPassword to remain empty (env set), got %q", cfg.AdminPassword)
	}
}

func TestLoad_DotenvFillsMissingValues(t *testing.T) {
	// No env vars set; values should come from .env.
	os.Unsetenv("DATABASE_URL")
	os.Unsetenv("ADMIN_EMAIL")
	os.Unsetenv("ADMIN_PASSWORD")
	t.Cleanup(func() {
		os.Unsetenv("DATABASE_URL")
		os.Unsetenv("ADMIN_EMAIL")
		os.Unsetenv("ADMIN_PASSWORD")
	})

	tmp := t.TempDir()
	envFile := filepath.Join(tmp, ".env")
	if err := os.WriteFile(envFile, []byte(
		"DATABASE_URL=postgres://user:pass@localhost:5432/safestep_test?sslmode=disable\n"+
			"ADMIN_EMAIL=from_dotenv@example.test\n"+
			"ADMIN_PASSWORD=test-dummy-password\n",
	), 0o600); err != nil {
		t.Fatalf("write .env: %v", err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { os.Chdir(origDir) })

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable" {
		t.Fatalf("expected DatabaseURL from .env, got %q", cfg.DatabaseURL)
	}
	if cfg.AdminEmail != "from_dotenv@example.test" {
		t.Fatalf("expected AdminEmail from .env, got %q", cfg.AdminEmail)
	}
	if cfg.AdminPassword != "test-dummy-password" {
		t.Fatalf("expected AdminPassword from .env, got %q", cfg.AdminPassword)
	}
}

func TestLoad_HTTPAddr(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable")

	for _, tc := range []struct{ name, value, want string }{
		{"empty uses default", "", "127.0.0.1:8080"},
		{"blank uses default", "   ", "127.0.0.1:8080"},
		{"set value is used", "127.0.0.1:9000", "127.0.0.1:9000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HTTP_ADDR", tc.value)

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load() returned error: %v", err)
			}
			if cfg.HTTPAddr != tc.want {
				t.Fatalf("expected HTTPAddr %q, got %q", tc.want, cfg.HTTPAddr)
			}
		})
	}
}

func TestLoad_CookieSecure(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable")

	for _, tc := range []struct {
		name, value string
		want        bool
	}{
		{"empty uses default", "", true},
		{"true", "true", true},
		{"false", "false", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("COOKIE_SECURE", tc.value)

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load() returned error: %v", err)
			}
			if cfg.CookieSecure != tc.want {
				t.Fatalf("expected CookieSecure %v, got %v", tc.want, cfg.CookieSecure)
			}
		})
	}

	t.Setenv("COOKIE_SECURE", "nope")
	if _, err := Load(); err == nil {
		t.Fatal("expected an error for an invalid COOKIE_SECURE")
	}
}

func TestConfig_UnknownMailer(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable")

	for _, tc := range []struct{ name, value string }{
		{"unknown provider", "pigeon"},
		{"case mismatch", "LOG"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MAILER", tc.value)
			_, err := Load()
			if err == nil {
				t.Fatalf("expected error for MAILER=%q, got nil", tc.value)
			}
			if !strings.Contains(err.Error(), "MAILER") {
				t.Fatalf("expected error to mention MAILER, got %v", err)
			}
		})
	}

	t.Run("log is accepted", func(t *testing.T) {
		t.Setenv("MAILER", "log")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() returned error: %v", err)
		}
		if cfg.Mailer != "log" {
			t.Fatalf("expected Mailer %q, got %q", "log", cfg.Mailer)
		}
	})
}

func TestConfig_AppURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable")
	t.Setenv("MAILER", "log")
	for value, valid := range map[string]bool{
		"https://safestep.example.test": true,
		"http://192.168.1.10:3000/":     true,
		"localhost:3000":                false,
		"safestep.example.test":         false,
		"ftp://example.test":            false,
		"https://":                      false,
		"http://a b":                    false,
	} {
		t.Setenv("APP_URL", value)
		_, err := Load()
		if valid && err != nil {
			t.Errorf("APP_URL=%q: %v", value, err)
		}
		if !valid && (err == nil || !strings.Contains(err.Error(), "APP_URL")) {
			t.Errorf("APP_URL=%q: error = %v; want one about APP_URL", value, err)
		}
	}
}

func TestConfig_AppURLDefault(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable")
	unsetEnv(t, "MAILER")

	for _, tc := range []struct{ name, value, want string }{
		{"unset uses default", "", "http://localhost:3000"},
		{"blank uses default", "   ", "http://localhost:3000"},
		{"set value is used", "https://safestep.example.test", "https://safestep.example.test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.value == "" {
				unsetEnv(t, "APP_URL")
			} else {
				t.Setenv("APP_URL", tc.value)
			}

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load() returned error: %v", err)
			}
			if cfg.AppURL != tc.want {
				t.Fatalf("expected AppURL %q, got %q", tc.want, cfg.AppURL)
			}
			if cfg.Mailer != "log" {
				t.Fatalf("expected default Mailer %q, got %q", "log", cfg.Mailer)
			}
		})
	}
}

func TestLoad_Payments(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable")
	for _, tc := range []struct{ name, value, want string }{
		{"empty disables payments", "", ""},
		{"test enables test provider", "test", "test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PAYMENTS", tc.value)
			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load(): %v", err)
			}
			if cfg.Payments != tc.want {
				t.Fatalf("Payments = %q, want %q", cfg.Payments, tc.want)
			}
		})
	}
	t.Run("unknown provider", func(t *testing.T) {
		t.Setenv("PAYMENTS", "live-ish")
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "PAYMENTS") {
			t.Fatalf("Load() error = %v, want a clear PAYMENTS error", err)
		}
	})
}

func TestConfig_SMTP(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/safestep_test?sslmode=disable")
	t.Setenv("MAILER", "smtp")
	complete := map[string]string{
		"SMTP_HOST": "mail.example.test", "SMTP_PORT": "", "SMTP_USERNAME": "user",
		"SMTP_PASSWORD": "sample-secret", "MAIL_FROM": "SafeStep <no-reply@example.test>",
	}
	load := func(t *testing.T, key, value string) (Config, error) {
		t.Helper()
		for name, set := range complete {
			if name == key {
				set = value
			}
			t.Setenv(name, set)
		}
		return Load()
	}

	cfg, err := load(t, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SMTP.Host != "mail.example.test" || cfg.SMTP.Port != "587" || cfg.SMTP.Password != "sample-secret" {
		t.Fatalf("host %q, port %q", cfg.SMTP.Host, cfg.SMTP.Port)
	}
	if cfg, err := load(t, "SMTP_PORT", "465"); err != nil || cfg.SMTP.Port != "465" {
		t.Fatalf("port = %q, %v", cfg.SMTP.Port, err)
	}
	for _, tc := range []struct{ key, value string }{
		{"SMTP_HOST", ""}, {"MAIL_FROM", ""}, {"MAIL_FROM", "nobody"},
		{"SMTP_USERNAME", ""}, {"SMTP_PASSWORD", ""}, {"SMTP_PORT", "mail"}, {"SMTP_PORT", "70000"},
	} {
		_, err := load(t, tc.key, tc.value)
		if err == nil || !strings.Contains(err.Error(), tc.key) || strings.Contains(err.Error(), "sample-secret") {
			t.Errorf("%s=%q: error = %v; want one that names the setting", tc.key, tc.value, err)
		}
	}
}
