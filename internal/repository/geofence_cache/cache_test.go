package geofence_cache

import (
	"context"
	"errors"
	"sync"
	"testing"

	"gorm.io/gorm"

	"github.com/skyapps-id/tj-test/internal/entity"
)

// fakeRepo stands in for PostgreSQL and counts the reads that reach it.
type fakeRepo struct {
	mu       sync.Mutex
	rows     map[int64]entity.Geofence
	nextID   int64
	findAll  int
	findByID int
	failNext bool
}

func newFakeRepo(rows ...entity.Geofence) *fakeRepo {
	r := &fakeRepo{rows: map[int64]entity.Geofence{}}
	for _, g := range rows {
		r.rows[g.ID] = g
		if g.ID > r.nextID {
			r.nextID = g.ID
		}
	}
	return r
}

var errDB = errors.New("db down")

func (r *fakeRepo) fail() error {
	if r.failNext {
		r.failNext = false
		return errDB
	}
	return nil
}

func (r *fakeRepo) Create(_ context.Context, g *entity.Geofence) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.fail(); err != nil {
		return err
	}
	r.nextID++
	g.ID = r.nextID
	r.rows[g.ID] = *g
	return nil
}

func (r *fakeRepo) FindByID(_ context.Context, id int64) (*entity.Geofence, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.findByID++
	g, ok := r.rows[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return &g, nil
}

func (r *fakeRepo) FindAll(_ context.Context) ([]entity.Geofence, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.findAll++
	out := make([]entity.Geofence, 0, len(r.rows))
	for _, g := range r.rows {
		out = append(out, g)
	}
	return out, nil
}

func (r *fakeRepo) FindContaining(context.Context, float64, float64) ([]entity.Geofence, error) {
	panic("the cache must answer FindContaining from memory")
}

func (r *fakeRepo) Update(_ context.Context, g *entity.Geofence) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.fail(); err != nil {
		return err
	}
	if _, ok := r.rows[g.ID]; !ok {
		return gorm.ErrRecordNotFound
	}
	r.rows[g.ID] = *g
	return nil
}

func (r *fakeRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.fail(); err != nil {
		return err
	}
	if _, ok := r.rows[id]; !ok {
		return gorm.ErrRecordNotFound
	}
	delete(r.rows, id)
	return nil
}

func loaded(t *testing.T, rows ...entity.Geofence) (*Cache, *fakeRepo) {
	t.Helper()
	repo := newFakeRepo(rows...)
	c := New(repo)
	if err := c.Load(context.Background()); err != nil {
		t.Fatalf("load: %v", err)
	}
	return c, repo
}

func TestReadsDoNotReachDatabase(t *testing.T) {
	ctx := context.Background()
	c, repo := loaded(t, entity.Geofence{ID: 1, Name: "HI"}, entity.Geofence{ID: 2, Name: "Sarinah"})

	for i := 0; i < 100; i++ {
		if _, err := c.FindAll(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := c.FindByID(ctx, 1); err != nil {
			t.Fatal(err)
		}
	}

	if repo.findAll != 1 || repo.findByID != 0 {
		t.Fatalf("database reads: FindAll=%d FindByID=%d, want 1 and 0", repo.findAll, repo.findByID)
	}
}

func TestFindAllIsOrderedByID(t *testing.T) {
	c, _ := loaded(t, entity.Geofence{ID: 3}, entity.Geofence{ID: 1}, entity.Geofence{ID: 2})

	all, _ := c.FindAll(context.Background())
	for i, want := range []int64{1, 2, 3} {
		if all[i].ID != want {
			t.Fatalf("position %d: id %d, want %d", i, all[i].ID, want)
		}
	}
}

func TestWriteThrough(t *testing.T) {
	ctx := context.Background()
	c, _ := loaded(t, entity.Geofence{ID: 1, Name: "HI"})

	g := &entity.Geofence{Name: "Sarinah"}
	if err := c.Create(ctx, g); err != nil {
		t.Fatal(err)
	}
	if c.Len() != 2 {
		t.Fatalf("after create: %d geofences, want 2", c.Len())
	}

	g.Name = "Sarinah baru"
	if err := c.Update(ctx, g); err != nil {
		t.Fatal(err)
	}
	got, _ := c.FindByID(ctx, g.ID)
	if got.Name != "Sarinah baru" {
		t.Fatalf("after update: name %q", got.Name)
	}

	if err := c.Delete(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if c.Len() != 1 {
		t.Fatalf("after delete: %d geofences, want 1", c.Len())
	}
}

func TestFailedWriteLeavesCacheUnchanged(t *testing.T) {
	ctx := context.Background()
	c, repo := loaded(t, entity.Geofence{ID: 1, Name: "HI"})

	repo.failNext = true
	if err := c.Update(ctx, &entity.Geofence{ID: 1, Name: "changed"}); !errors.Is(err, errDB) {
		t.Fatalf("update error = %v, want errDB", err)
	}
	got, _ := c.FindByID(ctx, 1)
	if got.Name != "HI" {
		t.Fatalf("cache changed on failed write: name %q", got.Name)
	}

	repo.failNext = true
	if err := c.Delete(ctx, 1); !errors.Is(err, errDB) {
		t.Fatalf("delete error = %v, want errDB", err)
	}
	if c.Len() != 1 {
		t.Fatal("cache dropped a geofence on failed delete")
	}
}

func TestMissFallsBackToDatabase(t *testing.T) {
	ctx := context.Background()
	c, repo := loaded(t)

	// A row inserted outside the API, before the next reload.
	repo.rows[7] = entity.Geofence{ID: 7, Name: "manual"}

	got, err := c.FindByID(ctx, 7)
	if err != nil || got.ID != 7 {
		t.Fatalf("FindByID(7) = %v, %v", got, err)
	}
	if _, err := c.FindByID(ctx, 8); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("FindByID(8) error = %v, want ErrRecordNotFound", err)
	}
}

func TestReloadPicksUpOutsideChanges(t *testing.T) {
	ctx := context.Background()
	c, repo := loaded(t, entity.Geofence{ID: 1})

	repo.rows[2] = entity.Geofence{ID: 2}
	delete(repo.rows, 1)
	if err := c.Load(ctx); err != nil {
		t.Fatal(err)
	}

	all, _ := c.FindAll(ctx)
	if len(all) != 1 || all[0].ID != 2 {
		t.Fatalf("after reload: %+v, want only id 2", all)
	}
}

// Run with -race: readers on the MQTT path and API writers at once.
func TestConcurrentReadersAndWriters(t *testing.T) {
	ctx := context.Background()
	c, _ := loaded(t, entity.Geofence{ID: 1})

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				all, _ := c.FindAll(ctx)
				for _, g := range all {
					_ = g.Latitude
				}
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				g := &entity.Geofence{Name: "x"}
				_ = c.Create(ctx, g)
				_ = c.Delete(ctx, g.ID)
				_ = c.Load(ctx)
			}
		}()
	}
	wg.Wait()

	if c.Len() != 1 {
		t.Fatalf("after churn: %d geofences, want 1", c.Len())
	}
}
