package vehicle_location

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

// Save stores a location, then checks it for geofence entries.
func (u *Usecase) Save(ctx context.Context, location entity.VehicleLocation) error {
	if err := u.locationRepo.Create(ctx, &location); err != nil {
		logger.ErrorCtx(ctx, "failed to save vehicle location", "vehicle_id", location.VehicleID, "error", err)
		return apperror.New(apperror.InternalError, "failed to save vehicle location")
	}
	logger.DebugCtx(ctx, "vehicle location saved", "vehicle_id", location.VehicleID, "timestamp", location.Timestamp)

	// Only a stored location is checked, so every event points at a location
	// /history can show. A failed check is logged by DetectEntry and does not
	// fail the save: the location is already in the database.
	_ = u.geofenceUC.DetectEntry(ctx, location)
	return nil
}
