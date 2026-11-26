package geofence

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

func (u *Usecase) List(ctx context.Context) ([]entity.Geofence, error) {
	geofences, err := u.geofenceRepo.FindAll(ctx)
	if err != nil {
		logger.ErrorCtx(ctx, "failed to list geofences", "error", err)
		return nil, apperror.New(apperror.InternalError, "failed to list geofences")
	}
	return geofences, nil
}

func (u *Usecase) Get(ctx context.Context, id int64) (*entity.Geofence, error) {
	geofence, err := u.geofenceRepo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.New(apperror.GeofenceNotFound, "geofence not found")
	}
	if err != nil {
		logger.ErrorCtx(ctx, "failed to find geofence", "id", id, "error", err)
		return nil, apperror.New(apperror.InternalError, "failed to get geofence")
	}
	return geofence, nil
}
