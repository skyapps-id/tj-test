package router

import (
	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/container"
	mqttvehicle_location "github.com/skyapps-id/tj-test/internal/handler/mqtt/vehicle_location"
	"github.com/skyapps-id/tj-test/internal/pkg/mqtt"
)

// RegisterMQTT maps MQTT topics to handlers, as NewWithFiber does for HTTP routes.
func RegisterMQTT(client *mqtt.Client, cfg *config.Config, ctn *container.Container) {
	locationH := mqttvehicle_location.NewLocationHandler(ctn.VehicleLocationUsecase)

	client.Subscribe(cfg.MQTT.LocationTopic, locationH.Handle)
}
