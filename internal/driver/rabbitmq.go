package driver

import (
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/pkg/rabbitmq"
)

// NewRabbitMQ declares exchange fleet.events (topic) and queue
// geofence_alerts bound to it; server and worker both call it.
func NewRabbitMQ(cfg *config.Config) *rabbitmq.Client {
	r := cfg.RabbitMQ
	return rabbitmq.New(rabbitmq.Config{
		URL:         r.URL,
		Prefetch:    r.Prefetch,
		Concurrency: r.Concurrency,
		Setup: func(ch *amqp.Channel) error {
			if err := ch.ExchangeDeclare(r.Exchange, amqp.ExchangeTopic, true, false, false, false, nil); err != nil {
				return err
			}
			if _, err := ch.QueueDeclare(r.GeofenceQueue, true, false, false, false, nil); err != nil {
				return err
			}
			return ch.QueueBind(r.GeofenceQueue, r.GeofenceRouting, r.Exchange, false, nil)
		},
	})
}
