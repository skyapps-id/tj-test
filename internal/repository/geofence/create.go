package geofence

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/repository/model"
)

func (r *Repository) Create(ctx context.Context, geofence *entity.Geofence) error {
	m := model.ToGeofenceModel(geofence)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	*geofence = *m.ToEntity()
	return nil
}
