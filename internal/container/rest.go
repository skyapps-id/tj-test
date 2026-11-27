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
	"github.com/skyapps-id/tj-test/internal/repository/geofencecache"
	"github.com/skyapps-id/tj-test/internal/repository/vehiclelocation"
	usecasegeofence "github.com/skyapps-id/tj-test/internal/usecase/geofence"
	usecasevehiclelocation "github.com/skyapps-id/tj-test/internal/usecase/vehiclelocation"
)

type Container struct {
	GeofenceUsecase        portsusecase.GeofenceUsecase
	VehicleLocationUsecase portsusecase.VehicleLocationUsecase
	// GeofenceCache is exposed so the server can run its periodic reload.
	GeofenceCache *geofencecache.Cache
	DB            *gorm.DB
}

func New(ctx context.Context, cfg *config.Config) (*Container, error) {
	db, err := driver.NewPostgresDB(cfg)
	if err != nil {
		return nil, err
	}

	geofenceCache := geofencecache.New(geofence.NewRepository(db))
	// Without its geofences the service would miss every event: fail fast.
	if err := geofenceCache.Load(ctx); err != nil {
		return nil, fmt.Errorf("failed to load geofence cache: %w", err)
	}
	logger.Info("geofence cache loaded", "count", geofenceCache.Len())

	return &Container{
		GeofenceUsecase:        usecasegeofence.NewUsecase(geofenceCache),
		VehicleLocationUsecase: usecasevehiclelocation.NewUsecase(vehiclelocation.NewRepository(db)),
		GeofenceCache:          geofenceCache,
		DB:                     db,
	}, nil
}

func (c *Container) Close() {
	if sqlDB, err := c.DB.DB(); err == nil {
		_ = sqlDB.Close()
	}
}
