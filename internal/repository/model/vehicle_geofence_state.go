package model

type VehicleState struct {
	VehicleID     string `gorm:"primaryKey;type:varchar(32)"`
	LastTimestamp int64  `gorm:"not null"`
	GeofenceID    *int64
	EnteredAt     *int64
}

func (VehicleState) TableName() string { return "vehicle_states" }
