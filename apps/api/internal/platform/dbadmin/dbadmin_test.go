package dbadmin_test

import (
	"context"
	"errors"
	"io/fs"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/JosePintos/tora/apps/api/internal/platform/dbadmin"
	"github.com/JosePintos/tora/apps/api/migrations"
	"github.com/JosePintos/tora/apps/api/test/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const appPassword = "it's a 'quoted' password" //nolint:gosec // G101 false positive: a made up password for a throwaway test user

// newDatabase creates an empty database next to the shared test one, so these
// tests can start from nothing and break migrations without affecting others.
func newDatabase(t *testing.T) *url.URL {
	t.Helper()
	ctx := context.Background()

	pool := database.New(t)
	name := "tora_dbadmin_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := pool.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("drop database: %v", err)
		}
		// Users belong to the whole server, not to one database.
		if _, err := pool.Exec(ctx, "DROP ROLE IF EXISTS "+dbadmin.AppUser); err != nil {
			t.Errorf("drop role: %v", err)
		}
	})

	target, err := url.Parse(pool.Config().ConnString())
	if err != nil {
		t.Fatal("the test DATABASE_URL is not a URL")
	}
	target.Path = "/" + name
	return target
}

func newAdmin(t *testing.T, target *url.URL, files fs.FS) *dbadmin.Admin {
	t.Helper()
	admin, err := dbadmin.New(target.String(), files)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return admin
}

func connect(t *testing.T, target *url.URL) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), target.String())
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	return conn
}

func TestMigrate_SetsUpTheAppUser(t *testing.T) {
	ctx := context.Background()
	target := newDatabase(t)
	admin := newAdmin(t, target, migrations.FS)

	if status, err := admin.Status(); err != nil || status != (dbadmin.Status{}) {
		t.Fatalf("Status() of an empty database = %+v, %v", status, err)
	}

	first, err := admin.Migrate(ctx, "an older password")
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if first.Version == 0 || first.Dirty {
		t.Fatalf("Migrate() = %+v, want a clean version", first)
	}
	// Running again changes nothing but the password.
	if again, err := admin.Migrate(ctx, appPassword); err != nil || again != first {
		t.Fatalf("second Migrate() = %+v, %v, want %+v", again, err, first)
	}

	// A table from a later migration must be covered by the default rights.
	if _, err := connect(t, target).Exec(ctx, `CREATE TABLE later (id INTEGER)`); err != nil {
		t.Fatal(err)
	}

	// The owner loads the dictionary.
	if _, err := connect(t, target).Exec(ctx, `
		INSERT INTO dictionary_entries (id, content) VALUES (1, '{}');
		INSERT INTO dictionary_terms (entry_id, term, common) VALUES (1, 'a', true);
		INSERT INTO dictionary_source (source_date, loaded_at, entry_count) VALUES (now(), now(), 1);
		INSERT INTO dictionary_kanji (literal, content) VALUES ('世', '{}');
		INSERT INTO dictionary_kanji_source (source_date, loaded_at, kanji_count) VALUES (now(), now(), 1)`); err != nil {
		t.Fatal(err)
	}

	asApp := *target
	asApp.User = url.UserPassword(dbadmin.AppUser, appPassword)
	app := connect(t, &asApp)

	for _, allowed := range []string{
		`INSERT INTO users (id, username, password_hash, created_at) VALUES (gen_random_uuid(), 'a', 'h', now())`,
		`UPDATE users SET username = 'b'`,
		`SELECT * FROM users`,
		`DELETE FROM users`,
		`INSERT INTO later VALUES (1)`,
		`SELECT * FROM dictionary_entries JOIN dictionary_terms ON entry_id = id, dictionary_source`,
		`SELECT * FROM dictionary_kanji, dictionary_kanji_source`,
	} {
		if _, err := app.Exec(ctx, allowed); err != nil {
			t.Errorf("%s: %v", allowed, err)
		}
	}
	for _, refused := range []string{
		`CREATE TABLE mine (id INTEGER)`,
		`DROP TABLE users`,
		`ALTER TABLE users ADD COLUMN extra TEXT`,
		`TRUNCATE users CASCADE`,
		`SELECT * FROM schema_migrations`,
		// covers: spec 0008 AC-19
		`INSERT INTO dictionary_entries (id, content) VALUES (2, '{}')`,
		`UPDATE dictionary_entries SET content = '[]'`,
		`DELETE FROM dictionary_entries`,
		`INSERT INTO dictionary_terms (entry_id, term, common) VALUES (1, 'b', true)`,
		`UPDATE dictionary_terms SET common = false`,
		`DELETE FROM dictionary_terms`,
		`INSERT INTO dictionary_source (source_date, loaded_at, entry_count) VALUES (now(), now(), 1)`,
		`UPDATE dictionary_source SET entry_count = 2`,
		`DELETE FROM dictionary_source`,
		`INSERT INTO dictionary_kanji (literal, content) VALUES ('間', '{}')`,
		`UPDATE dictionary_kanji SET content = '[]'`,
		`DELETE FROM dictionary_kanji`,
		`INSERT INTO dictionary_kanji_source (source_date, loaded_at, kanji_count) VALUES (now(), now(), 1)`,
		`UPDATE dictionary_kanji_source SET kanji_count = 2`,
		`DELETE FROM dictionary_kanji_source`,
	} {
		_, err := app.Exec(ctx, refused)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Errorf("%s: error = %v, want SQLSTATE 42501 (insufficient_privilege)", refused, err)
		}
	}
}

