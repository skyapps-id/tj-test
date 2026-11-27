package model

import "github.com/skyapps-id/tj-test/internal/entity"

type VehicleIDParam struct {
	VehicleID string `json:"vehicle_id" validate:"required,max=32"`
}

// VehicleHistoryQuery holds ?start=&end= in Unix seconds, both inclusive.
// Pointers tell a missing parameter apart from 0.
type VehicleHistoryQuery struct {
	VehicleIDParam
	Start *int64 `json:"start" validate:"required,gte=0"`
	End   *int64 `json:"end" validate:"required,gte=0"`
}

// VehicleLocationResponse is the shape the test spec shows, returned without
// the {"data": ...} envelope.
type VehicleLocationResponse struct {
	VehicleID string  `json:"vehicle_id" example:"B1234XYZ"`
	Latitude  float64 `json:"latitude" example:"-6.2088"`
	Longitude float64 `json:"longitude" example:"106.8456"`
	Timestamp int64   `json:"timestamp" example:"1715003456"`
}

func ToVehicleLocationResponse(l *entity.VehicleLocation) VehicleLocationResponse {
	return VehicleLocationResponse{
		VehicleID: l.VehicleID,
		Latitude:  l.Latitude,
		Longitude: l.Longitude,
		Timestamp: l.Timestamp,
	}
}

func ToVehicleLocationResponses(ls []entity.VehicleLocation) []VehicleLocationResponse {
	out := make([]VehicleLocationResponse, len(ls))
	for i := range ls {
		out[i] = ToVehicleLocationResponse(&ls[i])
	}
	return out
}
