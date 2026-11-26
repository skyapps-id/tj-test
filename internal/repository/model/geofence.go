package model

import (
	"time"

	"github.com/skyapps-id/tj-test/internal/entity"
)

type Geofence struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	Name         string    `gorm:"type:varchar(100);not null"`
	Latitude     float64   `gorm:"type:double precision;not null"`
	Longitude    float64   `gorm:"type:double precision;not null"`
	RadiusMeters float64   `gorm:"type:double precision;not null"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`
}

func (Geofence) TableName() string { return "geofences" }

func (g *Geofence) ToEntity() *entity.Geofence {
	return &entity.Geofence{
		ID:           g.ID,
		Name:         g.Name,
		Latitude:     g.Latitude,
		Longitude:    g.Longitude,
		RadiusMeters: g.RadiusMeters,
		CreatedAt:    g.CreatedAt,
		UpdatedAt:    g.UpdatedAt,
	}
}

func ToGeofenceModel(e *entity.Geofence) *Geofence {
	return &Geofence{
		ID:           e.ID,
		Name:         e.Name,
		Latitude:     e.Latitude,
		Longitude:    e.Longitude,
		RadiusMeters: e.RadiusMeters,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
	}
}