func TestMigrate_NeedsAnAppPassword(t *testing.T) {
	admin := newAdmin(t, newDatabase(t), migrations.FS)

	if _, err := admin.Migrate(context.Background(), ""); err == nil {
		t.Fatal("Migrate() without a password succeeded")
	}
	if status, err := admin.Status(); err != nil || status.Version != 0 {
		t.Errorf("Status() = %+v, %v, want nothing applied", status, err)
	}
}

func TestForce_RepairsAFailedMigration(t *testing.T) {
	ctx := context.Background()
	target := newDatabase(t)
	files := fstest.MapFS{
		"000001_good.up.sql":   {Data: []byte(`CREATE TABLE good (id INTEGER)`)},
		"000002_broken.up.sql": {Data: []byte(`CREATE TABLE broken (id NO_SUCH_TYPE)`)},
	}
	admin := newAdmin(t, target, files)

	if _, err := admin.Migrate(ctx, appPassword); err == nil {
		t.Fatal("Migrate() with a broken migration succeeded")
	}
	if status, err := admin.Status(); err != nil || status != (dbadmin.Status{Version: 2, Dirty: true}) {
		t.Fatalf("Status() = %+v, %v, want version 2, dirty", status, err)
	}

	for _, unknown := range []int{3, -1} {
		if _, err := admin.Force(unknown); !errors.Is(err, dbadmin.ErrUnknownVersion) {
			t.Errorf("Force(%d) error = %v, want ErrUnknownVersion", unknown, err)
		}
	}
	if status, err := admin.Force(1); err != nil || status != (dbadmin.Status{Version: 1}) {
		t.Fatalf("Force(1) = %+v, %v", status, err)
	}

	files["000002_broken.up.sql"].Data = []byte(`CREATE TABLE fixed (id INTEGER)`)
	if status, err := admin.Migrate(ctx, appPassword); err != nil || status != (dbadmin.Status{Version: 2}) {
		t.Errorf("Migrate() after the fix = %+v, %v, want version 2", status, err)
	}

	if status, err := admin.Force(0); err != nil || status != (dbadmin.Status{}) {
		t.Errorf("Force(0) = %+v, %v, want nothing applied", status, err)
	}
}

func TestVerify_CountsRows(t *testing.T) {
	ctx := context.Background()
	target := newDatabase(t)
	admin := newAdmin(t, target, migrations.FS)
	if _, err := admin.Migrate(ctx, appPassword); err != nil {
		t.Fatal(err)
	}
	if _, err := connect(t, target).Exec(ctx,
		`INSERT INTO users (id, username, password_hash, created_at)
		 SELECT gen_random_uuid(), 'user' || n, 'h', now() FROM generate_series(1, 3) n`); err != nil {
		t.Fatal(err)
	}

	rows, err := admin.Verify(ctx, "")
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if decks, listed := rows["decks"]; rows["users"] != 3 || decks != 0 || !listed {
		t.Errorf("Verify() = %v, want 3 users and 0 decks", rows)
	}
}

func TestVerify_RefusesHostsOutsideRDS(t *testing.T) {
	// Port 1 refuses connections, so a host that slips through fails differently.
	admin, err := dbadmin.New("postgres://owner:secret@127.0.0.1:1/tora", migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, host := range []string{
		"evil.example",
		"us-east-1.rds.amazonaws.com.evil.example",
		"evil.example/x.us-east-1.rds.amazonaws.com",
		"evil.example#.us-east-1.rds.amazonaws.com",
		"user@evil.example:5432?.us-east-1.rds.amazonaws.com",
		"db.eu-west-1.rds.amazonaws.com",
		"db.us-east-1.rds.amazonaws.com:6000",
		"db.us-east-1.rds.amazonaws.com\n",
		".us-east-1.rds.amazonaws.com",
	} {
		if _, err := admin.Verify(context.Background(), host); !errors.Is(err, dbadmin.ErrHostNotAllowed) {
			t.Errorf("Verify(%q) error = %v, want ErrHostNotAllowed", host, err)
		}
	}
}

func TestNew_NeverShowsThePassword(t *testing.T) {
	for _, bad := range []string{"", "mysql://owner:hunter2@db/tora", "postgres://owner:hunter2%zz@db/tora", "postgres://"} {
		_, err := dbadmin.New(bad, migrations.FS)
		if err == nil {
			t.Errorf("New(%q) succeeded", bad)
			continue
		}
		if strings.Contains(err.Error(), "hunter2") {
			t.Errorf("error %q shows the password", err)
		}
	}
}
