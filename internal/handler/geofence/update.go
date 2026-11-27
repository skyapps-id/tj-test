package geofence

import (
	"github.com/gofiber/fiber/v2"

	"github.com/skyapps-id/tj-test/internal/handler/model"
	"github.com/skyapps-id/tj-test/internal/pkg/response"
)

// Update godoc
// @Summary Update geofence
// @Description Replaces every field; radius_meters falls back to 50 when omitted. Rejected with 409 when another geofence has the same name (ignoring case) and coordinates.
// @Tags Geofences
// @Accept json
// @Produce json
// @Param id path int true "Geofence ID"
// @Param body body model.GeofenceRequest true "Geofence"
// @Success 200 {object} response.SuccessResponse{data=model.GeofenceResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /geofences/{id} [put]
func (h *GeofenceHandler) Update(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	req, err := parseBody(c)
	if err != nil {
		return err
	}

	geofence, err := h.geofenceUC.Update(c.UserContext(), id, req.ToEntity())
	if err != nil {
		return err
	}
	return response.OK(c, model.ToGeofenceResponse(geofence))
}

// Delete godoc
// @Summary Delete geofence
// @Tags Geofences
// @Param id path int true "Geofence ID"
// @Success 204
// @Failure 400 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /geofences/{id} [delete]
func (h *GeofenceHandler) Delete(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	if err := h.geofenceUC.Delete(c.UserContext(), id); err != nil {
		return err
	}
	return response.NoContent(c)
}
