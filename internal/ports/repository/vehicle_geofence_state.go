package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/entity"
)

type VehicleGeofenceStateRepository interface {
	WithTx(tx *gorm.DB) VehicleGeofenceStateRepository
	FindAndLock(ctx context.Context, vehicleID string) (*entity.VehicleState, error)
	Create(ctx context.Context, state entity.VehicleState) (bool, error)
	Update(ctx context.Context, state entity.VehicleState) error
}
