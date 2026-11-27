package vehicle_location

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/repository/model"
)

func (r *Repository) Create(ctx context.Context, location *entity.VehicleLocation) error {
	return r.db.WithContext(ctx).Create(model.ToVehicleLocationModel(location)).Error
}
