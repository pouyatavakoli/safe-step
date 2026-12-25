// Command api serves the SafeStep HTTP API.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/pouyatavakoli/safe-step/backend/internal/config"
	"github.com/pouyatavakoli/safe-step/backend/internal/mail"
	httpapi "github.com/pouyatavakoli/safe-step/backend/internal/transport/http"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(logger); err != nil {
		logger.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	mailer, err := setupMailer(cfg, logger)
	if err != nil {
		return err
	}
	// Auth handlers will take this mail.Mailer when reset/verification endpoints land.
	var _ mail.Mailer = mailer

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// After the first signal, a second one ends the process at once.
	context.AfterFunc(ctx, stop)

	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	logger.Info("listening", "address", listener.Addr().String())

	server := httpapi.NewServer(httpapi.NewHandler(logger), logger)
	return httpapi.Serve(ctx, server, listener)
}

func setupMailer(cfg config.Config, logger *slog.Logger) (mail.Mailer, error) {
	mailer, err := mail.FromConfig(cfg.Mailer, logger)
	if err != nil {
		return nil, fmt.Errorf("mail: %w", err)
	}
	if cfg.Mailer == "log" {
		logger.Warn("log mailer is for development only: logged links give access to accounts")
	}
	return mailer, nil
}
