package vehicle

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
	pkgValidator "github.com/skyapps-id/tj-test/internal/pkg/validator"
	"github.com/skyapps-id/tj-test/internal/ports/usecase"
)

type VehicleHandler struct {
	locationUC usecase.VehicleLocationUsecase
}

func NewVehicleHandler(locationUC usecase.VehicleLocationUsecase) *VehicleHandler {
	return &VehicleHandler{locationUC: locationUC}
}

func validate(req interface{}) error {
	if err := pkgValidator.Validate(req); err != nil {
		return apperror.New(apperror.ValidationFailed, "validation failed").WithDetails(pkgValidator.FormatErrors(err))
	}
	return nil
}

// queryInt64 reads an optional integer query parameter: nil when absent.
func queryInt64(c *fiber.Ctx, key string) (*int64, error) {
	raw := c.Query(key)
	if raw == "" {
		return nil, nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, apperror.New(apperror.InvalidRequest, "invalid query parameter").
			WithDetails(map[string]string{key: "must be an integer (Unix seconds)"})
	}
	return &n, nil
}
