package model

// GeofenceAlertMessage is the payload on queue geofence_alerts.
type GeofenceAlertMessage struct {
	VehicleID string                 `json:"vehicle_id" validate:"required,max=32"`
	Event     string                 `json:"event" validate:"required,eq=geofence_entry"`
	Location  *GeofenceAlertLocation `json:"location" validate:"required"`
	Timestamp *int64                 `json:"timestamp" validate:"required,gt=0"`
}

type GeofenceAlertLocation struct {
	Latitude  *float64 `json:"latitude" validate:"required,min=-90,max=90"`
	Longitude *float64 `json:"longitude" validate:"required,min=-180,max=180"`
}
