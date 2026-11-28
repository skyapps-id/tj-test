package geofence

import (
	"github.com/skyapps-id/tj-test/internal/ports/publisher"
	"github.com/skyapps-id/tj-test/internal/ports/repository"
	portsusecase "github.com/skyapps-id/tj-test/internal/ports/usecase"
)

var _ portsusecase.GeofenceUsecase = (*Usecase)(nil)

type Usecase struct {
	geofenceRepo repository.GeofenceRepository
	stateRepo    repository.VehicleGeofenceStateRepository
	txManager    portsusecase.TransactionManager
	publisher    publisher.GeofenceEventPublisher
}

func NewUsecase(
	geofenceRepo repository.GeofenceRepository,
	stateRepo repository.VehicleGeofenceStateRepository,
	txManager portsusecase.TransactionManager,
	publisher publisher.GeofenceEventPublisher,
) *Usecase {
	return &Usecase{geofenceRepo: geofenceRepo, stateRepo: stateRepo, txManager: txManager, publisher: publisher}
}
