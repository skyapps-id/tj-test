package main

import (
	"testing"

	"github.com/skyapps-id/tj-test/internal/pkg/geo"
)

func TestPathPassesThroughSeedGeofence(t *testing.T) {
	seed := geo.Point{Latitude: -6.2088, Longitude: 106.8456}
	path := buildPath(route, 30)

	inside := 0
	for _, p := range path {
		if geo.DistanceMeters(p, seed) <= 50 {
			inside++
		}
	}
	if inside == 0 {
		t.Fatal("no path point within 50 m of the seed geofence")
	}
	// The bus must also be outside the geofence somewhere, or there is no entry.
	if inside == len(path) {
		t.Fatal("every path point is inside the geofence")
	}
}

func TestPathStepsAreSmallerThanGeofence(t *testing.T) {
	path := buildPath(route, 30)
	for i := 1; i < len(path); i++ {
		if d := geo.DistanceMeters(path[i-1], path[i]); d > 30.5 {
			t.Fatalf("step %d is %.1f m, want <= 30 m", i, d)
		}
	}
}

func TestBusPingPongs(t *testing.T) {
	b := newBus("B1", 3, 0)
	var got []int
	for i := 0; i < 6; i++ {
		got = append(got, b.index)
		b.advance()
	}
	want := []int{0, 1, 2, 1, 0, 1}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("indexes = %v, want %v", got, want)
		}
	}
}

func TestRound6(t *testing.T) {
	cases := map[float64]float64{
		-6.20880049: -6.2088,
		106.8456004: 106.8456,
		-6.2088005:  -6.208801,
		0:           0,
	}
	for in, want := range cases {
		if got := round6(in); got != want {
			t.Fatalf("round6(%v) = %v, want %v", in, got, want)
		}
	}
}
