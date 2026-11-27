package vehicle_location

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/repository/model"
)

// FindLatest orders by the reported timestamp, not by insert order, so a
// late message cannot become the latest location.
func (r *Repository) FindLatest(ctx context.Context, vehicleID string) (*entity.VehicleLocation, error) {
	var m model.VehicleLocation
	if err := r.db.WithContext(ctx).
		Where("vehicle_id = ?", vehicleID).
		Order("timestamp DESC").
		Order("id DESC").
		First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *Repository) FindHistory(ctx context.Context, vehicleID string, start, end int64) ([]entity.VehicleLocation, error) {
	var models []model.VehicleLocation
	if err := r.db.WithContext(ctx).
		Where("vehicle_id = ? AND timestamp BETWEEN ? AND ?", vehicleID, start, end).
		Order("timestamp ASC").
		Order("id ASC").
		Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]entity.VehicleLocation, len(models))
	for i := range models {
		result[i] = *models[i].ToEntity()
	}
	return result, nil
}
