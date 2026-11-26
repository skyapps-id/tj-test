package main

import (
	"database/sql"
	"flag"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/skyapps-id/tj-test/internal/config"
	"github.com/skyapps-id/tj-test/internal/migration"
)

// Usage: migrate [up|down]
func main() {
	flag.Parse()

	cfg := config.Load()

	db, err := sql.Open("pgx", cfg.DSN())
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	m := migration.NewMigrator(db)
	migration.RegisterAll(m)

	command := "up"
	if flag.NArg() > 0 {
		command = flag.Arg(0)
	}

	switch command {
	case "up":
		if err := m.Up(); err != nil {
			log.Fatalf("migration up failed: %v", err)
		}
		log.Println("all migrations applied")
	case "down":
		if err := m.Down(); err != nil {
			log.Fatalf("migration down failed: %v", err)
		}
		log.Println("last migration rolled back")
	default:
		log.Fatalf("unknown command %q, expected \"up\" or \"down\"", command)
	}
}
