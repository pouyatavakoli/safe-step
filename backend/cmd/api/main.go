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
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/config"
	"github.com/pouyatavakoli/safe-step/backend/internal/database"
	"github.com/pouyatavakoli/safe-step/backend/internal/mail"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	httpapi "github.com/pouyatavakoli/safe-step/backend/internal/transport/http"
)

// sessionCleanupInterval is how often expired sessions are deleted.
const sessionCleanupInterval = time.Hour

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

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("db: %w", err)
	}
	defer sqlDB.Close()
	svc := service.New(db)

	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	logger.Info("listening", "address", listener.Addr().String())

	// The clean-up stops, and is waited for, before the database closes.
	cleanupCtx, stopCleanup := context.WithCancel(ctx)
	cleanupDone := make(chan struct{})
	go func() {
		defer close(cleanupDone)
		cleanSessions(cleanupCtx, svc, sessionCleanupInterval, logger)
	}()
	defer func() {
		stopCleanup()
		<-cleanupDone
	}()

	server := httpapi.NewServer(httpapi.NewHandler(logger, svc, cfg.CookieSecure), logger)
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

// cleanSessions deletes expired sessions at once and then every interval,
// until ctx is cancelled. A failure is logged and tried again next time.
func cleanSessions(ctx context.Context, svc *service.Service, interval time.Duration, logger *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := svc.DeleteExpiredSessions(); err != nil {
			logger.Error("delete expired sessions", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
