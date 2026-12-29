// Package postgres stores stories in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/story/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type Repository struct {
	queries *sqlc.Queries
}

func New(queries *sqlc.Queries) *Repository {
	return &Repository{queries: queries}
}

// Postgres error details this adapter translates into the story context's errors.
const (
	pgForeignKeyViolation = "23503"
	cardStoriesCardKey    = "card_stories_card_id_fkey" // default name for card_stories.card_id
)

func (r *Repository) WordStory(ctx context.Context, cardID uuid.UUID) (string, error) {
	story, err := r.queries.GetCardStory(ctx, toUUID(cardID))
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return story, err
}

func (r *Repository) SaveWordStory(ctx context.Context, cardID uuid.UUID, story string, now time.Time) error {
	err := r.queries.SaveCardStory(ctx, sqlc.SaveCardStoryParams{
		CardID:    toUUID(cardID),
		Story:     story,
		UpdatedAt: toTime(now),
	})
	// The card was deleted after the service checked it.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation && pgErr.ConstraintName == cardStoriesCardKey {
		return ports.ErrCardNotFound
	}
	return err
}

func (r *Repository) RemoveWordStory(ctx context.Context, cardID uuid.UUID) error {
	return r.queries.DeleteCardStory(ctx, toUUID(cardID))
}

func (r *Repository) KanjiStories(ctx context.Context, userID uuid.UUID, kanji []string) (map[domain.Subject]string, error) {
	rows, err := r.queries.ListKanjiStories(ctx, sqlc.ListKanjiStoriesParams{UserID: toUUID(userID), Kanji: kanji})
	if err != nil {
		return nil, err
	}
	stories := make(map[domain.Subject]string, len(rows))
	for _, row := range rows {
		stories[domain.Subject{Kanji: row.Kanji, Reading: row.Reading}] = row.Story
	}
	return stories, nil
}

func (r *Repository) SaveKanjiStory(ctx context.Context, userID uuid.UUID, subject domain.Subject, story string, now time.Time) error {
	return r.queries.SaveKanjiStory(ctx, sqlc.SaveKanjiStoryParams{
		UserID:    toUUID(userID),
		Kanji:     subject.Kanji,
		Reading:   subject.Reading,
		Story:     story,
		UpdatedAt: toTime(now),
	})
}

func (r *Repository) RemoveKanjiStory(ctx context.Context, userID uuid.UUID, subject domain.Subject) error {
	return r.queries.DeleteKanjiStory(ctx, sqlc.DeleteKanjiStoryParams{
		UserID:  toUUID(userID),
		Kanji:   subject.Kanji,
		Reading: subject.Reading,
	})
}

func toUUID(id uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }

func toTime(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

var _ ports.StoryRepository = (*Repository)(nil)
