package geofence

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

func (u *Usecase) Update(ctx context.Context, id int64, req entity.GeofenceRequest) (*entity.Geofence, error) {
	geofence := &entity.Geofence{
		ID:           id,
		Name:         strings.TrimSpace(req.Name),
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		RadiusMeters: radiusOrDefault(req.RadiusMeters),
	}
	err := u.geofenceRepo.Update(ctx, geofence)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.New(apperror.GeofenceNotFound, "geofence not found")
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, errAlreadyExists()
	}
	if err != nil {
		logger.ErrorCtx(ctx, "failed to update geofence", "id", id, "error", err)
		return nil, apperror.New(apperror.InternalError, "failed to update geofence")
	}
	logger.InfoCtx(ctx, "geofence updated", "id", geofence.ID, "name", geofence.Name)
	return geofence, nil
}

func (u *Usecase) Delete(ctx context.Context, id int64) error {
	err := u.geofenceRepo.Delete(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperror.New(apperror.GeofenceNotFound, "geofence not found")
	}
	if err != nil {
		logger.ErrorCtx(ctx, "failed to delete geofence", "id", id, "error", err)
		return apperror.New(apperror.InternalError, "failed to delete geofence")
	}
	logger.InfoCtx(ctx, "geofence deleted", "id", id)
	return nil
}
