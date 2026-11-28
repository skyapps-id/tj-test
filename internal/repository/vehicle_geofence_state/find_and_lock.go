package vehicle_geofence_state

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/repository/model"
)

// FindAndLock returns nil when the vehicle has no state yet.
func (r *Repository) FindAndLock(ctx context.Context, vehicleID string) (*entity.VehicleState, error) {
	var s model.VehicleState
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).
		Where("vehicle_id = ?", vehicleID).
		Take(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &entity.VehicleState{VehicleID: vehicleID, LastTimestamp: s.LastTimestamp, GeofenceID: s.GeofenceID, EnteredAt: s.EnteredAt}, nil
}
