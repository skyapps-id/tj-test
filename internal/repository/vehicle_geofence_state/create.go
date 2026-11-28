package vehicle_geofence_state

import (
	"context"

	"gorm.io/gorm/clause"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/repository/model"
)

// Create returns false when another transaction inserted the vehicle first.
func (r *Repository) Create(ctx context.Context, state entity.VehicleState) (bool, error) {
	s := model.VehicleState{
		VehicleID:     state.VehicleID,
		LastTimestamp: state.LastTimestamp,
		GeofenceID:    state.GeofenceID,
		EnteredAt:     state.EnteredAt,
	}
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&s)
	return res.RowsAffected == 1, res.Error
}
