package vehiclelocation

import (
	"github.com/skyapps-id/tj-test/internal/ports/repository"
	portsusecase "github.com/skyapps-id/tj-test/internal/ports/usecase"
)

var _ portsusecase.VehicleLocationUsecase = (*Usecase)(nil)

type Usecase struct {
	locationRepo repository.VehicleLocationRepository
}

func NewUsecase(locationRepo repository.VehicleLocationRepository) *Usecase {
	return &Usecase{locationRepo: locationRepo}
}
