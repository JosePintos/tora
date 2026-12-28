// Command browserdb gives the browser test a database with every migration
// applied, no users, and the samples of the dictionary and its kanji. It drops the one from the last
// run.
//
// The address is fixed and local, and no setting or .env changes it, so it can
// only ever drop tora_browser on this machine.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/jmdict"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/kanjidic"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/internal/platform/clock"
	"github.com/JosePintos/tora/apps/api/migrations"
	"github.com/JosePintos/tora/apps/api/test/dictionary"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // registers the postgres:// driver
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The postgres-test service in docker-compose.yml, with its public password.
const (
	serverURL = "postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable" //nolint:gosec // G101: public on purpose, it only works on a local database
	// Keep it the same as DATABASE_URL in apps/web/playwright.config.ts.
	databaseURL = "postgres://postgres:postgres@localhost:5433/tora_browser?sslmode=disable" //nolint:gosec // G101: public on purpose, it only works on a local database
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("browserdb: %v", err)
	}
	fmt.Println("The database tora_browser is migrated, and holds only the sample dictionary.")
}

func run() error {
	// The load keeps TimeToReport free at the end, so a minute alone would leave its
	// clean up no time.
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute+ports.TimeToReport)
	defer cancel()

	if err := recreate(ctx); err != nil {
		return err
	}
	if err := applyMigrations(); err != nil {
		return err
	}
	return loadDictionary(ctx)
}

func recreate(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, serverURL)
	if err != nil {
		return fmt.Errorf("connect to the test Postgres. Start it with `docker compose up -d postgres-test`: %w", err)
	}
	defer func() { _ = conn.Close(ctx) }()

	// FORCE closes connections that a stopped run left open.
	if _, err := conn.Exec(ctx, "DROP DATABASE IF EXISTS tora_browser WITH (FORCE)"); err != nil {
		return fmt.Errorf("drop database: %w", err)
	}
	if _, err := conn.Exec(ctx, "CREATE DATABASE tora_browser"); err != nil {
		return fmt.Errorf("create database: %w", err)
	}
	return nil
}

// applyMigrations doesn't use dbadmin.Migrate, which also creates the user
// tora_app. Users belong to the whole Postgres server, and the dbadmin tests
// can't drop theirs while another database still gives it rights.
func applyMigrations() (err error) {
	files, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", files, databaseURL)
	if err != nil {
		return fmt.Errorf("connect to tora_browser: %w", err)
	}
	defer func() {
		sourceErr, databaseErr := m.Close()
		err = errors.Join(err, sourceErr, databaseErr)
	}()

	if err := m.Up(); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}

// loadDictionary uses the same service as the owner's commands, so the browser
// test searches data that was loaded the real way.
func loadDictionary(ctx context.Context) error {
	source, err := jmdict.New(dictionary.Sample())
	if err != nil {
		return fmt.Errorf("read the sample dictionary: %w", err)
	}
	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect to tora_browser: %w", err)
	}
	defer db.Close()

	result, err := bootstrap.NewDictionaryLoader(db, clock.System{}).Load(ctx, source, services.LoadOptions{})
	if err != nil {
		return fmt.Errorf("load the sample dictionary: %w", err)
	}
	if result.Warning != nil {
		return result.Warning
	}

	kanji, err := kanjidic.New(dictionary.KanjiSample())
	if err != nil {
		return fmt.Errorf("read the sample kanji: %w", err)
	}
	if _, err := bootstrap.NewKanjiLoader(db, clock.System{}).Load(ctx, kanji, services.LoadOptions{}); err != nil {
		return fmt.Errorf("load the sample kanji: %w", err)
	}
	return nil
}
