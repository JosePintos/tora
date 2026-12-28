// Package dbadmin holds the database tasks that run with owner rights: applying
// migrations, setting up the API's own database user, and the operator's checks
// and repairs. The API never uses this package. It signs in as AppUser, which
// can read and write rows but can't change tables, and only reads the dictionary.
package dbadmin

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"regexp"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // registers the postgres:// driver
	"github.com/golang-migrate/migrate/v4/source"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
)

// AppUser is the database user the API signs in as.
const AppUser = "tora_app"

// readOnlyTables are the tables AppUser can read but not change. Only a load,
// signed in as the owner, changes the dictionary.
var readOnlyTables = []string{
	"dictionary_entries", "dictionary_terms", "dictionary_source",
	"dictionary_kanji", "dictionary_kanji_source",
}

// rdsHost matches the RDS addresses Verify may connect to. The whole name must
// match, so a port, a path or another domain can't be slipped in, and the owner
// password never leaves for a server outside RDS.
var rdsHost = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)*\.us-east-1\.rds\.amazonaws\.com$`)

var (
	// ErrUnknownVersion is returned by Force for a version with no migration.
	ErrUnknownVersion = errors.New("no migration has this version")
	// ErrHostNotAllowed is returned by Verify for a host outside RDS.
	ErrHostNotAllowed = errors.New("host must be an RDS address in us-east-1")
)

// Status is the schema version recorded in the database.
type Status struct {
	// Version is the last migration applied, or 0 when there is none.
	Version int `json:"version"`
	// Dirty means that migration failed halfway. Nothing more is applied until
	// Force corrects the record.
	Dirty bool `json:"dirty"`
}

// Admin runs tasks on one database, signed in as its owner.
type Admin struct {
	url        *url.URL
	migrations fs.FS
}

// New returns an Admin for a postgres:// URL. migrations holds the SQL files at
// its root.
func New(databaseURL string, migrations fs.FS) (*Admin, error) {
	parsed, err := url.Parse(databaseURL)
	if err != nil || parsed.Scheme != "postgres" || parsed.Host == "" {
		// The cause is left out on purpose: url.Parse quotes the whole URL,
		// password included, and this error ends up in logs.
		return nil, errors.New("DATABASE_URL must be a valid postgres:// URL")
	}
	return &Admin{url: parsed, migrations: migrations}, nil
}

// Migrate applies the pending migrations, then creates AppUser if it is missing
// and sets its password and rights. It is safe to run again at any time.
func (a *Admin) Migrate(ctx context.Context, appPassword string) (Status, error) {
	// Checked first, so a missing setting doesn't leave the work half done.
	if appPassword == "" {
		return Status{}, errors.New("APP_DB_PASSWORD must be set")
	}

	status, err := a.withMigrate(func(m *migrate.Migrate) error {
		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return fmt.Errorf("apply migrations: %w", err)
		}
		return nil
	})
	if err != nil {
		return Status{}, err
	}

	if err := a.setUpAppUser(ctx, appPassword); err != nil {
		return Status{}, fmt.Errorf("set up database user %s: %w", AppUser, err)
	}
	return status, nil
}

// Status reads the recorded schema version without changing it.
func (a *Admin) Status() (Status, error) {
	return a.withMigrate(func(*migrate.Migrate) error { return nil })
}

// Force records version as applied and clears the dirty mark. It runs no SQL
// from the migrations: use it only after a failed migration, once the tables
// have been checked and match that version. Version 0 means none is applied.
func (a *Admin) Force(version int) (Status, error) {
	if err := a.checkVersion(version); err != nil {
		return Status{}, err
	}
	if version == 0 {
		version = database.NilVersion
	}
	return a.withMigrate(func(m *migrate.Migrate) error {
		if err := m.Force(version); err != nil {
			return fmt.Errorf("force version: %w", err)
		}
		return nil
	})
}

// Verify counts the rows of every table. With a host, it connects there instead,
// with the same user, password and database: a restored backup keeps all three.
func (a *Admin) Verify(ctx context.Context, host string) (map[string]int64, error) {
	target := *a.url
	if host != "" {
		if !rdsHost.MatchString(host) {
			return nil, ErrHostNotAllowed
		}
		target.Host = host + ":5432"
	}

	counts := map[string]int64{}
	err := inTx(ctx, target.String(), pgx.TxOptions{
		// One snapshot for every table, so the counts belong together.
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'public'`)
		if err != nil {
			return err
		}
		tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for _, table := range tables {
			var count int64
			query := "SELECT count(*) FROM " + pgx.Identifier{"public", table}.Sanitize()
			if err := tx.QueryRow(ctx, query).Scan(&count); err != nil {
				return err
			}
			counts[table] = count
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("count rows: %w", err)
	}
	return counts, nil
}

