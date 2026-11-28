package geofence

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/skyapps-id/tj-test/internal/ports/repository"
)

var _ repository.GeofenceRepository = (*Repository)(nil)

var returningAll = clause.Returning{}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}
