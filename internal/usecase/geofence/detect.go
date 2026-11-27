package geofence

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

// DetectEntry will check a saved location against the geofences and publish
// geofence_entry to RabbitMQ. For now it only logs the location it receives.
func (u *Usecase) DetectEntry(ctx context.Context, location entity.VehicleLocation) error {
	logger.DebugCtx(ctx, "detect geofence entry",
		"vehicle_id", location.VehicleID,
		"latitude", location.Latitude,
		"longitude", location.Longitude,
		"timestamp", location.Timestamp,
	)
	return nil
}
