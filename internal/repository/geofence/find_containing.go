package geofence

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/repository/model"
)

// findContainingSQL computes the haversine distance in meters on a sphere of
// radius 6371000 m, the same formula as pkg/geo, so the database and the cache
// agree. Plain SQL: no PostGIS needed.
const findContainingSQL = `
SELECT id, name, latitude, longitude, radius_meters, created_at, updated_at
FROM (
	SELECT *,
		2 * 6371000 * asin(sqrt(
			power(sin(radians(latitude - @lat) / 2), 2) +
			cos(radians(@lat)) * cos(radians(latitude)) *
			power(sin(radians(longitude - @lon) / 2), 2)
		)) AS distance
	FROM geofences
) g
WHERE distance <= radius_meters
ORDER BY distance, id`

func (r *Repository) FindContaining(ctx context.Context, latitude, longitude float64) ([]entity.Geofence, error) {
	var models []model.Geofence
	if err := r.db.WithContext(ctx).
		Raw(findContainingSQL, map[string]interface{}{"lat": latitude, "lon": longitude}).
		Scan(&models).Error; err != nil {
		return nil, err
	}
	result := make([]entity.Geofence, len(models))
	for i := range models {
		result[i] = *models[i].ToEntity()
	}
	return result, nil
}
