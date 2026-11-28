package geofence

import (
	"context"
	"errors"
	"sync"
	"testing"

	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/ports/repository"
)

// fakeGeofenceRepo answers FindContaining per latitude, nearest first.
type fakeGeofenceRepo struct {
	repository.GeofenceRepository
	answer map[float64][]entity.Geofence
	err    error
}

func (r *fakeGeofenceRepo) FindContaining(_ context.Context, lat, _ float64) ([]entity.Geofence, error) {
	return r.answer[lat], r.err
}

type fakeStateRepo struct {
	states map[string]entity.VehicleState
}

func newFakeStateRepo() *fakeStateRepo {
	return &fakeStateRepo{states: map[string]entity.VehicleState{}}
}

func (r *fakeStateRepo) WithTx(*gorm.DB) repository.VehicleGeofenceStateRepository { return r }

func (r *fakeStateRepo) FindAndLock(_ context.Context, v string) (*entity.VehicleState, error) {
	s, ok := r.states[v]
	if !ok {
		return nil, nil
	}
	return &s, nil
}

func (r *fakeStateRepo) Create(ctx context.Context, s entity.VehicleState) (bool, error) {
	return true, r.Update(ctx, s)
}

func (r *fakeStateRepo) Update(_ context.Context, s entity.VehicleState) error {
	r.states[s.VehicleID] = s
	return nil
}

type fakeTx struct{ mu sync.Mutex }

func (f *fakeTx) WithTransaction(_ context.Context, fn func(tx *gorm.DB) error) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return fn(nil)
}

var (
	halte = entity.Geofence{ID: 1, Name: "halte"}
	depo  = entity.Geofence{ID: 2, Name: "depo"}
)

const (
	outside   = 0.0
	inHalte   = 1.0
	nearHalte = 2.0 // inside both, halte is nearer
	inDepo    = 3.0
)

func newTestUsecase() (*Usecase, *fakeGeofenceRepo) {
	geofences := &fakeGeofenceRepo{answer: map[float64][]entity.Geofence{
		inHalte:   {halte},
		nearHalte: {halte, depo},
		inDepo:    {depo},
	}}
	return NewUsecase(geofences, newFakeStateRepo(), &fakeTx{}), geofences
}

// move returns the IDs entered and exited, 0 for none.
func move(t *testing.T, u *Usecase, vehicleID string, lat float64, ts int64) (in, out int64, stale bool) {
	t.Helper()
	entered, exitedID, stale, err := u.transition(context.Background(), entity.VehicleLocation{VehicleID: vehicleID, Latitude: lat, Timestamp: ts})
	if err != nil {
		t.Fatal(err)
	}
	if entered != nil {
		in = entered.ID
	}
	if exitedID != nil {
		out = *exitedID
	}
	return in, out, stale
}

func TestEntryAndExit(t *testing.T) {
	u, _ := newTestUsecase()

	steps := []struct {
		lat     float64
		in, out int64
	}{
		{outside, 0, 0},
		{inHalte, 1, 0},   // enters halte
		{inHalte, 0, 0},   // stays
		{outside, 0, 1},   // leaves halte
		{outside, 0, 0},   // stays out
		{inDepo, 2, 0},    // enters depo
		{nearHalte, 1, 2}, // halte is nearer: leaves depo, enters halte
		{nearHalte, 0, 0}, // stays at halte
		{inDepo, 2, 1},    // leaves halte, back to depo
		{outside, 0, 2},
	}
	for i, s := range steps {
		in, out, _ := move(t, u, "B1", s.lat, int64(i+1))
		if in != s.in || out != s.out {
			t.Fatalf("step %d: entered %d exited %d, want %d and %d", i, in, out, s.in, s.out)
		}
	}
}

func TestFirstLocationInsideIsAnEntry(t *testing.T) {
	u, _ := newTestUsecase()
	if in, _, _ := move(t, u, "B1", nearHalte, 1); in != halte.ID {
		t.Fatalf("entered %d, want the nearest, halte", in)
	}
}

func TestVehiclesAreSeparate(t *testing.T) {
	u, _ := newTestUsecase()
	move(t, u, "B1", inHalte, 1)
	if in, _, _ := move(t, u, "B2", inHalte, 1); in != halte.ID {
		t.Fatalf("B2 entering after B1: entered %d, want halte", in)
	}
}

func TestLateLocationIsSkipped(t *testing.T) {
	u, _ := newTestUsecase()

	move(t, u, "B1", inHalte, 10)
	if _, out, stale := move(t, u, "B1", outside, 5); !stale || out != 0 {
		t.Fatalf("late location: stale %v exited %d, want stale and no exit", stale, out)
	}
	if in, _, _ := move(t, u, "B1", inHalte, 11); in != 0 {
		t.Fatalf("still at halte after the late location, but entered %d again", in)
	}
}

func TestSameTimestampIsProcessed(t *testing.T) {
	u, _ := newTestUsecase()
	move(t, u, "B1", outside, 10)
	if in, _, stale := move(t, u, "B1", inHalte, 10); stale || in != halte.ID {
		t.Fatalf("same timestamp: stale %v entered %d, want halte", stale, in)
	}
}

func TestDetectEntryReturnsLookupError(t *testing.T) {
	u, geofences := newTestUsecase()
	geofences.err = errors.New("db down")

	if err := u.DetectEntry(context.Background(), entity.VehicleLocation{VehicleID: "B1"}); err == nil {
		t.Fatal("want an error when the geofence lookup fails")
	}
}
