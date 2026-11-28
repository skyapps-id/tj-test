package entity

type VehicleState struct {
	VehicleID     string
	LastTimestamp int64
	// GeofenceID is the geofence the vehicle is in, nil when none.
	GeofenceID *int64
	EnteredAt  *int64
}
