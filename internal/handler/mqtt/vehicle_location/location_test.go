package vehicle_location

import (
	"errors"
	"strings"
	"testing"
)

const topic = "/fleet/vehicle/B1234XYZ/location"

func TestParseLocationValid(t *testing.T) {
	payloads := map[string]string{
		"spec example": `{"vehicle_id":"B1234XYZ","latitude":-6.2088,"longitude":106.8456,"timestamp":1715003456}`,
		"zero coords":  `{"vehicle_id":"B1234XYZ","latitude":0,"longitude":0,"timestamp":1715003456}`,
		"edges":        `{"vehicle_id":"B1234XYZ","latitude":-90,"longitude":180,"timestamp":1}`,
	}
	for name, payload := range payloads {
		t.Run(name, func(t *testing.T) {
			msg, err := parseLocation(topic, []byte(payload))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if msg.VehicleID != "B1234XYZ" {
				t.Fatalf("vehicle_id = %q", msg.VehicleID)
			}
		})
	}
}

func TestParseLocationRejects(t *testing.T) {
	tests := []struct {
		name    string
		topic   string
		payload string
		// wantField is a field the validation details must name; empty when
		// the rejection is not a validation error.
		wantField string
		wantText  string
	}{
		{"not json", topic, `hello`, "", "invalid json"},
		{"two objects", topic, `{"vehicle_id":"B1234XYZ","latitude":1,"longitude":1,"timestamp":1} {}`, "", "trailing data"},
		{"unknown field", topic, `{"vehicle_id":"B1234XYZ","latitude":1,"longitude":1,"timestamp":1,"speed":40}`, "", "unknown field"},
		{"latitude as string", topic, `{"vehicle_id":"B1234XYZ","latitude":"-6.2","longitude":1,"timestamp":1}`, "", "invalid json"},
		{"fractional timestamp", topic, `{"vehicle_id":"B1234XYZ","latitude":1,"longitude":1,"timestamp":1715003456.5}`, "", "invalid json"},
		{"missing latitude", topic, `{"vehicle_id":"B1234XYZ","longitude":1,"timestamp":1}`, "latitude", ""},
		{"missing timestamp", topic, `{"vehicle_id":"B1234XYZ","latitude":1,"longitude":1}`, "timestamp", ""},
		{"empty vehicle_id", topic, `{"vehicle_id":"","latitude":1,"longitude":1,"timestamp":1}`, "vehicle_id", ""},
		{"latitude out of range", topic, `{"vehicle_id":"B1234XYZ","latitude":90.1,"longitude":1,"timestamp":1}`, "latitude", ""},
		{"longitude out of range", topic, `{"vehicle_id":"B1234XYZ","latitude":1,"longitude":-180.1,"timestamp":1}`, "longitude", ""},
		{"zero timestamp", topic, `{"vehicle_id":"B1234XYZ","latitude":1,"longitude":1,"timestamp":0}`, "timestamp", ""},
		{"negative timestamp", topic, `{"vehicle_id":"B1234XYZ","latitude":1,"longitude":1,"timestamp":-5}`, "timestamp", ""},
		{"vehicle_id too long", "/fleet/vehicle/" + strings.Repeat("A", 33) + "/location",
			`{"vehicle_id":"` + strings.Repeat("A", 33) + `","latitude":1,"longitude":1,"timestamp":1}`, "vehicle_id", ""},
		{"topic mismatch", topic, `{"vehicle_id":"B9999AAA","latitude":1,"longitude":1,"timestamp":1}`, "", "does not match topic"},
		{"bad topic", "/fleet/vehicle/B1234XYZ/speed", `{"vehicle_id":"B1234XYZ","latitude":1,"longitude":1,"timestamp":1}`, "", "unexpected topic"},
		{"topic without leading slash", "fleet/vehicle/B1234XYZ/location", `{"vehicle_id":"B1234XYZ","latitude":1,"longitude":1,"timestamp":1}`, "", "unexpected topic"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseLocation(tt.topic, []byte(tt.payload))
			if err == nil {
				t.Fatal("expected an error")
			}
			if tt.wantField != "" {
				var ve *validationError
				if !errors.As(err, &ve) {
					t.Fatalf("error = %v, want a validation error", err)
				}
				if _, ok := ve.details[tt.wantField]; !ok {
					t.Fatalf("details = %v, want field %q", ve.details, tt.wantField)
				}
				return
			}
			if !strings.Contains(err.Error(), tt.wantText) {
				t.Fatalf("error = %q, want it to contain %q", err, tt.wantText)
			}
		})
	}
}
