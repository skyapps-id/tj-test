package geofence

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/ports/repository"
)

// fakeRepo answers FindContaining from a fixed answer per latitude, so the
// tests control what "inside" means without any geometry.
type fakeRepo struct {
	repository.GeofenceRepository
	mu     sync.Mutex
	answer map[float64][]entity.Geofence
	err    error
}

func (r *fakeRepo) FindContaining(_ context.Context, lat, _ float64) ([]entity.Geofence, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.answer[lat], r.err
}

var (
	halte = entity.Geofence{ID: 1, Name: "halte"}
	depo  = entity.Geofence{ID: 2, Name: "depo"}
)

// Latitudes the fake maps to a set of geofences.
const (
	outside   = 0.0
	inHalte   = 1.0
	inBoth    = 2.0
	inDepo    = 3.0
	repoError = 9.0
)

func newTestUsecase() (*Usecase, *fakeRepo) {
	repo := &fakeRepo{answer: map[float64][]entity.Geofence{
		inHalte: {halte},
		inBoth:  {halte, depo},
		inDepo:  {depo},
	}}
	return NewUsecase(repo), repo
}

// step moves the vehicle to lat and returns the IDs it entered and exited.
func step(t *testing.T, u *Usecase, vehicleID string, lat float64) (in, out []int64) {
	t.Helper()
	containing, err := u.geofenceRepo.FindContaining(context.Background(), lat, 0)
	if err != nil {
		t.Fatal(err)
	}
	entered, exited := u.state.update(vehicleID, containing)
	for _, g := range entered {
		in = append(in, g.ID)
	}
	for _, g := range exited {
		out = append(out, g.ID)
	}
	return in, out
}

func entered(t *testing.T, u *Usecase, vehicleID string, lat float64) []int64 {
	t.Helper()
	in, _ := step(t, u, vehicleID, lat)
	return in
}

func TestEntryOnlyWhenComingIn(t *testing.T) {
	u, _ := newTestUsecase()

	steps := []struct {
		lat  float64
		want []int64
	}{
		{outside, nil},
		{inHalte, []int64{1}}, // enters
		{inHalte, nil},        // stays: no event
		{inHalte, nil},
		{outside, nil},        // leaves
		{inHalte, []int64{1}}, // enters again
	}
	for i, s := range steps {
		got := entered(t, u, "B1", s.lat)
		if len(got) != len(s.want) || (len(got) == 1 && got[0] != s.want[0]) {
			t.Fatalf("step %d: entered %v, want %v", i, got, s.want)
		}
	}
}

func TestFirstLocationInsideIsAnEntry(t *testing.T) {
	u, _ := newTestUsecase()
	if got := entered(t, u, "B1", inHalte); len(got) != 1 {
		t.Fatalf("entered %v, want [1]", got)
	}
}

func TestOverlappingGeofences(t *testing.T) {
	u, _ := newTestUsecase()

	if got := entered(t, u, "B1", inHalte); len(got) != 1 || got[0] != 1 {
		t.Fatalf("into halte: %v", got)
	}
	// Moving into the overlap enters only depo: halte was already entered.
	if got := entered(t, u, "B1", inBoth); len(got) != 1 || got[0] != 2 {
		t.Fatalf("into overlap: %v, want [2]", got)
	}
	// Leaving halte while staying in depo raises nothing.
	if got := entered(t, u, "B1", inDepo); len(got) != 0 {
		t.Fatalf("halte -> depo only: %v, want none", got)
	}
}

func TestVehiclesAreSeparate(t *testing.T) {
	u, _ := newTestUsecase()

	entered(t, u, "B1", inHalte)
	if got := entered(t, u, "B2", inHalte); len(got) != 1 {
		t.Fatalf("B2 entering after B1: %v, want [1]", got)
	}
}

func TestDetectEntryReturnsRepoError(t *testing.T) {
	u, repo := newTestUsecase()
	repo.err = errors.New("boom")

	err := u.DetectEntry(context.Background(), entity.VehicleLocation{VehicleID: "B1", Latitude: repoError})
	if err == nil {
		t.Fatal("want an error when the geofence lookup fails")
	}
}

func TestDetectEntryUsesTheLocation(t *testing.T) {
	u, _ := newTestUsecase()
	ctx := context.Background()

	for _, lat := range []float64{outside, inHalte, inHalte} {
		if err := u.DetectEntry(ctx, entity.VehicleLocation{VehicleID: "B1", Latitude: lat, Timestamp: 1}); err != nil {
			t.Fatal(err)
		}
	}
	// The state DetectEntry left behind: B1 is in halte.
	if got := entered(t, u, "B1", inHalte); len(got) != 0 {
		t.Fatalf("after DetectEntry into halte, re-entering raised %v", got)
	}
}

func TestConcurrentVehicles(t *testing.T) {
	u, _ := newTestUsecase()
	ctx := context.Background()

	var wg sync.WaitGroup
	for v := 0; v < 20; v++ {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				lat := outside
				if i%2 == 1 {
					lat = inHalte
				}
				_ = u.DetectEntry(ctx, entity.VehicleLocation{VehicleID: id, Latitude: lat})
			}
		}(string(rune('A' + v)))
	}
	wg.Wait()
}

func TestExitWhenLeaving(t *testing.T) {
	u, _ := newTestUsecase()

	steps := []struct {
		lat     float64
		in, out []int64
	}{
		{outside, nil, nil},
		{inHalte, []int64{1}, nil},   // OUT -> IN
		{inHalte, nil, nil},          // stays IN
		{outside, nil, []int64{1}},   // IN -> OUT
		{outside, nil, nil},          // stays OUT
		{inBoth, []int64{1, 2}, nil}, // into both
		{inDepo, nil, []int64{1}},    // leaves halte, stays in depo
	}
	for i, s := range steps {
		in, out := step(t, u, "B1", s.lat)
		if !sameSet(in, s.in) || !sameSet(out, s.out) {
			t.Fatalf("step %d: in %v out %v, want in %v out %v", i, in, out, s.in, s.out)
		}
	}
}

func sameSet(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[int64]bool{}
	for _, x := range a {
		seen[x] = true
	}
	for _, x := range b {
		if !seen[x] {
			return false
		}
	}
	return true
}
