package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

const TraceIDHeader = "X-Trace-ID"

func TraceID(c *fiber.Ctx) error {
	traceID := c.Get(TraceIDHeader)
	if traceID == "" {
		traceID = uuid.NewString()
	}
	c.Set(TraceIDHeader, traceID)
	c.SetUserContext(logger.WithTraceID(c.UserContext(), traceID))

	return c.Next()
}
