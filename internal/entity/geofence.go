package entity

import "time"

// DefaultGeofenceRadiusMeters is the radius the test spec asks for.
const DefaultGeofenceRadiusMeters = 50

// Geofence is a circle: a point and a radius in meters.
type Geofence struct {
	ID           int64
	Name         string
	Latitude     float64
	Longitude    float64
	RadiusMeters float64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// GeofenceRequest is the input of create and update: update replaces every field.
type GeofenceRequest struct {
	Name         string
	Latitude     float64
	Longitude    float64
	RadiusMeters float64
}
