package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"

	_ "github.com/skyapps-id/tj-test/docs"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/container"
	handlergeofence "github.com/skyapps-id/tj-test/internal/handler/geofence"
	handlerhealth "github.com/skyapps-id/tj-test/internal/handler/health"
	handlervehicle "github.com/skyapps-id/tj-test/internal/handler/vehicle"
	"github.com/skyapps-id/tj-test/internal/middleware"
	"github.com/skyapps-id/tj-test/internal/pkg/apperror"
)

// @title Fleet Management API
// @version 1.0
// @description Vehicle locations, travel history and geofences for the Transjakarta fleet.
// @BasePath /
func NewWithFiber(cfg *config.Config, ctn *container.Container) *fiber.App {
	healthH := handlerhealth.NewHealthHandler()
	geofenceH := handlergeofence.NewGeofenceHandler(ctn.GeofenceUsecase)
	vehicleH := handlervehicle.NewVehicleHandler(ctn.VehicleLocationUsecase)

	app := fiber.New(fiber.Config{
		AppName:               cfg.AppName,
		DisableStartupMessage: true,
		ErrorHandler:          middleware.ErrorHandler,
	})

	app.Use(recover.New())
	app.Use(middleware.TraceID)
	app.Use(middleware.AccessLog)

	app.Get("/health", healthH.Check)

	if cfg.EnableSwagger {
		// UI at /swagger/index.html; import /swagger/doc.json into Postman.
		app.Get("/swagger/*", swagger.HandlerDefault)
	}

	vehicles := app.Group("/vehicles")
	vehicles.Get("/:vehicle_id/location", vehicleH.GetLocation)
	vehicles.Get("/:vehicle_id/history", vehicleH.GetHistory)

	geofences := app.Group("/geofences")
	geofences.Post("/", geofenceH.Create)
	geofences.Get("/", geofenceH.List)
	geofences.Get("/:id", geofenceH.Get)
	geofences.Put("/:id", geofenceH.Update)
	geofences.Delete("/:id", geofenceH.Delete)

	app.Use(func(c *fiber.Ctx) error {
		return apperror.New(apperror.NotFound, "route not found")
	})

	return app
}
