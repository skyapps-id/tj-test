package geofence

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/driver"
	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/repository/geofence"
	"github.com/skyapps-id/tj-test/internal/repository/vehicle_geofence_state"
	"github.com/skyapps-id/tj-test/internal/usecase"
)

// These tests need PostgreSQL with migrations applied:
//
//	DB_INTEGRATION=1 go test ./internal/usecase/geofence/
//
// They commit for real (locks only matter across transactions), on a
// geofence and vehicles of their own that they delete afterwards.

func integrationDB(t *testing.T) *gorm.DB {
	t.Helper()
	if os.Getenv("DB_INTEGRATION") != "1" {
		t.Skip("set DB_INTEGRATION=1 to run against PostgreSQL")
	}
	db, err := driver.NewPostgresDB(config.Load())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	})
	return db
}

// replica builds a usecase the way the container does: one per service
// replica, sharing only the database.
func replica(db *gorm.DB) *Usecase {
	return NewUsecase(geofence.NewRepository(db), vehicle_geofence_state.NewRepository(db), usecase.NewTransactionManager(db), &fakePublisher{})
}

// testGeofence creates a geofence far from the seed data and a vehicle ID,
// and removes both when the test ends.
func testGeofence(t *testing.T, db *gorm.DB) (entity.Geofence, string) {
	t.Helper()
	suffix := fmt.Sprint(time.Now().UnixNano())
	g := &entity.Geofence{Name: "it-lock-" + suffix, Latitude: 10, Longitude: 10, RadiusMeters: 50}
	if err := geofence.NewRepository(db).Create(context.Background(), g); err != nil {
		t.Fatal(err)
	}
	vehicleID := "IT" + suffix[len(suffix)-10:]
	t.Cleanup(func() {
		db.Exec("DELETE FROM vehicle_states WHERE vehicle_id = ?", vehicleID)
		db.Exec("DELETE FROM geofences WHERE id = ?", g.ID)
	})
	return *g, vehicleID
}

