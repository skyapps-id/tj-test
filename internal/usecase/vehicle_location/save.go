package vehicle_location

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

func (u *Usecase) Save(ctx context.Context, location entity.VehicleLocation) error {
	if err := u.locationRepo.Create(ctx, &location); err != nil {
		logger.ErrorCtx(ctx, "failed to save vehicle location", "vehicle_id", location.VehicleID, "error", err)
		return apperror.New(apperror.InternalError, "failed to save vehicle location")
	}
	logger.DebugCtx(ctx, "vehicle location saved", "vehicle_id", location.VehicleID, "timestamp", location.Timestamp)

	// A failed check does not fail the save: the location is already stored.
	_ = u.geofenceUC.DetectEntry(ctx, location)
	return nil
}
