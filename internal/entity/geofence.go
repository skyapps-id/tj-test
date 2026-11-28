package entity

import "time"

const DefaultGeofenceRadiusMeters = 50

type Geofence struct {
	ID           int64
	Name         string
	Latitude     float64
	Longitude    float64
	RadiusMeters float64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type GeofenceRequest struct {
	Name         string
	Latitude     float64
	Longitude    float64
	RadiusMeters float64
}
