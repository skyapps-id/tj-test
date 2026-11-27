package geofence

import (
	"github.com/skyapps-id/tj-test/internal/ports/repository"
	portsusecase "github.com/skyapps-id/tj-test/internal/ports/usecase"
)

var _ portsusecase.GeofenceUsecase = (*Usecase)(nil)

type Usecase struct {
	geofenceRepo repository.GeofenceRepository
	state        *insideState
}

func NewUsecase(geofenceRepo repository.GeofenceRepository) *Usecase {
	return &Usecase{geofenceRepo: geofenceRepo, state: newInsideState()}
}
