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
		event := entity.GeofenceEvent{
			VehicleID: location.VehicleID,
			Event:     eventGeofenceEntry,
			Latitude:  location.Latitude,
			Longitude: location.Longitude,
			Timestamp: location.Timestamp,
		}
		if err := u.publisher.PublishEntry(ctx, event); err != nil {
			logger.ErrorCtx(ctx, "failed to publish geofence event", "vehicle_id", location.VehicleID, "error", err)
			return apperror.New(apperror.InternalError, "failed to publish geofence event")
		}
	}
	return nil
}

// transition returns the geofence entered and the one exited.
func (u *Usecase) transition(ctx context.Context, location entity.VehicleLocation) (entered *entity.Geofence, exitedID *int64, stale bool, err error) {
	containing, err := u.geofenceRepo.FindContaining(ctx, location.Latitude, location.Longitude)
	if err != nil {
		return nil, nil, false, err
	}

	err = u.txManager.WithTransaction(ctx, func(tx *gorm.DB) error {
		repo := u.stateRepo.WithTx(tx)

		// Other replicas wait here for this vehicle.
		state, err := repo.FindAndLock(ctx, location.VehicleID)
		if err != nil {
			return err
		}
		if state == nil {
			target := pick(containing, nil)
			created, err := repo.Create(ctx, next(nil, location, idOf(target)))
			if err != nil {
				return err
			}
			if created {
				entered = target
				return nil
			}
			// Another replica inserted first.
			if state, err = repo.FindAndLock(ctx, location.VehicleID); err != nil {
				return err
			}
		}
		if location.Timestamp < state.LastTimestamp {
			stale = true
			return nil
		}

		target := pick(containing, state)
		if !sameID(state.GeofenceID, idOf(target)) {
			exitedID, entered = state.GeofenceID, target
		}
		return repo.Update(ctx, next(state, location, idOf(target)))
	})
	if err != nil {
		return nil, nil, false, err
	}
	return entered, exitedID, stale, nil
}

// pick stays in the current geofence while inside it, else takes the nearest.
func pick(containing []entity.Geofence, state *entity.VehicleState) *entity.Geofence {
	if state != nil && state.GeofenceID != nil {
		for i := range containing {
			if containing[i].ID == *state.GeofenceID {
				return &containing[i]
			}
		}
	}
	if len(containing) > 0 {
		return &containing[0]
	}
	return nil
}

func idOf(g *entity.Geofence) *int64 {
	if g == nil {
		return nil
	}
	return &g.ID
}

// next keeps entered_at while in the same geofence.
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
