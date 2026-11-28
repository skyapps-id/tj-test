package container

import (
	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/driver"
	portsusecase "github.com/skyapps-id/tj-test/internal/ports/usecase"
	"github.com/skyapps-id/tj-test/internal/repository/geofence"
	"github.com/skyapps-id/tj-test/internal/repository/vehicle_geofence_state"
	"github.com/skyapps-id/tj-test/internal/repository/vehicle_location"
	"github.com/skyapps-id/tj-test/internal/usecase"
	usecasegeofence "github.com/skyapps-id/tj-test/internal/usecase/geofence"
	usecasevehicle_location "github.com/skyapps-id/tj-test/internal/usecase/vehicle_location"
)

type Container struct {
	GeofenceUsecase        portsusecase.GeofenceUsecase
	VehicleLocationUsecase portsusecase.VehicleLocationUsecase
	DB                     *gorm.DB
}

func New(cfg *config.Config) (*Container, error) {
	db, err := driver.NewPostgresDB(cfg)
	if err != nil {
		return nil, err
	}

	geofenceUC := usecasegeofence.NewUsecase(
		geofence.NewRepository(db),
		vehicle_geofence_state.NewRepository(db),
		usecase.NewTransactionManager(db),
	)

	return &Container{
		GeofenceUsecase:        geofenceUC,
		VehicleLocationUsecase: usecasevehicle_location.NewUsecase(vehicle_location.NewRepository(db), geofenceUC),
		DB:                     db,
	}, nil
}

func (c *Container) Close() {
	if sqlDB, err := c.DB.DB(); err == nil {
		_ = sqlDB.Close()
	}
}
