package vehicle_location

import (
	"context"
	"errors"
	"testing"

	"github.com/skyapps-id/tj-test/internal/entity"
	portsusecase "github.com/skyapps-id/tj-test/internal/ports/usecase"
)

type fakeLocationRepo struct {
	saved []entity.VehicleLocation
	err   error
}

func (r *fakeLocationRepo) Create(_ context.Context, l *entity.VehicleLocation) error {
	if r.err != nil {
		return r.err
	}
	r.saved = append(r.saved, *l)
	return nil
}
func (r *fakeLocationRepo) FindLatest(context.Context, string) (*entity.VehicleLocation, error) {
	return nil, nil
}
func (r *fakeLocationRepo) FindHistory(context.Context, string, int64, int64) ([]entity.VehicleLocation, error) {
	return nil, nil
}

// fakeGeofenceUC records DetectEntry calls; the CRUD methods are unused here.
type fakeGeofenceUC struct {
	portsusecase.GeofenceUsecase
	detected []entity.VehicleLocation
	err      error
}

func (g *fakeGeofenceUC) DetectEntry(_ context.Context, l entity.VehicleLocation) error {
	g.detected = append(g.detected, l)
	return g.err
}

var loc = entity.VehicleLocation{VehicleID: "B1234XYZ", Latitude: -6.2088, Longitude: 106.8456, Timestamp: 1715003456}

func TestSaveStoresThenDetects(t *testing.T) {
	repo, geofenceUC := &fakeLocationRepo{}, &fakeGeofenceUC{}
	u := NewUsecase(repo, geofenceUC)

	if err := u.Save(context.Background(), loc); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if len(repo.saved) != 1 || repo.saved[0] != loc {
		t.Fatalf("saved = %+v", repo.saved)
	}
	if len(geofenceUC.detected) != 1 || geofenceUC.detected[0] != loc {
		t.Fatalf("detected = %+v", geofenceUC.detected)
	}
}

func TestSaveFailureSkipsDetection(t *testing.T) {
	repo, geofenceUC := &fakeLocationRepo{err: errors.New("db down")}, &fakeGeofenceUC{}
	u := NewUsecase(repo, geofenceUC)

	if err := u.Save(context.Background(), loc); err == nil {
		t.Fatal("Save succeeded with the database down")
	}
	if len(geofenceUC.detected) != 0 {
		t.Fatal("geofence checked for a location that was not stored")
	}
}

func TestDetectionFailureDoesNotFailSave(t *testing.T) {
	repo, geofenceUC := &fakeLocationRepo{}, &fakeGeofenceUC{err: errors.New("check failed")}
	u := NewUsecase(repo, geofenceUC)

	if err := u.Save(context.Background(), loc); err != nil {
		t.Fatalf("Save returned %v; the location was stored", err)
	}
}
