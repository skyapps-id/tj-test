package geofence

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/skyapps-id/tj-test/internal/handler/model"
	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
	pkgValidator "github.com/skyapps-id/tj-test/internal/pkg/validator"
	"github.com/skyapps-id/tj-test/internal/ports/usecase"
)

type GeofenceHandler struct {
	geofenceUC usecase.GeofenceUsecase
}

func NewGeofenceHandler(geofenceUC usecase.GeofenceUsecase) *GeofenceHandler {
	return &GeofenceHandler{geofenceUC: geofenceUC}
}

func parseID(c *fiber.Ctx) (int64, error) {
	id, err := c.ParamsInt("id")
	if err != nil || id <= 0 {
		return 0, apperror.New(apperror.InvalidRequest, "id must be a positive integer")
	}
	return int64(id), nil
}

func parseBody(c *fiber.Ctx) (model.GeofenceRequest, error) {
	var req model.GeofenceRequest
	if err := c.BodyParser(&req); err != nil {
		return req, apperror.New(apperror.InvalidRequest, "invalid request body")
	}
	// Trim first so a name of only spaces fails "required".
	req.Name = strings.TrimSpace(req.Name)
	if err := pkgValidator.Validate(req); err != nil {
		return req, apperror.New(apperror.ValidationFailed, "validation failed").WithDetails(pkgValidator.FormatErrors(err))
	}
	return req, nil
}
