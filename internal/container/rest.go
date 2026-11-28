package container

import (
	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/driver"
	"github.com/skyapps-id/tj-test/internal/pkg/rabbitmq"
	portsusecase "github.com/skyapps-id/tj-test/internal/ports/usecase"
	"github.com/skyapps-id/tj-test/internal/publisher/geofence_event"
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
	RabbitMQ               *rabbitmq.Client
}

func New(cfg *config.Config) (*Container, error) {
	db, err := driver.NewPostgresDB(cfg)
	if err != nil {
		return nil, err
	}

	rmq := driver.NewRabbitMQ(cfg)
	if err := rmq.Connect(); err != nil {
		return nil, err
	}

	geofenceUC := usecasegeofence.NewUsecase(
		geofence.NewRepository(db),
		vehicle_geofence_state.NewRepository(db),
		usecase.NewTransactionManager(db),
		geofence_event.NewPublisher(rmq, cfg.RabbitMQ.Exchange, cfg.RabbitMQ.GeofenceRouting),
	)

	return &Container{
		GeofenceUsecase:        geofenceUC,
		VehicleLocationUsecase: usecasevehicle_location.NewUsecase(vehicle_location.NewRepository(db), geofenceUC),
		DB:                     db,
		RabbitMQ:               rmq,
	}, nil
}

func (c *Container) Close() {
	c.RabbitMQ.Close()
	if sqlDB, err := c.DB.DB(); err == nil {
		_ = sqlDB.Close()
	}
}
