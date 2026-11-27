package geo

import (
	"math"
	"testing"
)

func TestDistanceMeters(t *testing.T) {
	tests := []struct {
		name    string
		a, b    Point
		want    float64
		epsilon float64
	}{
		{"same point", Point{-6.2088, 106.8456}, Point{-6.2088, 106.8456}, 0, 0.001},
		// One degree of latitude is ~111.195 km on a 6371 km sphere.
		{"one degree latitude", Point{0, 0}, Point{1, 0}, 111195, 1},
		// 0.00045 degrees of latitude is ~50 m: the geofence radius.
		{"about 50 m", Point{-6.2088, 106.8456}, Point{-6.20835, 106.8456}, 50.04, 0.1},
		// Cross-checked with an independent haversine in Python.
		{"seed to Sarinah", Point{-6.2088, 106.8456}, Point{-6.1875, 106.8234}, 3410.595, 0.01},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DistanceMeters(tt.a, tt.b)
			if math.Abs(got-tt.want) > tt.epsilon {
				t.Fatalf("DistanceMeters = %.3f, want %.3f ± %.3f", got, tt.want, tt.epsilon)
			}
			if back := DistanceMeters(tt.b, tt.a); math.Abs(back-got) > 1e-9 {
				t.Fatalf("not symmetric: %.6f vs %.6f", got, back)
			}
		})
	}
}

func TestInterpolate(t *testing.T) {
	a, b := Point{0, 0}, Point{2, 4}
	if got := Interpolate(a, b, 0.5); got != (Point{1, 2}) {
		t.Fatalf("midpoint = %+v", got)
	}
	if got := Interpolate(a, b, 0); got != a {
		t.Fatalf("t=0 = %+v", got)
	}
	if got := Interpolate(a, b, 1); got != b {
		t.Fatalf("t=1 = %+v", got)
	}
}
