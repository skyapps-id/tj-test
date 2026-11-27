// Package geofence_cache keeps every geofence in memory in front of a
// GeofenceRepository (RFC §4.6): the geofence check runs on every MQTT
// message, so its reads must not reach the database.
//
// Writes go to the database first and update the cache only on success
// (write-through). A periodic reload catches rows changed outside the API.
package geofence_cache

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/skyapps-id/tj-test/internal/entity"
	"github.com/skyapps-id/tj-test/internal/pkg/geo"
	"github.com/skyapps-id/tj-test/internal/pkg/logger"
	"github.com/skyapps-id/tj-test/internal/ports/repository"
)

var _ repository.GeofenceRepository = (*Cache)(nil)

type Cache struct {
	next repository.GeofenceRepository

	mu   sync.RWMutex
	byID map[int64]entity.Geofence
	// all is rebuilt on every change and never mutated after, so readers can
	// range over it without holding the lock.
	all []entity.Geofence
	// grid is the spatial index for FindContaining, rebuilt with all.
	grid grid
	// version counts writes; a reload that overlaps a write is dropped so it
	// cannot bring back a row the write just changed.
	version uint64
}

func New(next repository.GeofenceRepository) *Cache {
	return &Cache{next: next, byID: map[int64]entity.Geofence{}}
}

// Load fills the cache from the database. Call it once before serving.
func (c *Cache) Load(ctx context.Context) error {
	c.mu.RLock()
	startVersion := c.version
	c.mu.RUnlock()

	rows, err := c.next.FindAll(ctx)
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.version != startVersion {
		logger.InfoCtx(ctx, "geofence cache reload skipped: written during reload")
		return nil
	}
	c.byID = make(map[int64]entity.Geofence, len(rows))
	for _, g := range rows {
		c.byID[g.ID] = g
	}
	c.rebuildLocked()
	return nil
}

// RunRefresh reloads the cache every interval until ctx is done.
func (c *Cache) RunRefresh(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := c.Load(ctx); err != nil {
				logger.ErrorCtx(ctx, "geofence cache reload failed", "error", err)
				continue
			}
			logger.DebugCtx(ctx, "geofence cache reloaded", "count", c.Len())
		}
	}
}

func (c *Cache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.all)
}

func (c *Cache) Create(ctx context.Context, geofence *entity.Geofence) error {
	if err := c.next.Create(ctx, geofence); err != nil {
		return err
	}
	c.put(*geofence)
	return nil
}

// FindByID answers from memory and falls back to the database on a miss.
func (c *Cache) FindByID(ctx context.Context, id int64) (*entity.Geofence, error) {
	c.mu.RLock()
	g, ok := c.byID[id]
	c.mu.RUnlock()
	if ok {
		return &g, nil
	}

	found, err := c.next.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	c.put(*found)
	return found, nil
}

// FindAll answers from memory only.
func (c *Cache) FindAll(_ context.Context) ([]entity.Geofence, error) {
	c.mu.RLock()
	all := c.all
	c.mu.RUnlock()

	out := make([]entity.Geofence, len(all))
	copy(out, all)
	return out, nil
}

// FindContaining answers from memory: it reads the grid cell of the point,
// then keeps the candidates within their radius by haversine distance.
func (c *Cache) FindContaining(_ context.Context, latitude, longitude float64) ([]entity.Geofence, error) {
	c.mu.RLock()
	candidates := c.grid[cellOf(latitude, longitude)]
	c.mu.RUnlock()

	point := geo.Point{Latitude: latitude, Longitude: longitude}
	type hit struct {
		g        entity.Geofence
		distance float64
	}
	hits := make([]hit, 0, len(candidates))
	for _, g := range candidates {
		d := geo.DistanceMeters(point, geo.Point{Latitude: g.Latitude, Longitude: g.Longitude})
		if d <= g.RadiusMeters {
			hits = append(hits, hit{g, d})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].distance != hits[j].distance {
			return hits[i].distance < hits[j].distance
		}
		return hits[i].g.ID < hits[j].g.ID
	})

	out := make([]entity.Geofence, len(hits))
	for i, h := range hits {
		out[i] = h.g
	}
	return out, nil
}

func (c *Cache) Update(ctx context.Context, geofence *entity.Geofence) error {
	if err := c.next.Update(ctx, geofence); err != nil {
		return err
	}
	c.put(*geofence)
	return nil
}

func (c *Cache) Delete(ctx context.Context, id int64) error {
	if err := c.next.Delete(ctx, id); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.byID, id)
	c.version++
	c.rebuildLocked()
	return nil
}

func (c *Cache) put(g entity.Geofence) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.byID[g.ID] = g
	c.version++
	c.rebuildLocked()
}

func (c *Cache) rebuildLocked() {
	all := make([]entity.Geofence, 0, len(c.byID))
	for _, g := range c.byID {
		all = append(all, g)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	c.all = all
	// Writes are rare next to lookups (one per MQTT message), so rebuilding
	// the whole index on each write is cheaper than keeping it in sync.
	c.grid = buildGrid(all)
}