// Many messages for one vehicle, inside the geofence, handled at once by two
// replicas: exactly one of them raises the entry.
func TestConcurrentReplicasRaiseOneEntry(t *testing.T) {
	db := integrationDB(t)
	g, vehicleID := testGeofence(t, db)
	replicas := []*Usecase{replica(db), replica(db)}

	// Seen once, outside, so its state row exists: otherwise the concurrent
	// first INSERTs of that row would queue on the primary key and hide a
	// missing lock.
	outside := entity.VehicleLocation{VehicleID: vehicleID, Latitude: g.Latitude + 0.01, Longitude: g.Longitude, Timestamp: 999}
	if _, _, _, err := replicas[0].transition(context.Background(), outside); err != nil {
		t.Fatal(err)
	}

	var entries, stale atomic.Int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			loc := entity.VehicleLocation{VehicleID: vehicleID, Latitude: g.Latitude, Longitude: g.Longitude, Timestamp: 1000}
			entered, _, s, err := replicas[i%2].transition(context.Background(), loc)
			if err != nil {
				t.Error(err)
				return
			}
			if entered != nil {
				entries.Add(1)
			}
			if s {
				stale.Add(1)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if entries.Load() != 1 {
		t.Fatalf("entries raised: %d, want exactly 1", entries.Load())
	}
	if stale.Load() != 0 {
		t.Fatalf("%d messages with the same timestamp were skipped as stale", stale.Load())
	}
}

// A vehicle never seen before, its first messages handled at once by two
// replicas: both find no row, one inserts it, the other locks it and sees
// the vehicle already inside.
func TestConcurrentFirstSightRaisesOneEntry(t *testing.T) {
	db := integrationDB(t)
	g, vehicleID := testGeofence(t, db)
	replicas := []*Usecase{replica(db), replica(db)}

	var entries atomic.Int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			loc := entity.VehicleLocation{VehicleID: vehicleID, Latitude: g.Latitude, Longitude: g.Longitude, Timestamp: 1000}
			entered, _, _, err := replicas[i%2].transition(context.Background(), loc)
			if err != nil {
				t.Error(err)
				return
			}
			if entered != nil {
				entries.Add(1)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if entries.Load() != 1 {
		t.Fatalf("entries raised: %d, want exactly 1", entries.Load())
	}
}

// A vehicle moving in, out and in again, each step sent to the other replica.
func TestStateIsSharedBetweenReplicas(t *testing.T) {
	db := integrationDB(t)
	g, vehicleID := testGeofence(t, db)
	r1, r2 := replica(db), replica(db)
	ctx := context.Background()

	inside := entity.VehicleLocation{VehicleID: vehicleID, Latitude: g.Latitude, Longitude: g.Longitude}
	outside := entity.VehicleLocation{VehicleID: vehicleID, Latitude: g.Latitude + 0.01, Longitude: g.Longitude}

	steps := []struct {
		r       *Usecase
		loc     entity.VehicleLocation
		in, out bool
	}{
		{r1, inside, true, false},  // replica 1 sees the entry
		{r2, inside, false, false}, // replica 2 knows it is already inside
		{r2, outside, false, true}, // replica 2 sees the exit
		{r1, outside, false, false},
		{r1, inside, true, false},
	}
	for i, s := range steps {
		s.loc.Timestamp = int64(2000 + i)
		entered, exitedID, _, err := s.r.transition(ctx, s.loc)
		if err != nil {
			t.Fatal(err)
		}
		if (entered != nil) != s.in || (exitedID != nil) != s.out {
			t.Fatalf("step %d: entered %v exited %v, want %v and %v", i, entered != nil, exitedID != nil, s.in, s.out)
		}
	}
}

// The race the lock exists for, forced step by step: replica A has read the
// state (not inside) and not yet written it when replica B reads. Without
// the lock B would also read "not inside" and raise a second entry; with it,
// B waits for A to commit and then reads "inside".
func TestLockSerializesReadAndWrite(t *testing.T) {
	db := integrationDB(t)
	g, vehicleID := testGeofence(t, db)
	repo := vehicle_geofence_state.NewRepository(db)
	ctx := context.Background()

	// The vehicle's row exists, as it does for any vehicle seen before.
	if _, err := repo.Create(ctx, entity.VehicleState{VehicleID: vehicleID}); err != nil {
		t.Fatal(err)
	}

	aRead := make(chan struct{})
	aWrite := make(chan struct{})
	aDone := make(chan error, 1)
	go func() { // replica A
		aDone <- db.Transaction(func(tx *gorm.DB) error {
			r := repo.WithTx(tx)
			state, err := r.FindAndLock(ctx, vehicleID)
			if err != nil {
				return err
			}
			if state.GeofenceID != nil {
				return fmt.Errorf("A read geofence %d, want none", *state.GeofenceID)
			}
			close(aRead)
			<-aWrite
			ts := int64(1)
			return r.Update(ctx, entity.VehicleState{VehicleID: vehicleID, LastTimestamp: ts, GeofenceID: &g.ID, EnteredAt: &ts})
		})
	}()
	<-aRead

	bRead := make(chan *int64, 1)
	bDone := make(chan error, 1)
	go func() { // replica B, same vehicle, while A is between read and write
		bDone <- db.Transaction(func(tx *gorm.DB) error {
			r := repo.WithTx(tx)
			state, err := r.FindAndLock(ctx, vehicleID)
			if err != nil {
				return err
			}
			bRead <- state.GeofenceID
			return nil
		})
	}()

	select {
	case <-bRead:
		t.Fatal("B read the state while A held the lock")
	case <-time.After(300 * time.Millisecond):
		// B is waiting on A's lock, as it should.
	}

	close(aWrite)
	if err := <-aDone; err != nil {
		t.Fatal(err)
	}
	if id := <-bRead; id == nil || *id != g.ID {
		t.Fatalf("B read %v after A committed, want the geofence A entered", id)
	}
	if err := <-bDone; err != nil {
		t.Fatal(err)
	}
}

// The lock is pessimistic: while one transaction holds a vehicle's row,
// another one trying to lock it waits.
func TestLockBlocksOtherTransactions(t *testing.T) {
	db := integrationDB(t)
	_, vehicleID := testGeofence(t, db)
	repo := vehicle_geofence_state.NewRepository(db)
	ctx := context.Background()
	if _, err := repo.Create(ctx, entity.VehicleState{VehicleID: vehicleID}); err != nil {
		t.Fatal(err)
	}

	locked := make(chan struct{})
	release := make(chan struct{})
	holder := make(chan error, 1)
	go func() {
		holder <- db.Transaction(func(tx *gorm.DB) error {
			if _, err := repo.WithTx(tx).FindAndLock(ctx, vehicleID); err != nil {
				return err
			}
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked

	// While the first transaction holds the row, a second lock must wait.
	waitCtx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	err := db.WithContext(waitCtx).Transaction(func(tx *gorm.DB) error {
		_, err := repo.WithTx(tx).FindAndLock(waitCtx, vehicleID)
		return err
	})
	if err == nil {
		t.Fatal("second transaction got the lock while the first one held it")
	}
	if !errors.Is(waitCtx.Err(), context.DeadlineExceeded) {
		t.Fatalf("second lock failed without waiting: %v", err)
	}

	// Once the first one commits, the lock is free again.
	close(release)
	if err := <-holder; err != nil {
		t.Fatal(err)
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		_, err := repo.WithTx(tx).FindAndLock(ctx, vehicleID)
		return err
	}); err != nil {
		t.Fatalf("lock after release: %v", err)
	}
}
