package repository

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
)

type GeofenceRepository interface {
	Create(ctx context.Context, geofence *entity.Geofence) error
	FindByID(ctx context.Context, id int64) (*entity.Geofence, error)
	FindAll(ctx context.Context) ([]entity.Geofence, error)
	FindContaining(ctx context.Context, latitude, longitude float64) ([]entity.Geofence, error)
	Update(ctx context.Context, geofence *entity.Geofence) error
	Delete(ctx context.Context, id int64) error
}
