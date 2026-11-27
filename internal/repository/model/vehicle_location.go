package model

import "github.com/skyapps-id/tj-test/internal/entity"

type VehicleLocation struct {
	ID        int64   `gorm:"primaryKey;autoIncrement"`
	VehicleID string  `gorm:"type:varchar(32);not null"`
	Latitude  float64 `gorm:"type:double precision;not null"`
	Longitude float64 `gorm:"type:double precision;not null"`
	Timestamp int64   `gorm:"column:timestamp;not null"`
}

func (VehicleLocation) TableName() string { return "vehicle_locations" }

func (v *VehicleLocation) ToEntity() *entity.VehicleLocation {
	return &entity.VehicleLocation{
		VehicleID: v.VehicleID,
		Latitude:  v.Latitude,
		Longitude: v.Longitude,
		Timestamp: v.Timestamp,
	}
}

func ToVehicleLocationModel(e *entity.VehicleLocation) *VehicleLocation {
	return &VehicleLocation{
		VehicleID: e.VehicleID,
		Latitude:  e.Latitude,
		Longitude: e.Longitude,
		Timestamp: e.Timestamp,
	}
}
