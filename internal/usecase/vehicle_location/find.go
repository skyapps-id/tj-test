package vehicle_location

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

func (u *Usecase) GetLatest(ctx context.Context, vehicleID string) (*entity.VehicleLocation, error) {
	location, err := u.locationRepo.FindLatest(ctx, vehicleID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.New(apperror.VehicleLocationNotFound, "vehicle location not found")
	}
	if err != nil {
		logger.ErrorCtx(ctx, "failed to find latest location", "vehicle_id", vehicleID, "error", err)
		return nil, apperror.New(apperror.InternalError, "failed to get vehicle location")
	}
	return location, nil
}

// GetHistory returns an empty list, not an error, when nothing matches.
func (u *Usecase) GetHistory(ctx context.Context, vehicleID string, start, end int64) ([]entity.VehicleLocation, error) {
	if start > end {
		return nil, apperror.New(apperror.InvalidRequest, "start must not be after end")
	}
	locations, err := u.locationRepo.FindHistory(ctx, vehicleID, start, end)
	if err != nil {
		logger.ErrorCtx(ctx, "failed to find location history", "vehicle_id", vehicleID, "error", err)
		return nil, apperror.New(apperror.InternalError, "failed to get vehicle history")
	}
	return locations, nil
}
