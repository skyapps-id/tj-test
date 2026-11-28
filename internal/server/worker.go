package server

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/driver"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
	"github.com/skyapps-id/tj-test/internal/router"
)

// RunWorker consumes geofence_alerts until SIGINT or SIGTERM.
func RunWorker() {
	cfg := config.Load()
	logger.Init(cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client := driver.NewRabbitMQ(cfg)
	router.RegisterAMQP(client, cfg)
	if err := client.Connect(); err != nil {
		log.Fatalf("%v", err)
	}
	logger.Info("worker started", "queue", cfg.RabbitMQ.GeofenceQueue)

	<-ctx.Done()
	client.Close()
	logger.Info("worker stopped")
}
