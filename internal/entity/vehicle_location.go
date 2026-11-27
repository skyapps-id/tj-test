package entity

// VehicleLocation is one GPS report of a vehicle.
type VehicleLocation struct {
	VehicleID string
	Latitude  float64
	Longitude float64
	// Timestamp is Unix seconds.
	Timestamp int64
}
