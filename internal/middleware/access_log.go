package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

func AccessLog(c *fiber.Ctx) error {
	start := time.Now()

	err := c.Next()

	// Fiber writes the error response after the middleware chain returns, so
	// take the status from the error when there is one.
	status := c.Response().StatusCode()
	if err != nil {
		status = statusFromError(err)
	}

	logger.InfoCtx(c.UserContext(), "request",
		"method", c.Method(),
		"path", c.Path(),
		"status", status,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return err
}
