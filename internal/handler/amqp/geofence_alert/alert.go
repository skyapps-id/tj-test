package geofence_alert

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/skyapps-id/tj-test/internal/handler/model"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
	"github.com/skyapps-id/tj-test/internal/pkg/rabbitmq"
	pkgValidator "github.com/skyapps-id/tj-test/internal/pkg/validator"
)

type AlertHandler struct{}

func NewAlertHandler() *AlertHandler {
	return &AlertHandler{}
}

// Handle logs a geofence alert. An invalid message returns an error, so it
// is dropped instead of acked.
func (h *AlertHandler) Handle(ctx context.Context, msg rabbitmq.Message) error {
	var alert model.GeofenceAlertMessage
	if err := json.Unmarshal(msg.Body, &alert); err != nil {
		return fmt.Errorf("invalid json: %w, body: %s", err, msg.Body)
	}
	if err := pkgValidator.Validate(alert); err != nil {
		return fmt.Errorf("invalid alert %v, body: %s", pkgValidator.FormatErrors(err), msg.Body)
	}

	logger.InfoCtx(ctx, "geofence alert received",
		"vehicle_id", alert.VehicleID,
		"event", alert.Event,
		"latitude", *alert.Location.Latitude,
		"longitude", *alert.Location.Longitude,
		"timestamp", *alert.Timestamp,
	)
	return nil
}
