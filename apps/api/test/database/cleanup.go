package database

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Cleanup(t *testing.T, db *pgxpool.Pool) {
	t.Helper()

	t.Cleanup(func() {
		_, err := db.Exec(
			context.Background(),
			`
			TRUNCATE TABLE users, login_attempts, dictionary_entries, dictionary_source,
				dictionary_kanji, dictionary_kanji_source
			RESTART IDENTITY
			CASCADE;
			`,
		)

		if err != nil {
			t.Fatalf("failed cleaning database: %v", err)
		}
	})
}
