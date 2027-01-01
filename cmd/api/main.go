package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/Binh-2060/echo-template-api/internal/app"
	"github.com/Binh-2060/echo-template-api/internal/platform/cache"
	"github.com/Binh-2060/echo-template-api/internal/platform/config"
	"github.com/Binh-2060/echo-template-api/internal/platform/database"
	"github.com/Binh-2060/echo-template-api/internal/platform/logger"
	"github.com/Binh-2060/echo-template-api/internal/platform/token"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	log, err := logger.New(cfg.Log)
	if err != nil {
		slog.Error("failed to create logger", "error", err)
		os.Exit(1)
	}
	defer log.Sync()
	slog.SetDefault(logger.Slog(log)) // slog and the standard log package use Zap too

	// Ctrl+C or SIGTERM cancels ctx, which makes Echo shut down gracefully.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	//can uncomment anything when not connection or redis cached yet.
	// Fail fast: do not serve requests without a database.
	pool, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	redisClient, err := cache.Connect(ctx, cfg.Redis)
	if err != nil {
		slog.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	e := app.New(database.NewDB(pool), cache.New(redisClient), token.NewManager(cfg.JWT), log)

	sc := echo.StartConfig{
		Address:         ":" + cfg.Port,
		GracefulTimeout: 5 * time.Second,
	}
	if err := sc.Start(ctx, e); err != nil {
		e.Logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}
