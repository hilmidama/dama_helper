package db

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"path/filepath"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

var DB *sql.DB

func Init() error {
	dbPath := filepath.Join(".", "oncall.db")

	var err error
	DB, err = sql.Open("sqlite", dbPath+"?_journal=WAL&_timeout=5000")
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	DB.SetMaxOpenConns(1) // SQLite: single writer

	if err := runMigrations(); err != nil {
		return fmt.Errorf("migrations: %w", err)
	}

	log.Println("SQLite DB ready at", dbPath)
	return nil
}

func runMigrations() error {
	if _, err := DB.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version    INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL DEFAULT (datetime('now'))
	)`); err != nil {
		return err
	}

	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return err
	}

	for i, entry := range entries {
		version := i + 1
		var count int
		DB.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&count)
		if count > 0 {
			continue
		}

		data, err := migrationsFS.ReadFile("migrations/" + entry.Name())
		if err != nil {
			return err
		}
		if _, err := DB.Exec(string(data)); err != nil {
			return fmt.Errorf("migration %s: %w", entry.Name(), err)
		}
		DB.Exec("INSERT INTO schema_migrations (version) VALUES (?)", version)
		log.Printf("Applied migration: %s\n", entry.Name())
	}
	return nil
}
