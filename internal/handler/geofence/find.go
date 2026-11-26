package geofence

import (
	"github.com/gofiber/fiber/v2"

	"github.com/skyapps-id/tj-test/internal/handler/model"
	"github.com/skyapps-id/tj-test/internal/pkg/response"
)

// List godoc
// @Summary List geofences
// @Description Served from the in-memory cache, ordered by id.
// @Tags Geofences
// @Produce json
// @Success 200 {object} response.SuccessResponse{data=[]model.GeofenceResponse}
// @Router /geofences [get]
func (h *GeofenceHandler) List(c *fiber.Ctx) error {
	geofences, err := h.geofenceUC.List(c.UserContext())
	if err != nil {
		return err
	}
	return response.OK(c, model.ToGeofenceResponses(geofences))
}

// Get godoc
// @Summary Get geofence
// @Tags Geofences
// @Produce json
// @Param id path int true "Geofence ID"
// @Success 200 {object} response.SuccessResponse{data=model.GeofenceResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /geofences/{id} [get]
func (h *GeofenceHandler) Get(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}

	geofence, err := h.geofenceUC.Get(c.UserContext(), id)
	if err != nil {
		return err
	}
	return response.OK(c, model.ToGeofenceResponse(geofence))
}
