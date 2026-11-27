package usecase

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
)

type VehicleLocationUsecase interface {
	GetLatest(ctx context.Context, vehicleID string) (*entity.VehicleLocation, error)
	GetHistory(ctx context.Context, vehicleID string, start, end int64) ([]entity.VehicleLocation, error)
}
