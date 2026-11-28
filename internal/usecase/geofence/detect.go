package geofence

import (
	"context"

	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

const (
	eventGeofenceEntry = "geofence_entry"

	statusIn  = "IN"
	statusOut = "OUT"
)

func (u *Usecase) DetectEntry(ctx context.Context, location entity.VehicleLocation) error {
	entered, exitedID, stale, err := u.transition(ctx, location)
	if err != nil {
		logger.ErrorCtx(ctx, "failed to check geofences", "vehicle_id", location.VehicleID, "error", err)
		return apperror.New(apperror.InternalError, "failed to check geofences")
	}
	if stale {
		logger.WarnCtx(ctx, "geofence check skipped: older than the last location",
			"vehicle_id", location.VehicleID, "timestamp", location.Timestamp)
		return nil
	}

	if exitedID != nil {
		logger.InfoCtx(ctx, "geofence exit",
			"vehicle_id", location.VehicleID,
			"status", statusOut,
			"latitude", location.Latitude,
			"longitude", location.Longitude,
			"timestamp", location.Timestamp,
			"geofence_id", *exitedID,
		)
	}
	// TODO: publish to RabbitMQ.
	if entered != nil {
		logger.InfoCtx(ctx, "geofence event",
			"vehicle_id", location.VehicleID,
			"status", statusIn,
			"event", eventGeofenceEntry,
			"latitude", location.Latitude,
			"longitude", location.Longitude,
			"timestamp", location.Timestamp,
			"geofence_id", entered.ID,
			"geofence_name", entered.Name,
		)
	}
	return nil
}

// transition moves the vehicle to the nearest geofence containing the
// location, or to none, and returns the geofence it entered and the ID of
// the one it left.
func (u *Usecase) transition(ctx context.Context, location entity.VehicleLocation) (entered *entity.Geofence, exitedID *int64, stale bool, err error) {
	containing, err := u.geofenceRepo.FindContaining(ctx, location.Latitude, location.Longitude)
	if err != nil {
		return nil, nil, false, err
	}
	var nearest *entity.Geofence
	var nearestID *int64
	if len(containing) > 0 {
		nearest = &containing[0]
		nearestID = &nearest.ID
	}

	err = u.txManager.WithTransaction(ctx, func(tx *gorm.DB) error {
		repo := u.stateRepo.WithTx(tx)

		// Pessimistic lock: other replicas handling this vehicle wait here.
		state, err := repo.FindAndLock(ctx, location.VehicleID)
		if err != nil {
			return err
		}
		if state == nil {
			created, err := repo.Create(ctx, next(nil, location, nearestID))
			if err != nil {
				return err
			}
			if created {
				entered = nearest
				return nil
			}
			// Another replica inserted it first: lock its row like any other.
			if state, err = repo.FindAndLock(ctx, location.VehicleID); err != nil {
				return err
			}
		}
		if location.Timestamp < state.LastTimestamp {
			stale = true
			return nil
		}

		if !sameID(state.GeofenceID, nearestID) {
			exitedID, entered = state.GeofenceID, nearest
		}
		return repo.Update(ctx, next(state, location, nearestID))
	})
	if err != nil {
		return nil, nil, false, err
	}
	return entered, exitedID, stale, nil
}

// next keeps entered_at while the vehicle stays in the same geofence.
func next(prev *entity.VehicleState, location entity.VehicleLocation, geofenceID *int64) entity.VehicleState {
	s := entity.VehicleState{VehicleID: location.VehicleID, LastTimestamp: location.Timestamp, GeofenceID: geofenceID}
	switch {
	case prev != nil && sameID(prev.GeofenceID, geofenceID):
		s.EnteredAt = prev.EnteredAt
	case geofenceID != nil:
		s.EnteredAt = &location.Timestamp
	}
	return s
}

func sameID(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
