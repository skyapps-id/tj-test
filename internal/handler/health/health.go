package health

import (
	"github.com/gofiber/fiber/v2"

	"github.com/skyapps-id/tj-test/internal/pkg/response"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Check(c *fiber.Ctx) error {
	return response.OKMessage(c, "ok")
}
