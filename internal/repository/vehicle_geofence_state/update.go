package vehicle_geofence_state

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/repository/model"
)

func (r *Repository) Update(ctx context.Context, state entity.VehicleState) error {
	return r.db.WithContext(ctx).
		Model(&model.VehicleState{}).
		Where("vehicle_id = ?", state.VehicleID).
		Updates(map[string]any{
			"last_timestamp": state.LastTimestamp,
			"geofence_id":    state.GeofenceID,
			"entered_at":     state.EnteredAt,
		}).Error
}
