package migration

import "database/sql"

func geofencesMigration() Migration {
	return Migration{
		Version:     "2026112601",
		Description: "create geofences table",
		Up: func(db *sql.DB) error {
			return exec(db, `
				CREATE TABLE geofences (
					id BIGSERIAL PRIMARY KEY,
					name VARCHAR(100) NOT NULL,
					latitude DOUBLE PRECISION NOT NULL,
					longitude DOUBLE PRECISION NOT NULL,
					radius_meters DOUBLE PRECISION NOT NULL DEFAULT 50 CHECK (radius_meters > 0),
					created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
					updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
				);
			`, `
				-- A geofence with the same name (ignoring case) at the same point
				-- is a duplicate; the index holds even for concurrent requests.
				CREATE UNIQUE INDEX uq_geofences_name_coordinates
					ON geofences (lower(name), latitude, longitude);
			`, `
				-- Seed so the demo raises a geofence event without manual input.
				INSERT INTO geofences (name, latitude, longitude, radius_meters)
				VALUES ('Bundaran HI', -6.2088, 106.8456, 50);
			`)
		},
		Down: func(db *sql.DB) error {
			return exec(db, `DROP TABLE IF EXISTS geofences;`)
		},
	}
}
