package vehicle

import (
	"github.com/gofiber/fiber/v2"

	"github.com/skyapps-id/tj-test/internal/handler/model"
)

// GetLocation godoc
// @Summary Get latest vehicle location
// @Description The most recent location by reported timestamp. Returned without the data envelope, as in the spec.
// @Tags Vehicles
// @Produce json
// @Param vehicle_id path string true "Vehicle ID" example(B1234XYZ)
// @Success 200 {object} model.VehicleLocationResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /vehicles/{vehicle_id}/location [get]
func (h *VehicleHandler) GetLocation(c *fiber.Ctx) error {
	req := model.VehicleIDParam{VehicleID: c.Params("vehicle_id")}
	if err := validate(req); err != nil {
		return err
	}

	location, err := h.locationUC.GetLatest(c.UserContext(), req.VehicleID)
	if err != nil {
		return err
	}
	return c.JSON(model.ToVehicleLocationResponse(location))
}

// GetHistory godoc
// @Summary Get vehicle location history
// @Description Locations with start <= timestamp <= end, oldest first. An empty array when none match.
// @Tags Vehicles
// @Produce json
// @Param vehicle_id path string true "Vehicle ID" example(B1234XYZ)
// @Param start query int true "Start, Unix seconds (inclusive)" example(1715000000)
// @Param end query int true "End, Unix seconds (inclusive)" example(1715009999)
// @Success 200 {array} model.VehicleLocationResponse
// @Failure 400 {object} response.ErrorResponse
// @Router /vehicles/{vehicle_id}/history [get]
func (h *VehicleHandler) GetHistory(c *fiber.Ctx) error {
	start, err := queryInt64(c, "start")
	if err != nil {
		return err
	}
	end, err := queryInt64(c, "end")
	if err != nil {
		return err
	}

	req := model.VehicleHistoryQuery{
		VehicleIDParam: model.VehicleIDParam{VehicleID: c.Params("vehicle_id")},
		Start:          start,
		End:            end,
	}
	if err := validate(req); err != nil {
		return err
	}

	locations, err := h.locationUC.GetHistory(c.UserContext(), req.VehicleID, *req.Start, *req.End)
	if err != nil {
		return err
	}
	return c.JSON(model.ToVehicleLocationResponses(locations))
}
