package migration

import (
	"database/sql"
	"fmt"
)

type Migration struct {
	Version     string
	Description string
	Up          func(db *sql.DB) error
	Down        func(db *sql.DB) error
}

type Migrator struct {
	db         *sql.DB
	migrations []Migration
}

func NewMigrator(db *sql.DB) *Migrator {
	return &Migrator{db: db}
}

func (m *Migrator) Register(migration Migration) {
	m.migrations = append(m.migrations, migration)
}

func (m *Migrator) ensureTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS migrations (
		version VARCHAR(255) PRIMARY KEY,
		description TEXT NOT NULL,
		applied_at TIMESTAMP NOT NULL DEFAULT NOW()
	);`
	_, err := m.db.Exec(query)
	return err
}

func (m *Migrator) applied() (map[string]bool, error) {
	rows := make(map[string]bool)
	r, err := m.db.Query(`SELECT version FROM migrations;`)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	for r.Next() {
		var version string
		if err := r.Scan(&version); err != nil {
			return nil, err
		}
		rows[version] = true
	}
	return rows, r.Err()
}

func (m *Migrator) Up() error {
	if err := m.ensureTable(); err != nil {
		return fmt.Errorf("failed to ensure migrations table: %w", err)
	}

	applied, err := m.applied()
	if err != nil {
		return fmt.Errorf("failed to list applied migrations: %w", err)
	}

	for _, mig := range m.migrations {
		if applied[mig.Version] {
			continue
		}
		if err := mig.Up(m.db); err != nil {
			return fmt.Errorf("migration %s (%s) failed: %w", mig.Version, mig.Description, err)
		}
		if _, err := m.db.Exec(`INSERT INTO migrations (version, description) VALUES ($1, $2);`, mig.Version, mig.Description); err != nil {
			return fmt.Errorf("failed to record migration %s: %w", mig.Version, err)
		}
		fmt.Printf("applied %s (%s)\n", mig.Version, mig.Description)
	}
	return nil
}

func (m *Migrator) Down() error {
	if err := m.ensureTable(); err != nil {
		return fmt.Errorf("failed to ensure migrations table: %w", err)
	}

	applied, err := m.applied()
	if err != nil {
		return fmt.Errorf("failed to list applied migrations: %w", err)
	}

	for i := len(m.migrations) - 1; i >= 0; i-- {
		mig := m.migrations[i]
		if !applied[mig.Version] {
			continue
		}
		if err := mig.Down(m.db); err != nil {
			return fmt.Errorf("rollback migration %s (%s) failed: %w", mig.Version, mig.Description, err)
		}
		if _, err := m.db.Exec(`DELETE FROM migrations WHERE version = $1;`, mig.Version); err != nil {
			return fmt.Errorf("failed to remove migration %s record: %w", mig.Version, err)
		}
		fmt.Printf("rolled back %s (%s)\n", mig.Version, mig.Description)
		return nil
	}
	return nil
}
