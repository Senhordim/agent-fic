package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"agentfic/api/internal/intel"
	"agentfic/api/internal/store"
)

func main() {
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		slog.Error("DATABASE_URL é obrigatória")
		os.Exit(1)
	}

	level := slog.LevelInfo
	switch strings.TrimSpace(os.Getenv("LOG_LEVEL")) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := store.Connect(ctx, dbURL)
	if err != nil {
		logger.Error("falha ao conectar no postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	started := time.Now()
	households, inserted, firstErr := intel.RunJobs(ctx, pool, started)
	logger.Info("jobs concluído",
		"households", households,
		"alerts_inserted", inserted,
		"duration_ms", time.Since(started).Milliseconds(),
	)
	if firstErr != nil {
		logger.Error("alguns households falharam", "err", firstErr)
		os.Exit(1)
	}
}
