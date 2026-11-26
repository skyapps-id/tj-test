package migration

import "database/sql"

func exec(db *sql.DB, queries ...string) error {
	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return err
		}
	}
	return nil
}
