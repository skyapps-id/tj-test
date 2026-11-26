package model

import "github.com/skyapps-id/tj-test/internal/entity"

// GeofenceRequest is the body of create and update. Coordinates are pointers
// so a missing field is told apart from 0.
type GeofenceRequest struct {
	Name      string   `json:"name" validate:"required,min=1,max=100" example:"Halte Sarinah"`
	Latitude  *float64 `json:"latitude" validate:"required,min=-90,max=90" example:"-6.1875"`
	Longitude *float64 `json:"longitude" validate:"required,min=-180,max=180" example:"106.8234"`
	// RadiusMeters defaults to 50 when omitted.
	RadiusMeters *float64 `json:"radius_meters" validate:"omitempty,gt=0,max=10000" example:"50"`
}

func (r GeofenceRequest) ToEntity() entity.GeofenceRequest {
	out := entity.GeofenceRequest{Name: r.Name}
	if r.Latitude != nil {
		out.Latitude = *r.Latitude
	}
	if r.Longitude != nil {
		out.Longitude = *r.Longitude
	}
	if r.RadiusMeters != nil {
		out.RadiusMeters = *r.RadiusMeters
	}
	return out
}

type GeofenceResponse struct {
	ID           int64   `json:"id" example:"2"`
	Name         string  `json:"name" example:"Halte Sarinah"`
	Latitude     float64 `json:"latitude" example:"-6.1875"`
	Longitude    float64 `json:"longitude" example:"106.8234"`
	RadiusMeters float64 `json:"radius_meters" example:"50"`
	CreatedAt    string  `json:"created_at" example:"2026-11-26T08:00:00Z"`
	UpdatedAt    string  `json:"updated_at" example:"2026-11-26T08:00:00Z"`
}

func ToGeofenceResponse(g *entity.Geofence) GeofenceResponse {
	return GeofenceResponse{
		ID:           g.ID,
		Name:         g.Name,
		Latitude:     g.Latitude,
		Longitude:    g.Longitude,
		RadiusMeters: g.RadiusMeters,
		CreatedAt:    formatTime(g.CreatedAt),
		UpdatedAt:    formatTime(g.UpdatedAt),
	}
}

func ToGeofenceResponses(gs []entity.Geofence) []GeofenceResponse {
	out := make([]GeofenceResponse, len(gs))
	for i := range gs {
		out[i] = ToGeofenceResponse(&gs[i])
	}
	return out
}
