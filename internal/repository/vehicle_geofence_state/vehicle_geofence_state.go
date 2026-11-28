package vehicle_geofence_state

import (
	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/ports/repository"
)

var _ repository.VehicleGeofenceStateRepository = (*Repository)(nil)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) WithTx(tx *gorm.DB) repository.VehicleGeofenceStateRepository {
	return &Repository{db: tx}
}
