package geofence

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/repository/model"
)

func (r *Repository) FindByID(ctx context.Context, id int64) (*entity.Geofence, error) {
	var m model.Geofence
	if err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&m).Error; err != nil {
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *Repository) FindAll(ctx context.Context) ([]entity.Geofence, error) {
	var models []model.Geofence
	if err := r.db.WithContext(ctx).
		Order("id ASC").
		Find(&models).Error; err != nil {
		return nil, err
	}
	result := make([]entity.Geofence, len(models))
	for i := range models {
		result[i] = *models[i].ToEntity()
	}
	return result, nil
}
