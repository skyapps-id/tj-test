package repository

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
)

// GeofenceRepository returns gorm.ErrRecordNotFound when a geofence does not exist.
type GeofenceRepository interface {
	Create(ctx context.Context, geofence *entity.Geofence) error
	FindByID(ctx context.Context, id int64) (*entity.Geofence, error)
	// FindAll returns every geofence ordered by id.
	FindAll(ctx context.Context) ([]entity.Geofence, error)
	Update(ctx context.Context, geofence *entity.Geofence) error
	Delete(ctx context.Context, id int64) error
}
