package router

import (
	"github.com/skyapps-id/tj-test/internal/config"
	amqpgeofence_alert "github.com/skyapps-id/tj-test/internal/handler/amqp/geofence_alert"
	"github.com/skyapps-id/tj-test/internal/pkg/rabbitmq"
)

func RegisterAMQP(client *rabbitmq.Client, cfg *config.Config) {
	client.Consume(cfg.RabbitMQ.GeofenceQueue, amqpgeofence_alert.NewAlertHandler().Handle)
}
