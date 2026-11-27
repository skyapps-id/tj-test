package geofence

import (
	"github.com/skyapps-id/tj-test/internal/ports/repository"
	portsusecase "github.com/skyapps-id/tj-test/internal/ports/usecase"
)

var _ portsusecase.GeofenceUsecase = (*Usecase)(nil)

type Usecase struct {
	// geofenceRepo is the cached repository in production; the usecase does
	// not know about the cache.
	geofenceRepo repository.GeofenceRepository
	state        *insideState
}

func NewUsecase(geofenceRepo repository.GeofenceRepository) *Usecase {
	return &Usecase{geofenceRepo: geofenceRepo, state: newInsideState()}
}
