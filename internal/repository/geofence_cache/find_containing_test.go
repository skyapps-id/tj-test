package geofence_cache

import (
	"context"
	"math/rand"
	"sort"
	"testing"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/geo"
)

// bruteForce is the reference: check every geofence, nearest first.
func bruteForce(geofences []entity.Geofence, lat, lon float64) []int64 {
	type hit struct {
		id int64
		d  float64
	}
	var hits []hit
	p := geo.Point{Latitude: lat, Longitude: lon}
	for _, g := range geofences {
		if d := geo.DistanceMeters(p, geo.Point{Latitude: g.Latitude, Longitude: g.Longitude}); d <= g.RadiusMeters {
			hits = append(hits, hit{g.ID, d})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].d != hits[j].d {
			return hits[i].d < hits[j].d
		}
		return hits[i].id < hits[j].id
	})
	ids := make([]int64, len(hits))
	for i, h := range hits {
		ids[i] = h.id
	}
	return ids
}

func ids(gs []entity.Geofence) []int64 {
	out := make([]int64, len(gs))
	for i, g := range gs {
		out[i] = g.ID
	}
	return out
}

func equal(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestFindContainingSeed(t *testing.T) {
	seed := entity.Geofence{ID: 1, Latitude: -6.2088, Longitude: 106.8456, RadiusMeters: 50}
	c, _ := loaded(t, seed)
	ctx := context.Background()

	// 0.00044 degrees of latitude is ~48.9 m, 0.00046 is ~51.2 m.
	for _, tc := range []struct {
		name string
		dLat float64
		want int
	}{
		{"center", 0, 1},
		{"49 m", 0.00044, 1},
		{"51 m", 0.00046, 0},
		{"1 km", 0.009, 0},
	} {
		got, _ := c.FindContaining(ctx, seed.Latitude+tc.dLat, seed.Longitude)
		if len(got) != tc.want {
			t.Fatalf("%s: %d geofences, want %d", tc.name, len(got), tc.want)
		}
	}
}

func TestFindContainingNearestFirst(t *testing.T) {
	c, _ := loaded(t,
		entity.Geofence{ID: 1, Latitude: -6.2090, Longitude: 106.8456, RadiusMeters: 500},
		entity.Geofence{ID: 2, Latitude: -6.2088, Longitude: 106.8456, RadiusMeters: 500},
		entity.Geofence{ID: 3, Latitude: -6.2095, Longitude: 106.8456, RadiusMeters: 500},
	)
	got, _ := c.FindContaining(context.Background(), -6.2088, 106.8456)
	if want := []int64{2, 1, 3}; !equal(ids(got), want) {
		t.Fatalf("order = %v, want %v", ids(got), want)
	}
}

// A geofence straddling a cell corner must be found from every side.
func TestFindContainingAcrossCellCorner(t *testing.T) {
	// -6.21 and 106.85 are both multiples of the 0.01 degree cell size.
	g := entity.Geofence{ID: 1, Latitude: -6.21, Longitude: 106.85, RadiusMeters: 50}
	c, _ := loaded(t, g)
	ctx := context.Background()

	d := 0.0002 // ~22 m
	for _, p := range [][2]float64{{-d, -d}, {-d, d}, {d, -d}, {d, d}} {
		got, _ := c.FindContaining(ctx, g.Latitude+p[0], g.Longitude+p[1])
		if len(got) != 1 {
			t.Fatalf("offset %v: %d geofences, want 1", p, len(got))
		}
	}
}

// The grid must return exactly what checking every geofence returns.
func TestFindContainingMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	// Geofences over a ~10 km square of Jakarta, radius 20 m to 3 km.
	var geofences []entity.Geofence
	for i := 1; i <= 300; i++ {
		geofences = append(geofences, entity.Geofence{
			ID:           int64(i),
			Latitude:     -6.25 + rng.Float64()*0.1,
			Longitude:    106.80 + rng.Float64()*0.1,
			RadiusMeters: 20 + rng.Float64()*2980,
		})
	}
	c, _ := loaded(t, geofences...)
	ctx := context.Background()

	for i := 0; i < 5000; i++ {
		lat := -6.26 + rng.Float64()*0.12
		lon := 106.79 + rng.Float64()*0.12
		got, _ := c.FindContaining(ctx, lat, lon)
		if want := bruteForce(geofences, lat, lon); !equal(ids(got), want) {
			t.Fatalf("point (%v, %v): grid %v, brute force %v", lat, lon, ids(got), want)
		}
	}
}

func TestFindContainingFollowsWrites(t *testing.T) {
	ctx := context.Background()
	c, _ := loaded(t)

	g := &entity.Geofence{Latitude: -6.2088, Longitude: 106.8456, RadiusMeters: 50}
	if err := c.Create(ctx, g); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.FindContaining(ctx, -6.2088, 106.8456); len(got) != 1 {
		t.Fatal("not found after create")
	}

	// Move it 1 km away: the old point no longer matches.
	g.Latitude = -6.2178
	if err := c.Update(ctx, g); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.FindContaining(ctx, -6.2088, 106.8456); len(got) != 0 {
		t.Fatal("still found at the old point after update")
	}
	if got, _ := c.FindContaining(ctx, -6.2178, 106.8456); len(got) != 1 {
		t.Fatal("not found at the new point after update")
	}

	if err := c.Delete(ctx, g.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := c.FindContaining(ctx, -6.2178, 106.8456); len(got) != 0 {
		t.Fatal("found after delete")
	}
}

func BenchmarkFindContaining(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	repo := newFakeRepo()
	for i := 1; i <= 10000; i++ {
		repo.rows[int64(i)] = entity.Geofence{
			ID: int64(i), Latitude: -6.4 + rng.Float64()*0.4, Longitude: 106.6 + rng.Float64()*0.4, RadiusMeters: 50,
		}
	}
	c := New(repo)
	if err := c.Load(context.Background()); err != nil {
		b.Fatal(err)
	}
	ctx := context.Background()
	for b.Loop() {
		_, _ = c.FindContaining(ctx, -6.2088, 106.8456)
	}
}
