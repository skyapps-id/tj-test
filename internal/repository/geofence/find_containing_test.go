package geofence

import (
	"context"
	"math/rand"
	"os"
	"sort"
	"testing"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/driver"
	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/geo"
)

// TestFindContainingSQLMatchesGo checks that the SQL haversine agrees with
// pkg/geo, which the cache uses. It needs PostgreSQL with migrations applied:
//
//	DB_INTEGRATION=1 go test ./internal/repository/geofence/
//
// Everything runs in a transaction that is rolled back, so existing rows are
// left alone.
func TestFindContainingSQLMatchesGo(t *testing.T) {
	if os.Getenv("DB_INTEGRATION") != "1" {
		t.Skip("set DB_INTEGRATION=1 to run against PostgreSQL")
	}
	db, err := driver.NewPostgresDB(config.Load())
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	defer tx.Rollback()
	// Only the rows inserted below take part.
	if err := tx.Exec("DELETE FROM geofences").Error; err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(tx)
	ctx := context.Background()
	rng := rand.New(rand.NewSource(1))

	var stored []entity.Geofence
	for i := 0; i < 200; i++ {
		g := &entity.Geofence{
			Name:         "t" + string(rune('A'+i%26)) + string(rune('a'+i/26)),
			Latitude:     -6.25 + rng.Float64()*0.1,
			Longitude:    106.80 + rng.Float64()*0.1,
			RadiusMeters: 20 + rng.Float64()*2980,
		}
		if err := repo.Create(ctx, g); err != nil {
			t.Fatal(err)
		}
		stored = append(stored, *g)
	}

	for i := 0; i < 300; i++ {
		lat := -6.26 + rng.Float64()*0.12
		lon := 106.79 + rng.Float64()*0.12
		got, err := repo.FindContaining(ctx, lat, lon)
		if err != nil {
			t.Fatal(err)
		}
		if want := goContaining(stored, lat, lon); !sameIDs(got, want) {
			t.Fatalf("point (%v, %v): sql %v, go %v", lat, lon, idsOf(got), want)
		}
	}
}

func goContaining(gs []entity.Geofence, lat, lon float64) []int64 {
	type hit struct {
		id int64
		d  float64
	}
	var hits []hit
	p := geo.Point{Latitude: lat, Longitude: lon}
	for _, g := range gs {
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
	out := make([]int64, len(hits))
	for i, h := range hits {
		out[i] = h.id
	}
	return out
}

func idsOf(gs []entity.Geofence) []int64 {
	out := make([]int64, len(gs))
	for i, g := range gs {
		out[i] = g.ID
	}
	return out
}

func sameIDs(gs []entity.Geofence, want []int64) bool {
	got := idsOf(gs)
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
