package server

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
	"github.com/skyapps-id/tj-test/internal/router"
)

func Run() {
	cfg := config.Load()
	logger.Init(cfg.LogLevel)

	app := router.NewWithFiber(cfg)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	go func() {
		logger.Info("server starting", "addr", addr, "app", cfg.AppName)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("server stopped: %v", err)
		}
	}()

	// docker compose stop sends SIGTERM: finish in-flight requests first.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("server shutting down")
	if err := app.ShutdownWithTimeout(cfg.ShutdownTimeout); err != nil {
		logger.Error("server shutdown failed", "error", err)
	}
	logger.Info("server stopped")
}
