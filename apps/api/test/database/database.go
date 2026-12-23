package database

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// New returns a pool connected to the test database, with the migrations
// applied. Every table is emptied when the test ends.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()

	root := moduleRoot(t)

	if err := godotenv.Load(filepath.Join(root, ".env.test")); err != nil {
		t.Fatalf("failed to load .env.test: %v", err)
	}

	cfg := config.Load()

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.Database.URL)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("failed to ping database: %v", err)
	}

	Migrate(t, cfg.Database.URL, filepath.Join(root, "migrations"))

	t.Cleanup(func() {
		pool.Close()
	})

	Cleanup(t, pool)

	return pool
}

// moduleRoot returns the relative path from the test's package, which is the
// working directory of a Go test, up to the directory that holds go.mod.
func moduleRoot(t *testing.T) string {
	t.Helper()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	root := "."
	for dir := wd; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return root
		}
		if dir == filepath.Dir(dir) {
			t.Fatalf("no go.mod found above %s", wd)
		}
		root = filepath.Join("..", root)
	}
}
