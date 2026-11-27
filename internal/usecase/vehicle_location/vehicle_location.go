package vehicle_location

import (
	"github.com/skyapps-id/tj-test/internal/ports/repository"
	portsusecase "github.com/skyapps-id/tj-test/internal/ports/usecase"
)

var _ portsusecase.VehicleLocationUsecase = (*Usecase)(nil)

type Usecase struct {
	locationRepo repository.VehicleLocationRepository
	// geofenceUC checks every saved location for geofence entries.
	geofenceUC portsusecase.GeofenceUsecase
}

func NewUsecase(locationRepo repository.VehicleLocationRepository, geofenceUC portsusecase.GeofenceUsecase) *Usecase {
	return &Usecase{locationRepo: locationRepo, geofenceUC: geofenceUC}
}
