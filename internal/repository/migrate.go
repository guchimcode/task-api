package repository

import (
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // registers postgres driver
	_ "github.com/golang-migrate/migrate/v4/source/file"       // registers file:// source
)

// RunMigrations applies all pending up migrations from migrationsPath.
// Safe to call on every startup — already-applied migrations are skipped.
// The schema_migrations table is created automatically on first run.
func RunMigrations(databaseURL, migrationsPath string) error {
	m, err := migrate.New(
		"file://"+migrationsPath, // source: read SQL files from this directory
		databaseURL,              // target: apply them to this database
	)
	if err != nil {
		return fmt.Errorf("migrations: init: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrations: up: %w", err)
	}
	return nil
}
