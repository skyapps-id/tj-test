package middleware

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
	"github.com/skyapps-id/tj-test/internal/pkg/response"
)

// ErrorHandler is Fiber's app-level error handler: every error returned by a
// handler or middleware ends here and is written as the JSON error envelope.
func ErrorHandler(c *fiber.Ctx, err error) error {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		return RespondError(c, appErr)
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return c.Status(fiberErr.Code).JSON(response.ErrorResponse{
			Error: response.ErrorBody{Code: "HTTP_ERROR", Message: fiberErr.Message},
		})
	}

	logger.ErrorCtx(c.UserContext(), "unhandled error",
		"method", c.Method(),
		"path", c.Path(),
		"error", err,
	)
	return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorResponse{
		Error: response.ErrorBody{Code: apperror.InternalError, Message: "internal server error"},
	})
}

// statusFromError is the status ErrorHandler will write for err.
func statusFromError(err error) int {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		return appErr.HTTPCode
	}
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return fiberErr.Code
	}
	return fiber.StatusInternalServerError
}

// RespondError writes the JSON error envelope for an AppError.
func RespondError(c *fiber.Ctx, appErr *apperror.AppError) error {
	logger.ErrorCtx(c.UserContext(), "request error",
		"method", c.Method(),
		"path", c.Path(),
		"code", appErr.BizCode,
		"message", appErr.Message,
	)
	return c.Status(appErr.HTTPCode).JSON(response.ErrorResponse{
		Error: response.ErrorBody{
			Code:    appErr.BizCode,
			Message: appErr.Message,
			Details: appErr.Details,
		},
	})
}
