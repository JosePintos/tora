package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.ReviewRepository = (*Repository)(nil)

// Repository stores the review context's data in Postgres.
//
// Unlike the other repositories it holds the pool, not only the queries:
// saving a review writes two tables, and that needs a transaction.
type Repository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool:    pool,
		queries: sqlc.New(pool),
	}
}

func (r *Repository) GetSchedule(ctx context.Context, userID, cardID uuid.UUID) (*domain.Schedule, error) {
	row, err := r.queries.GetCardSchedule(ctx, sqlc.GetCardScheduleParams{
		UserID: toUUID(userID),
		CardID: toUUID(cardID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	schedule, err := scheduleToDomain(row)
	if err != nil {
		return nil, fmt.Errorf("card schedule of user %s card %s: %w", userID, cardID, err)
	}
	return &schedule, nil
}

func (r *Repository) ListStates(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]domain.State, error) {
	ids := make([]pgtype.UUID, len(cardIDs))
	for i, id := range cardIDs {
		ids[i] = toUUID(id)
	}
	rows, err := r.queries.ListCardStates(ctx, sqlc.ListCardStatesParams{UserID: toUUID(userID), CardIds: ids})
	if err != nil {
		return nil, err
	}

	states := make(map[uuid.UUID]domain.State, len(rows))
	for _, row := range rows {
		state, err := stateFromDB(row.State)
		if err != nil {
			return nil, fmt.Errorf("card schedule of user %s card %s: %w", userID, uuid.UUID(row.CardID.Bytes), err)
		}
		states[row.CardID.Bytes] = state
	}
	return states, nil
}

// Postgres error details this adapter translates into port errors.
const (
	pgForeignKeyViolation = "23503"
	reviewsCardForeignKey = "reviews_card_id_fkey" // default name for reviews.card_id REFERENCES cards
)

func (r *Repository) SaveReview(ctx context.Context, review *domain.Review, after domain.Schedule) error {
	schedule, err := scheduleToDB(after)
	if err != nil {
		return fmt.Errorf("save review: schedule: %w", err)
	}
	logEntry, err := reviewToDB(review)
	if err != nil {
		return fmt.Errorf("save review: %w", err)
	}

	// Both writes happen in one transaction. If anything fails, including the
	// conflict check, the transaction rolls back and nothing is saved, so the
	// schedule and the log never disagree.
	//
	// The log goes first because of its foreign key: inserting the row locks the
	// card against deletion until we commit. A concurrent delete locks the card
	// and then, through the cascade, its schedule. Taking the locks in the same
	// order (card, then schedule) means one waits for the other. Writing the
	// schedule first would let the two deadlock.
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)

		if err := q.InsertReview(ctx, logEntry); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) &&
				pgErr.Code == pgForeignKeyViolation &&
				pgErr.ConstraintName == reviewsCardForeignKey {
				// The card was deleted after the service checked it.
				return ports.ErrCardNotFound
			}
			return fmt.Errorf("save review: log: %w", err)
		}

		var saved int64
		if review.Before.LastReview.IsZero() {
			// First review: there is no row yet. If a concurrent first review
			// inserted one, ON CONFLICT DO NOTHING reports 0 rows.
			saved, err = q.InsertCardSchedule(ctx, schedule)
		} else {
			// Compare-and-set: update only if the row still has the last review
			// this answer was computed from.
			saved, err = q.UpdateCardSchedule(ctx, sqlc.UpdateCardScheduleParams{
				UserID:         schedule.UserID,
				CardID:         schedule.CardID,
				State:          schedule.State,
				Due:            schedule.Due,
				Stability:      schedule.Stability,
				Difficulty:     schedule.Difficulty,
				StepsLeft:      schedule.StepsLeft,
				Reps:           schedule.Reps,
				Lapses:         schedule.Lapses,
				LastReview:     schedule.LastReview,
				PrevLastReview: toTimestamp(review.Before.LastReview),
			})
		}
		if err != nil {
			return fmt.Errorf("save review: schedule: %w", err)
		}
		if saved == 0 {
			return domain.ErrReviewConflict
		}
		return nil
	})
}

