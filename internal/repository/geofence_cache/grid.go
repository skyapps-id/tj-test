package geofence_cache

import (
	"math"

	"github.com/skyapps-id/tj-test/internal/entity"
)

// cellDegrees is the grid cell size: 0.01 degrees, about 1.1 km of latitude.
// A 50 m geofence lands in one cell, or up to four on a corner.
const cellDegrees = 0.01

// metersPerDegreeLat is the length of one degree of latitude on the same
// 6371 km sphere the haversine uses.
const metersPerDegreeLat = 6371000 * math.Pi / 180

type cell struct{ lat, lon int }

func cellOf(latitude, longitude float64) cell {
	return cell{
		lat: int(math.Floor(latitude / cellDegrees)),
		lon: int(math.Floor(longitude / cellDegrees)),
	}
}

// grid indexes geofences by every cell their circle overlaps, so a point
// lookup reads one cell instead of every geofence.
type grid map[cell][]entity.Geofence

func buildGrid(geofences []entity.Geofence) grid {
	g := grid{}
	for _, gf := range geofences {
		for _, c := range cellsCovering(gf) {
			g[c] = append(g[c], gf)
		}
	}
	return g
}

// cellsCovering returns the cells overlapped by the bounding box of the
// geofence's circle, slightly padded so rounding never drops an edge cell.
func cellsCovering(g entity.Geofence) []cell {
	dLat := g.RadiusMeters/metersPerDegreeLat + 1e-9
	// A degree of longitude shrinks toward the poles; clamp to keep the box
	// finite there.
	cosLat := math.Max(math.Cos(g.Latitude*math.Pi/180), 0.01)
	dLon := g.RadiusMeters/(metersPerDegreeLat*cosLat) + 1e-9

	lo := cellOf(g.Latitude-dLat, g.Longitude-dLon)
	hi := cellOf(g.Latitude+dLat, g.Longitude+dLon)
	cells := make([]cell, 0, (hi.lat-lo.lat+1)*(hi.lon-lo.lon+1))
	for la := lo.lat; la <= hi.lat; la++ {
		for lo2 := lo.lon; lo2 <= hi.lon; lo2++ {
			cells = append(cells, cell{la, lo2})
		}
	}
	return cells
}
