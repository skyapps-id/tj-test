package geofence_alert

import (
	"context"
	"testing"

	"github.com/skyapps-id/tj-test/internal/pkg/rabbitmq"
)

func TestHandle(t *testing.T) {
	cases := []struct {
		name string
		body string
		ok   bool
	}{
		{"valid", `{"vehicle_id":"B1","event":"geofence_entry","location":{"latitude":-6.2,"longitude":106.8},"timestamp":1}`, true},
		{"zero coordinates", `{"vehicle_id":"B1","event":"geofence_entry","location":{"latitude":0,"longitude":0},"timestamp":1}`, true},
		{"not json", `nope`, false},
		{"other event", `{"vehicle_id":"B1","event":"geofence_exit","location":{"latitude":-6.2,"longitude":106.8},"timestamp":1}`, false},
		{"no location", `{"vehicle_id":"B1","event":"geofence_entry","timestamp":1}`, false},
		{"no latitude", `{"vehicle_id":"B1","event":"geofence_entry","location":{"longitude":106.8},"timestamp":1}`, false},
		{"no timestamp", `{"vehicle_id":"B1","event":"geofence_entry","location":{"latitude":-6.2,"longitude":106.8}}`, false},
	}
	h := NewAlertHandler()
	for _, c := range cases {
		err := h.Handle(context.Background(), rabbitmq.Message{Body: []byte(c.body)})
		if (err == nil) != c.ok {
			t.Errorf("%s: err %v, want ok=%v", c.name, err, c.ok)
		}
	}
}