func (r *Repository) ListReviews(ctx context.Context, userID, cardID uuid.UUID) ([]*domain.Review, error) {
	rows, err := r.queries.ListReviewsByCard(ctx, sqlc.ListReviewsByCardParams{
		UserID: toUUID(userID),
		CardID: toUUID(cardID),
	})
	if err != nil {
		return nil, err
	}

	reviews := make([]*domain.Review, 0, len(rows))
	for _, row := range rows {
		review, err := reviewToDomain(row)
		if err != nil {
			return nil, fmt.Errorf("review %s: %w", uuid.UUID(row.ID.Bytes), err)
		}
		reviews = append(reviews, review)
	}
	return reviews, nil
}

func (r *Repository) ListDue(ctx context.Context, userID uuid.UUID, now time.Time, after *ports.Position, limit int) ([]domain.Schedule, error) {
	maxRows, err := toLimit(limit)
	if err != nil {
		return nil, err
	}
	afterDue, afterCardID := fromPosition(after)

	rows, err := r.queries.ListDueCardSchedules(ctx, sqlc.ListDueCardSchedulesParams{
		UserID:      toUUID(userID),
		Now:         toTimestamp(now),
		AfterDue:    afterDue,
		AfterCardID: afterCardID,
		MaxRows:     maxRows,
	})
	if err != nil {
		return nil, err
	}

	schedules := make([]domain.Schedule, 0, len(rows))
	for _, row := range rows {
		schedule, err := scheduleToDomain(row)
		if err != nil {
			return nil, fmt.Errorf("card schedule of user %s card %s: %w", userID, uuid.UUID(row.CardID.Bytes), err)
		}
		schedules = append(schedules, schedule)
	}
	return schedules, nil
}

func (r *Repository) CountFirstReviewsSince(ctx context.Context, userID uuid.UUID, since time.Time) (int, error) {
	count, err := r.queries.CountFirstReviewsSince(ctx, sqlc.CountFirstReviewsSinceParams{
		UserID: toUUID(userID),
		Since:  toTimestamp(since),
	})
	if err != nil {
		return 0, err
	}
	return int(count), nil
}

func (r *Repository) ListNew(ctx context.Context, userID uuid.UUID, maxTotal int, after *ports.Position, limit int) ([]domain.Schedule, error) {
	maxRows, err := toLimit(limit)
	if err != nil {
		return nil, err
	}
	total, err := toLimit(maxTotal)
	if err != nil {
		return nil, err
	}
	afterCreatedAt, afterCardID := fromPosition(after)

	rows, err := r.queries.ListNewCards(ctx, sqlc.ListNewCardsParams{
		UserID:         toUUID(userID),
		MaxTotal:       total,
		AfterCreatedAt: afterCreatedAt,
		AfterCardID:    afterCardID,
		MaxRows:        maxRows,
	})
	if err != nil {
		return nil, err
	}

	schedules := make([]domain.Schedule, 0, len(rows))
	for _, row := range rows {
		// A card with no schedule row is New. It has been due since it was
		// created, which is also what the list is ordered by.
		schedules = append(schedules, domain.NewSchedule(userID, row.ID.Bytes, fromTimestamp(row.CreatedAt)))
	}
	return schedules, nil
}

func (r *Repository) GetStats(ctx context.Context, userID uuid.UUID, now, startOfDay time.Time) (domain.StudyStats, error) {
	row, err := r.queries.GetStudyStats(ctx, sqlc.GetStudyStatsParams{
		UserID:     toUUID(userID),
		Now:        toTimestamp(now),
		StartOfDay: toTimestamp(startOfDay),
	})
	if err != nil {
		return domain.StudyStats{}, err
	}
	return domain.StudyStats{
		NextDue:       fromTimestamp(row.NextDue),
		DueNow:        int(row.DueNow),
		ReviewedToday: int(row.ReviewedToday),
		StartedToday:  int(row.StartedToday),
		Cards: domain.CardsByState{
			New:        int(row.NewCards),
			Learning:   int(row.Learning),
			Review:     int(row.Review),
			Relearning: int(row.Relearning),
		},
	}, nil
}
