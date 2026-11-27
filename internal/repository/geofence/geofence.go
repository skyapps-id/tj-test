package geofence

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/skyapps-id/tj-test/internal/ports/repository"
)

var _ repository.GeofenceRepository = (*Repository)(nil)

// returningAll makes PostgreSQL hand back the written row (RETURNING *).
var returningAll = clause.Returning{}

// Repository stores geofences in PostgreSQL. Wrap it with geofence_cache so
// reads on the MQTT path never reach the database.
type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}
