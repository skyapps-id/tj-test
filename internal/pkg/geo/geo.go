// Package geo holds the distance math shared by the geofence check and the
// bus emulator.
package geo

import "math"

const earthRadiusMeters = 6371000

type Point struct {
	Latitude  float64
	Longitude float64
}

// DistanceMeters is the great-circle distance between a and b (haversine).
func DistanceMeters(a, b Point) float64 {
	lat1 := toRad(a.Latitude)
	lat2 := toRad(b.Latitude)
	dLat := lat2 - lat1
	dLon := toRad(b.Longitude - a.Longitude)

	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadiusMeters * math.Asin(math.Sqrt(h))
}

// Interpolate returns the point at fraction t (0..1) of the way from a to b.
// Linear in degrees, which is accurate enough over a few hundred meters.
func Interpolate(a, b Point, t float64) Point {
	return Point{
		Latitude:  a.Latitude + (b.Latitude-a.Latitude)*t,
		Longitude: a.Longitude + (b.Longitude-a.Longitude)*t,
	}
}

func toRad(deg float64) float64 { return deg * math.Pi / 180 }
