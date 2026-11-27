package migration

import "database/sql"

// The spec names the table "vehicle_loctions"; read as a typo (RFC §4.4).
func vehicleLocationsMigration() Migration {
	return Migration{
		Version:     "2026112701",
		Description: "create vehicle_locations table",
		Up: func(db *sql.DB) error {
			return exec(db, `
				CREATE TABLE vehicle_locations (
					id BIGSERIAL PRIMARY KEY,
					vehicle_id VARCHAR(32) NOT NULL,
					latitude DOUBLE PRECISION NOT NULL,
					longitude DOUBLE PRECISION NOT NULL,
					-- Unix seconds, as in the MQTT payload and the API.
					timestamp BIGINT NOT NULL
				);
			`, `
				-- Serves both the latest location and the history query.
				CREATE INDEX idx_vehicle_locations_vehicle_ts
					ON vehicle_locations (vehicle_id, timestamp DESC);
			`)
		},
		Down: func(db *sql.DB) error {
			return exec(db, `DROP TABLE IF EXISTS vehicle_locations;`)
		},
	}
}
