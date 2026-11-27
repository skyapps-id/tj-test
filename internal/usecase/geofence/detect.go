package geofence

import (
	"context"
	"sync"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

const (
	eventGeofenceEntry = "geofence_entry"

	statusIn  = "IN"
	statusOut = "OUT"
)

// insideState remembers which geofences each vehicle was in at its last
// location, so an event fires when it enters, not on every message while it
// stays inside. It lives in memory: after a restart, a vehicle already
// inside a geofence raises one more entry.
type insideState struct {
	mu     sync.Mutex
	inside map[string]map[int64]entity.Geofence // vehicle_id -> geofences it is in
}

func newInsideState() *insideState {
	return &insideState{inside: map[string]map[int64]entity.Geofence{}}
}

// DetectEntry finds the geofences containing the location and raises
// geofence_entry for each one the vehicle was not in before.
func (u *Usecase) DetectEntry(ctx context.Context, location entity.VehicleLocation) error {
	containing, err := u.geofenceRepo.FindContaining(ctx, location.Latitude, location.Longitude)
	if err != nil {
		logger.ErrorCtx(ctx, "failed to find geofences", "vehicle_id", location.VehicleID, "error", err)
		return apperror.New(apperror.InternalError, "failed to check geofences")
	}

	// Only a change of status is logged: OUT -> IN below as the event, and
	// IN -> OUT as an exit. A vehicle staying IN or OUT logs nothing.
	entered, exited := u.state.update(location.VehicleID, containing)

	for _, g := range entered {
		// Logged for now; the RabbitMQ publisher replaces this.
		logger.InfoCtx(ctx, "geofence event",
			"vehicle_id", location.VehicleID,
			"status", statusIn,
			"event", eventGeofenceEntry,
			"latitude", location.Latitude,
			"longitude", location.Longitude,
			"timestamp", location.Timestamp,
			"geofence_id", g.ID,
			"geofence_name", g.Name,
		)
	}
	for _, g := range exited {
		// The spec asks for entry events only; an exit is logged, not sent.
		logger.InfoCtx(ctx, "geofence exit",
			"vehicle_id", location.VehicleID,
			"status", statusOut,
			"latitude", location.Latitude,
			"longitude", location.Longitude,
			"timestamp", location.Timestamp,
			"geofence_id", g.ID,
			"geofence_name", g.Name,
		)
	}
	return nil
}

// update stores the geofences the vehicle is in now and returns the ones it
// entered (OUT -> IN) and exited (IN -> OUT) since its previous location.
func (s *insideState) update(vehicleID string, containing []entity.Geofence) (entered, exited []entity.Geofence) {
	s.mu.Lock()
	defer s.mu.Unlock()

	was := s.inside[vehicleID]
	now := make(map[int64]entity.Geofence, len(containing))
	for _, g := range containing {
		now[g.ID] = g
		if _, in := was[g.ID]; !in {
			entered = append(entered, g)
		}
	}
	for id, g := range was {
		if _, in := now[id]; !in {
			exited = append(exited, g)
		}
	}
	s.inside[vehicleID] = now
	return entered, exited
}
