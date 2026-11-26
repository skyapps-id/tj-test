package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/skyapps-id/tj-test/internal/config"
	handlerhealth "github.com/skyapps-id/tj-test/internal/handler/health"
	"github.com/skyapps-id/tj-test/internal/middleware"
	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
)

func NewWithFiber(cfg *config.Config) *fiber.App {
	healthH := handlerhealth.NewHealthHandler()

	app := fiber.New(fiber.Config{
		AppName:               cfg.AppName,
		DisableStartupMessage: true,
		ErrorHandler:          middleware.ErrorHandler,
	})

	app.Use(recover.New())
	app.Use(middleware.TraceID)
	app.Use(middleware.AccessLog)

	app.Get("/health", healthH.Check)

	app.Use(func(c *fiber.Ctx) error {
		return apperror.New(apperror.NotFound, "route not found")
	})

	return app
}
