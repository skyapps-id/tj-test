package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/utils"

	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

func AccessLog(c *fiber.Ctx) error {
	start := time.Now()
	// Copy before Next: handlers may rewrite the path (the swagger handler
	// does) and Fiber reuses the request buffer.
	method := utils.CopyString(c.Method())
	path := utils.CopyString(c.Path())

	err := c.Next()

	// Fiber writes the error response after the middleware chain returns, so
	// take the status from the error when there is one.
	status := c.Response().StatusCode()
	if err != nil {
		status = statusFromError(err)
	}

	logger.InfoCtx(c.UserContext(), "request",
		"method", method,
		"path", path,
		"status", status,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return err
}
