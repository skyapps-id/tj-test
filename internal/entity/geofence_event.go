package entity

type GeofenceEvent struct {
	VehicleID string
	Event     string
	Latitude  float64
	Longitude float64
	Timestamp int64
}
