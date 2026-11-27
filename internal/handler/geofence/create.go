package geofence

import (
	"github.com/gofiber/fiber/v2"

	"github.com/skyapps-id/tj-test/internal/handler/model"
	"github.com/skyapps-id/tj-test/internal/pkg/response"
)

// Create godoc
// @Summary Create geofence
// @Description Takes effect immediately for geofence checks, without a restart. A geofence with the same name (ignoring case) and coordinates is rejected with 409.
// @Tags Geofences
// @Accept json
// @Produce json
// @Param body body model.GeofenceRequest true "Geofence"
// @Success 201 {object} response.SuccessResponse{data=model.GeofenceResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /geofences [post]
func (h *GeofenceHandler) Create(c *fiber.Ctx) error {
	req, err := parseBody(c)
	if err != nil {
		return err
	}

	geofence, err := h.geofenceUC.Create(c.UserContext(), req.ToEntity())
	if err != nil {
		return err
	}
	return response.Created(c, model.ToGeofenceResponse(geofence))
}
