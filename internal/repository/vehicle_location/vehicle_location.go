package vehicle_location

import (
	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/ports/repository"
)

var _ repository.VehicleLocationRepository = (*Repository)(nil)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}
