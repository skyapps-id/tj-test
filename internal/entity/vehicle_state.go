package entity

type VehicleState struct {
	VehicleID     string
	LastTimestamp int64
	GeofenceID    *int64
	EnteredAt     *int64
}
