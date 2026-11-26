package server

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/container"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
	"github.com/skyapps-id/tj-test/internal/router"
)

func Run() {
	cfg := config.Load()
	logger.Init(cfg.LogLevel)

	// docker compose stop sends SIGTERM: stop background jobs and finish
	// in-flight requests first.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ctn, err := container.New(ctx, cfg)
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer ctn.Close()

	go ctn.GeofenceCache.RunRefresh(ctx, cfg.Geofence.CacheRefresh)

	app := router.NewWithFiber(cfg, ctn)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	go func() {
		logger.Info("server starting", "addr", addr, "app", cfg.AppName)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("server stopped: %v", err)
		}
	}()

	<-ctx.Done()

	logger.Info("server shutting down")
	if err := app.ShutdownWithTimeout(cfg.ShutdownTimeout); err != nil {
		logger.Error("server shutdown failed", "error", err)
	}
	logger.Info("server stopped")
}
