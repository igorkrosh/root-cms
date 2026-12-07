// Command worker runs the background jobs: river on Postgres. It shares the
// wiring style of cmd/api: config first, then dependencies, then start.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"root-cms/internal/content"
	"root-cms/internal/shared/config"
	"root-cms/internal/shared/database"
	"root-cms/internal/shared/migrate"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	startCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if err := migrate.Run(startCtx, cfg.Database.MigrationDSN()); err != nil {
		return err
	}
	if err := migrate.RunRiver(startCtx, cfg.Database.MigrationDSN()); err != nil {
		return err
	}

	pool, err := database.Open(startCtx, cfg.Database.DSN())
	if err != nil {
		return err
	}
	defer pool.Close()

	templateStore := content.NewTemplateStore(pool, nil)
	registry := content.NewRegistry()

	workers := river.NewWorkers()
	river.AddWorker(workers, &content.PageTemplateRolloutWorker{
		Store:    templateStore,
		Registry: registry,
		Logger:   logger,
	})

	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Logger:  logger,
		Workers: workers,
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: cfg.WorkerMaxWorkers},
		},
	})
	if err != nil {
		return fmt.Errorf("creating river client: %w", err)
	}

	if err := client.Start(ctx); err != nil {
		return fmt.Errorf("starting river: %w", err)
	}
	logger.Info("worker listening", "max_workers", cfg.WorkerMaxWorkers)

	<-ctx.Done()

	stopCtx, cancelStop := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelStop()
	if err := client.Stop(stopCtx); err != nil {
		return fmt.Errorf("stopping river: %w", err)
	}

	return nil
}
