package geofence

import (
	"context"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

func (u *Usecase) Create(ctx context.Context, req entity.GeofenceRequest) (*entity.Geofence, error) {
	geofence := &entity.Geofence{
		Name:         req.Name,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		RadiusMeters: radiusOrDefault(req.RadiusMeters),
	}
	if err := u.geofenceRepo.Create(ctx, geofence); err != nil {
		logger.ErrorCtx(ctx, "failed to create geofence", "error", err)
		return nil, apperror.New(apperror.InternalError, "failed to create geofence")
	}
	logger.InfoCtx(ctx, "geofence created", "id", geofence.ID, "name", geofence.Name)
	return geofence, nil
}

func radiusOrDefault(r float64) float64 {
	if r <= 0 {
		return entity.DefaultGeofenceRadiusMeters
	}
	return r
}
