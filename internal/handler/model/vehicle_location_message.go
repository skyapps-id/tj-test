package model

import "github.com/skyapps-id/tj-test/internal/entity"

type VehicleLocationMessage struct {
	VehicleID string   `json:"vehicle_id" validate:"required,max=32"`
	Latitude  *float64 `json:"latitude" validate:"required,min=-90,max=90"`
	Longitude *float64 `json:"longitude" validate:"required,min=-180,max=180"`
	Timestamp *int64   `json:"timestamp" validate:"required,gt=0"`
}

func (m VehicleLocationMessage) ToEntity() entity.VehicleLocation {
	return entity.VehicleLocation{
		VehicleID: m.VehicleID,
		Latitude:  *m.Latitude,
		Longitude: *m.Longitude,
		Timestamp: *m.Timestamp,
	}
}
