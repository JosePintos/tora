package database

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// Migrate applies the migrations in dir, a path relative to the test's package.
func Migrate(t *testing.T, databaseURL, dir string) {
	t.Helper()

	m, err := migrate.New(
		"file://"+filepath.ToSlash(dir),
		databaseURL,
	)
	if err != nil {
		t.Fatalf("failed to create migrate instance: %v", err)
	}

	defer func() {
		sourceErr, dbErr := m.Close()
		if sourceErr != nil {
			t.Fatalf("failed closing migration source: %v", sourceErr)
		}
		if dbErr != nil {
			t.Fatalf("failed closing migration database: %v", dbErr)
		}
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("failed to apply migrations: %v", err)
	}
}
