package migration

import "database/sql"

func vehicleGeofenceStatesMigration() Migration {
	return Migration{
		Version:     "2026112801",
		Description: "create vehicle states table",
		Up: func(db *sql.DB) error {
			return exec(db, `
				CREATE TABLE vehicle_states (
					vehicle_id VARCHAR(32) PRIMARY KEY,
					last_timestamp BIGINT NOT NULL DEFAULT 0,
					geofence_id BIGINT REFERENCES geofences (id) ON DELETE SET NULL,
					entered_at BIGINT
				);
			`)
		},
		Down: func(db *sql.DB) error {
			return exec(db, `DROP TABLE IF EXISTS vehicle_states;`)
		},
	}
}
