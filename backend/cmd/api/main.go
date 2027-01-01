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
	"github.com/pouyatavakoli/safe-step/backend/internal/payment"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	httpapi "github.com/pouyatavakoli/safe-step/backend/internal/transport/http"
)

// cleanupInterval is how often expired sessions and old waiting images are deleted.
const cleanupInterval = time.Hour

// endedBansInterval is how often the scores are refreshed after bans that ended.
const endedBansInterval = 10 * time.Minute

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

	provider, err := payment.FromConfig(cfg.Payments)
	if err != nil {
		return fmt.Errorf("payments: %w", err)
	}
	if cfg.Payments == "test" {
		logger.Warn("test payments are on: no real money is moved, use /api/sample/payments to finish a donation")
	}

	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	logger.Info("listening", "address", listener.Addr().String())

	// This job stops, and is waited for, before the database closes.
	endedBansCtx, stopEndedBans := context.WithCancel(ctx)
	endedBansDone := make(chan struct{})
	go func() {
		defer close(endedBansDone)
		refreshEndedBans(endedBansCtx, svc, endedBansInterval, logger)
	}()
	defer func() {
		stopEndedBans()
		<-endedBansDone
	}()

	// The clean-up stops, and is waited for, before the database closes.
	cleanupCtx, stopCleanup := context.WithCancel(ctx)
	cleanupDone := make(chan struct{})
	go func() {
		defer close(cleanupDone)
		cleanUp(cleanupCtx, svc, cleanupInterval, logger)
	}()
	defer func() {
		stopCleanup()
		<-cleanupDone
	}()

	// Leaving-cat warnings run once at start and then every hour, and the
	// goroutine is waited for before the database closes.
	warnCtx, stopWarn := context.WithCancel(ctx)
	warnDone := make(chan struct{})
	go func() {
		defer close(warnDone)
		warnLeavingCats(warnCtx, svc, time.Hour, logger)
	}()
	defer func() {
		stopWarn()
		<-warnDone
	}()

	handler := httpapi.NewHandler(logger, svc, cfg.CookieSecure, mailer, cfg.AppURL, provider)
	server := httpapi.NewServer(handler, logger)
	return httpapi.Serve(ctx, server, listener)
}

func setupMailer(cfg config.Config, logger *slog.Logger) (mail.Mailer, error) {
	mailer, err := mail.FromConfig(cfg.Mailer, cfg.SMTP, logger)
	if err != nil {
		return nil, fmt.Errorf("mail: %w", err)
	}
	if cfg.Mailer == "log" {
		logger.Warn("log mailer is for development only: logged links give access to accounts")
	}
	return mailer, nil
}

// refreshEndedBans refreshes the scores after bans that ended, at once and then
// every interval, until ctx is cancelled. A failure is logged and tried again
// next time.
func refreshEndedBans(ctx context.Context, svc *service.Service, interval time.Duration, logger *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := svc.RefreshEndedBans(); err != nil {
			logger.Error("refresh scores after ended bans", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// cleanUp deletes expired sessions and images that nobody published, at once and
// then every interval, until ctx is cancelled. A failure is logged and tried
// again next time.
func cleanUp(ctx context.Context, svc *service.Service, interval time.Duration, logger *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := svc.DeleteExpiredSessions(); err != nil {
			logger.Error("delete expired sessions", "error", err)
		}
		if err := svc.DeleteOldWaitingImages(); err != nil {
			logger.Error("delete old waiting images", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// warnLeavingCats sends leaving-cat warnings at once and then every interval,
// until ctx is cancelled. A failure is logged and tried again next time.
func warnLeavingCats(ctx context.Context, svc *service.Service, interval time.Duration, logger *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := svc.WarnLeavingCats(); err != nil {
			logger.Error("warn leaving cats", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
