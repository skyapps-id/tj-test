package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/skyapps-id/tj-test/internal/pkg/logger"
)

const TraceIDHeader = "X-Trace-ID"

// TraceID takes X-Trace-ID from the request or makes one, echoes it in the
// response, and puts it on the user context so logger.*Ctx can log it.
func TraceID(c *fiber.Ctx) error {
	traceID := c.Get(TraceIDHeader)
	if traceID == "" {
		traceID = uuid.NewString()
	}
	c.Set(TraceIDHeader, traceID)
	c.SetUserContext(logger.WithTraceID(c.UserContext(), traceID))

	return c.Next()
}
