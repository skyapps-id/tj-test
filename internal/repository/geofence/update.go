package geofence

import (
	"context"

	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/repository/model"
)

// Update replaces every editable field and returns the stored row, so
// created_at and updated_at come from the database.
func (r *Repository) Update(ctx context.Context, geofence *entity.Geofence) error {
	var m model.Geofence
	res := r.db.WithContext(ctx).
		Model(&m).
		Clauses(returningAll).
		Where("id = ?", geofence.ID).
		Updates(map[string]interface{}{
			"name":          geofence.Name,
			"latitude":      geofence.Latitude,
			"longitude":     geofence.Longitude,
			"radius_meters": geofence.RadiusMeters,
			"updated_at":    gorm.Expr("now()"),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	*geofence = *m.ToEntity()
	return nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	res := r.db.WithContext(ctx).Delete(&model.Geofence{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
