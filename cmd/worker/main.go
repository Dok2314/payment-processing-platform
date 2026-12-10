package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	applicationpayment "payment-processing-platform/internal/application/payment"
	"payment-processing-platform/internal/infrastructure/notification"
	postgrespayment "payment-processing-platform/internal/infrastructure/postgres"
)

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}

	pool, err := postgrespayment.NewPostgresPool(ctx)
	if err != nil {
		return fmt.Errorf("initialize postgres: %w", err)
	}

	defer pool.Close()

	repo := postgrespayment.NewPaymentRepository(pool)
	client := notification.NewClient(os.Getenv("NOTIFICATION_SERVICE_URL"))
	worker := applicationpayment.NewWorker(repo, client)

	ticker := time.NewTicker(time.Second * 5)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			err = worker.ProcessPendingEvents(ctx)
			if err != nil {
				return fmt.Errorf("process pending events: %w", err)
			}
		case <-ctx.Done():
			return nil
		}
	}
}

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
	)

	slog.SetDefault(logger)

	if err := run(); err != nil {
		slog.Error("Worker failed", "error", err)
		os.Exit(1)
	}
}
