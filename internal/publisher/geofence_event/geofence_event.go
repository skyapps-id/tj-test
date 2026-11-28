package geofence_event

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/rabbitmq"
	"github.com/skyapps-id/tj-test/internal/ports/publisher"
)

var _ publisher.GeofenceEventPublisher = (*Publisher)(nil)

type Publisher struct {
	client     *rabbitmq.Client
	exchange   string
	routingKey string
}

func NewPublisher(client *rabbitmq.Client, exchange, routingKey string) *Publisher {
	return &Publisher{client: client, exchange: exchange, routingKey: routingKey}
}

type message struct {
	VehicleID string   `json:"vehicle_id"`
	Event     string   `json:"event"`
	Location  location `json:"location"`
	Timestamp int64    `json:"timestamp"`
}

type location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (p *Publisher) PublishEntry(ctx context.Context, e entity.GeofenceEvent) error {
	return p.client.PublishJSON(ctx, p.exchange, p.routingKey, message{
		VehicleID: e.VehicleID,
		Event:     e.Event,
		Location:  location{Latitude: e.Latitude, Longitude: e.Longitude},
		Timestamp: e.Timestamp,
	})
}
