// Command bus_emulator publishes mock GPS locations to MQTT, one message per
// vehicle every PUBLISH_INTERVAL (default 2s), on
// /fleet/vehicle/{vehicle_id}/location.
//
// Each bus drives back and forth along a route through the seed geofence
// point, so geofence events show up in a demo without manual input.
package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/pkg/geo"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
	"github.com/skyapps-id/tj-test/internal/pkg/mqtt"
)

// publishTimeout bounds waiting for the broker to accept one message.
const publishTimeout = 5 * time.Second

// route runs about 200 m on either side of the seed geofence point
// (-6.2088, 106.8456) and passes straight through it, so a bus starting at
// the end reaches the geofence within about 15 seconds.
var route = []geo.Point{
	{Latitude: -6.2073, Longitude: 106.8446},
	{Latitude: -6.2088, Longitude: 106.8456},
	{Latitude: -6.2103, Longitude: 106.8466},
}

type locationMessage struct {
	VehicleID string  `json:"vehicle_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timestamp int64   `json:"timestamp"`
}

func main() {
	cfg := config.Load()
	logger.Init(cfg.LogLevel)

	if len(cfg.BusEmulator.VehicleIDs) == 0 {
		log.Fatal("VEHICLE_IDS is empty")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client := mqtt.New(mqtt.Config{Broker: cfg.MQTT.Broker, ClientID: "bus-emulator"})
	if err := client.Connect(); err != nil {
		log.Fatalf("%v", err)
	}
	defer client.Close()

	path := buildPath(route, cfg.BusEmulator.StepMeters)
	buses := make([]*bus, len(cfg.BusEmulator.VehicleIDs))
	for i, id := range cfg.BusEmulator.VehicleIDs {
		// Spread buses along the route so they do not move in lockstep.
		buses[i] = newBus(id, len(path), i*len(path)/len(buses))
	}

	logger.Info("bus emulator started",
		"vehicles", cfg.BusEmulator.VehicleIDs,
		"interval", cfg.BusEmulator.Interval.String(),
		"step_meters", cfg.BusEmulator.StepMeters,
		"path_points", len(path),
	)

	ticker := time.NewTicker(cfg.BusEmulator.Interval)
	defer ticker.Stop()
	for {
		now := time.Now().Unix()
		for _, b := range buses {
			publish(ctx, client, b.vehicleID, path[b.index], now)
			b.advance()
		}

		select {
		case <-ctx.Done():
			logger.Info("bus emulator stopped")
			return
		case <-ticker.C:
		}
	}
}

func publish(ctx context.Context, client *mqtt.Client, vehicleID string, p geo.Point, timestamp int64) {
	msg := locationMessage{
		VehicleID: vehicleID,
		Latitude:  round6(p.Latitude),
		Longitude: round6(p.Longitude),
		Timestamp: timestamp,
	}
	topic := fmt.Sprintf("/fleet/vehicle/%s/location", vehicleID)

	ctx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()
	if err := client.PublishJSON(ctx, topic, msg); err != nil {
		logger.Warn("publish failed", "topic", topic, "error", err)
		return
	}
	logger.Info("published", "topic", topic,
		"latitude", msg.Latitude, "longitude", msg.Longitude, "timestamp", msg.Timestamp)
}

// bus walks the path forward, then back, forever.
type bus struct {
	vehicleID string
	index     int
	last      int
	direction int
}

func newBus(vehicleID string, points, start int) *bus {
	return &bus{vehicleID: vehicleID, index: start, last: points - 1, direction: 1}
}

func (b *bus) advance() {
	if b.last == 0 {
		return
	}
	if next := b.index + b.direction; next < 0 || next > b.last {
		b.direction = -b.direction
	}
	b.index += b.direction
}

// buildPath splits each leg of the route into steps of about stepMeters, so a
// bus never jumps over a 50 m geofence.
func buildPath(waypoints []geo.Point, stepMeters float64) []geo.Point {
	if stepMeters <= 0 {
		stepMeters = 30
	}
	path := []geo.Point{waypoints[0]}
	for i := 1; i < len(waypoints); i++ {
		a, b := waypoints[i-1], waypoints[i]
		steps := int(geo.DistanceMeters(a, b)/stepMeters) + 1
		for s := 1; s <= steps; s++ {
			path = append(path, geo.Interpolate(a, b, float64(s)/float64(steps)))
		}
	}
	return path
}

// round6 keeps about 0.1 m of precision, like a GPS receiver reports.
func round6(v float64) float64 {
	return float64(int64(v*1e6+sign(v)*0.5)) / 1e6
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}
