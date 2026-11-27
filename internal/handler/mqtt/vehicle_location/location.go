// Package vehicle_location is the MQTT delivery layer for vehicle locations:
// it parses and validates messages, then hands them to a usecase, like the
// HTTP handlers do.
package vehicle_location

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/skyapps-id/tj-test/internal/handler/model"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
	"github.com/skyapps-id/tj-test/internal/pkg/mqtt"
	pkgValidator "github.com/skyapps-id/tj-test/internal/pkg/validator"
	"github.com/skyapps-id/tj-test/internal/ports/usecase"
)

type LocationHandler struct {
	locationUC usecase.VehicleLocationUsecase
}

func NewLocationHandler(locationUC usecase.VehicleLocationUsecase) *LocationHandler {
	return &LocationHandler{locationUC: locationUC}
}

// Handle processes /fleet/vehicle/{vehicle_id}/location. The mqtt package
// supplies the trace ID and timeout on ctx.
func (h *LocationHandler) Handle(ctx context.Context, msg mqtt.Message) error {
	location, err := parseLocation(msg.Topic, msg.Payload)
	if err != nil {
		// Invalid messages are dropped with a warning: resending the same
		// bytes cannot make them valid, so this is not a handler failure.
		logger.WarnCtx(ctx, "mqtt message rejected",
			"topic", msg.Topic,
			"payload", string(msg.Payload),
			"error", err,
		)
		return nil
	}

	if err := h.locationUC.Save(ctx, location.ToEntity()); err != nil {
		return err
	}
	logger.InfoCtx(ctx, "mqtt location received",
		"vehicle_id", location.VehicleID,
		"latitude", *location.Latitude,
		"longitude", *location.Longitude,
		"timestamp", *location.Timestamp,
	)
	return nil
}

// validationError carries the per-field details from the validator.
type validationError struct {
	details map[string]string
}

func (e *validationError) Error() string {
	parts := make([]string, 0, len(e.details))
	for field, reason := range e.details {
		parts = append(parts, field+": "+reason)
	}
	return "validation failed: " + strings.Join(parts, ", ")
}

// parseLocation checks the topic, decodes the JSON strictly and validates it.
func parseLocation(topic string, payload []byte) (*model.VehicleLocationMessage, error) {
	topicVehicleID, err := vehicleIDFromTopic(topic)
	if err != nil {
		return nil, err
	}

	var msg model.VehicleLocationMessage
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&msg); err != nil {
		return nil, fmt.Errorf("invalid json: %w", err)
	}
	if dec.More() {
		return nil, errors.New("invalid json: trailing data after the object")
	}

	if err := pkgValidator.Validate(msg); err != nil {
		return nil, &validationError{details: pkgValidator.FormatErrors(err)}
	}
	if msg.VehicleID != topicVehicleID {
		return nil, fmt.Errorf("vehicle_id %q does not match topic vehicle %q", msg.VehicleID, topicVehicleID)
	}
	return &msg, nil
}

// vehicleIDFromTopic reads {vehicle_id} from /fleet/vehicle/{vehicle_id}/location.
func vehicleIDFromTopic(topic string) (string, error) {
	parts := strings.Split(topic, "/")
	if len(parts) != 5 || parts[0] != "" || parts[1] != "fleet" || parts[2] != "vehicle" || parts[4] != "location" || parts[3] == "" {
		return "", fmt.Errorf("unexpected topic %q", topic)
	}
	return parts[3], nil
}
