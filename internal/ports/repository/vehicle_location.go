package repository

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
)

type VehicleLocationRepository interface {
	Create(ctx context.Context, location *entity.VehicleLocation) error
	// FindLatest returns gorm.ErrRecordNotFound when the vehicle has no location.
	FindLatest(ctx context.Context, vehicleID string) (*entity.VehicleLocation, error)
	// FindHistory returns the locations with start <= timestamp <= end, oldest first.
	FindHistory(ctx context.Context, vehicleID string, start, end int64) ([]entity.VehicleLocation, error)
}