// setUpAppUser gives AppUser rights on rows only, and only the right to read
// those of readOnlyTables. One transaction, so the API never runs with half of
// its rights or, briefly, with access to schema_migrations.
func (a *Admin) setUpAppUser(ctx context.Context, password string) error {
	return inTx(ctx, a.url.String(), pgx.TxOptions{}, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_roles WHERE rolname = $1)`, AppUser).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			if _, err := tx.Exec(ctx, `CREATE ROLE `+AppUser); err != nil {
				return err
			}
		}

		// ALTER ROLE takes no parameters, so Postgres itself quotes the
		// password as a literal (%L).
		var setPassword string
		if err := tx.QueryRow(ctx, `SELECT format('ALTER ROLE `+AppUser+` LOGIN PASSWORD %L', $1::text)`, password).Scan(&setPassword); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, setPassword); err != nil {
			return err
		}

		for _, statement := range []string{
			`GRANT USAGE ON SCHEMA public TO ` + AppUser,
			`GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO ` + AppUser,
			// Covers tables that later migrations create.
			`ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO ` + AppUser,
			`REVOKE ALL ON schema_migrations FROM ` + AppUser,
		} {
			if _, err := tx.Exec(ctx, statement); err != nil {
				return err
			}
		}

		for _, table := range readOnlyTables {
			var exists bool
			if err := tx.QueryRow(ctx, `SELECT to_regclass('public.' || $1::text) IS NOT NULL`, table).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				continue // Some tests use migrations of their own.
			}
			if _, err := tx.Exec(ctx, `REVOKE INSERT, UPDATE, DELETE ON public.`+table+` FROM `+AppUser); err != nil {
				return err
			}
		}
		return nil
	})
}

// withMigrate opens golang-migrate, runs task, and returns the version recorded
// afterwards.
func (a *Admin) withMigrate(task func(*migrate.Migrate) error) (status Status, err error) {
	files, err := iofs.New(a.migrations, ".")
	if err != nil {
		return Status{}, fmt.Errorf("read migrations: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", files, a.url.String())
	if err != nil {
		return Status{}, fmt.Errorf("connect to the database: %w", err)
	}
	defer func() {
		sourceErr, databaseErr := m.Close()
		err = errors.Join(err, sourceErr, databaseErr)
	}()

	if err := task(m); err != nil {
		return Status{}, err
	}

	version, dirty, err := m.Version()
	if errors.Is(err, migrate.ErrNilVersion) {
		return Status{}, nil
	}
	if err != nil {
		return Status{}, fmt.Errorf("read schema version: %w", err)
	}
	return Status{Version: int(version), Dirty: dirty}, nil //nolint:gosec // G115: versions are small numbers taken from our file names
}

// checkVersion accepts 0 and the version of any migration file.
func (a *Admin) checkVersion(version int) error {
	if version == 0 {
		return nil
	}
	entries, err := fs.ReadDir(a.migrations, ".")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	for _, entry := range entries {
		file, err := source.DefaultParse(entry.Name())
		if err == nil && int(file.Version) == version { //nolint:gosec // G115: as above
			return nil
		}
	}
	return ErrUnknownVersion
}

func inTx(ctx context.Context, databaseURL string, opts pgx.TxOptions, task func(pgx.Tx) error) error {
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(ctx) }()

	return pgx.BeginTxFunc(ctx, conn, opts, task)
}
