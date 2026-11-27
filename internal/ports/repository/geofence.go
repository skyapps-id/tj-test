package repository

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
)

// GeofenceRepository returns gorm.ErrRecordNotFound when a geofence does not
// exist, and gorm.ErrDuplicatedKey when Create or Update would store a second
// geofence with the same name (ignoring case) and coordinates.
type GeofenceRepository interface {
	Create(ctx context.Context, geofence *entity.Geofence) error
	FindByID(ctx context.Context, id int64) (*entity.Geofence, error)
	// FindAll returns every geofence ordered by id.
	FindAll(ctx context.Context) ([]entity.Geofence, error)
	// FindContaining returns the geofences whose circle contains the point
	// (haversine distance <= radius_meters), nearest center first.
	FindContaining(ctx context.Context, latitude, longitude float64) ([]entity.Geofence, error)
	Update(ctx context.Context, geofence *entity.Geofence) error
	Delete(ctx context.Context, id int64) error
}
