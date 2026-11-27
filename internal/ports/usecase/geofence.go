package usecase

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
)

type GeofenceUsecase interface {
	Create(ctx context.Context, req entity.GeofenceRequest) (*entity.Geofence, error)
	List(ctx context.Context) ([]entity.Geofence, error)
	Get(ctx context.Context, id int64) (*entity.Geofence, error)
	Update(ctx context.Context, id int64, req entity.GeofenceRequest) (*entity.Geofence, error)
	Delete(ctx context.Context, id int64) error
	DetectEntry(ctx context.Context, location entity.VehicleLocation) error
}
