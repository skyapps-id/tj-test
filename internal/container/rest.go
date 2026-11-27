package container

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/driver"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
	portsusecase "github.com/skyapps-id/tj-test/internal/ports/usecase"
	"github.com/skyapps-id/tj-test/internal/repository/geofence"
	"github.com/skyapps-id/tj-test/internal/repository/geofence_cache"
	"github.com/skyapps-id/tj-test/internal/repository/vehicle_location"
	usecasegeofence "github.com/skyapps-id/tj-test/internal/usecase/geofence"
	usecasevehicle_location "github.com/skyapps-id/tj-test/internal/usecase/vehicle_location"
)

type Container struct {
	GeofenceUsecase        portsusecase.GeofenceUsecase
	VehicleLocationUsecase portsusecase.VehicleLocationUsecase
	// GeofenceCache is exposed so the server can run its periodic reload.
	GeofenceCache *geofence_cache.Cache
	DB            *gorm.DB
}

func New(ctx context.Context, cfg *config.Config) (*Container, error) {
	db, err := driver.NewPostgresDB(cfg)
	if err != nil {
		return nil, err
	}

	geofenceCache := geofence_cache.New(geofence.NewRepository(db))
	// Without its geofences the service would miss every event: fail fast.
	if err := geofenceCache.Load(ctx); err != nil {
		return nil, fmt.Errorf("failed to load geofence cache: %w", err)
	}
	logger.Info("geofence cache loaded", "count", geofenceCache.Len())

	geofenceUC := usecasegeofence.NewUsecase(geofenceCache)

	return &Container{
		GeofenceUsecase:        geofenceUC,
		VehicleLocationUsecase: usecasevehicle_location.NewUsecase(vehicle_location.NewRepository(db), geofenceUC),
		GeofenceCache:          geofenceCache,
		DB:                     db,
	}, nil
}

func (c *Container) Close() {
	if sqlDB, err := c.DB.DB(); err == nil {
		_ = sqlDB.Close()
	}
}
