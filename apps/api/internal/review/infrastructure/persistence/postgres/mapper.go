package postgres

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

var errUnmappable = errors.New("value can't be stored or read")

// States and ratings are stored by name. The names are part of the database
// contract (CHECK constraints in migration 000006), so they're spelled out
// here rather than taken from String(), which is for display and could change.

var stateNames = map[domain.State]string{
	domain.StateNew:        "new",
	domain.StateLearning:   "learning",
	domain.StateReview:     "review",
	domain.StateRelearning: "relearning",
}

var ratingNames = map[domain.Rating]string{
	domain.Again: "again",
	domain.Hard:  "hard",
	domain.Good:  "good",
	domain.Easy:  "easy",
}

func scheduleToDB(s domain.Schedule) (sqlc.InsertCardScheduleParams, error) {
	state, err := stateToDB(s.State)
	if err != nil {
		return sqlc.InsertCardScheduleParams{}, err
	}
	counts, err := toInt32s(s.StepsLeft, s.Reps, s.Lapses)
	if err != nil {
		return sqlc.InsertCardScheduleParams{}, err
	}
	return sqlc.InsertCardScheduleParams{
		UserID:     toUUID(s.UserID),
		CardID:     toUUID(s.CardID),
		State:      state,
		Due:        toTimestamp(s.Due),
		Stability:  s.Stability,
		Difficulty: s.Difficulty,
		StepsLeft:  counts[0],
		Reps:       counts[1],
		Lapses:     counts[2],
		LastReview: toTimestamp(s.LastReview),
	}, nil
}

func scheduleToDomain(row sqlc.CardSchedule) (domain.Schedule, error) {
	state, err := stateFromDB(row.State)
	if err != nil {
		return domain.Schedule{}, err
	}
	return domain.Schedule{
		UserID:     row.UserID.Bytes,
		CardID:     row.CardID.Bytes,
		State:      state,
		Due:        fromTimestamp(row.Due),
		Stability:  row.Stability,
		Difficulty: row.Difficulty,
		StepsLeft:  int(row.StepsLeft),
		Reps:       int(row.Reps),
		Lapses:     int(row.Lapses),
		LastReview: fromTimestamp(row.LastReview),
	}, nil
}

func reviewToDB(r *domain.Review) (sqlc.InsertReviewParams, error) {
	rating, ok := ratingNames[r.Rating]
	if !ok {
		return sqlc.InsertReviewParams{}, fmt.Errorf("rating %d: %w", r.Rating, errUnmappable)
	}
	before, err := scheduleToDB(r.Before)
	if err != nil {
		return sqlc.InsertReviewParams{}, fmt.Errorf("previous schedule: %w", err)
	}
	return sqlc.InsertReviewParams{
		ID:             toUUID(r.ID),
		UserID:         toUUID(r.UserID),
		CardID:         toUUID(r.CardID),
		Rating:         rating,
		ReviewedAt:     toTimestamp(r.ReviewedAt),
		PrevState:      before.State,
		PrevDue:        before.Due,
		PrevStability:  before.Stability,
		PrevDifficulty: before.Difficulty,
		PrevStepsLeft:  before.StepsLeft,
		PrevReps:       before.Reps,
		PrevLapses:     before.Lapses,
		PrevLastReview: before.LastReview, // NULL for a card's first review
	}, nil
}

func reviewToDomain(row sqlc.Review) (*domain.Review, error) {
	rating, err := ratingFromDB(row.Rating)
	if err != nil {
		return nil, err
	}
	state, err := stateFromDB(row.PrevState)
	if err != nil {
		return nil, fmt.Errorf("previous schedule: %w", err)
	}
	return &domain.Review{
		ID:         row.ID.Bytes,
		UserID:     row.UserID.Bytes,
		CardID:     row.CardID.Bytes,
		Rating:     rating,
		ReviewedAt: fromTimestamp(row.ReviewedAt),
		Before: domain.Schedule{
			UserID:     row.UserID.Bytes,
			CardID:     row.CardID.Bytes,
			State:      state,
			Due:        fromTimestamp(row.PrevDue),
			Stability:  row.PrevStability,
			Difficulty: row.PrevDifficulty,
			StepsLeft:  int(row.PrevStepsLeft),
			Reps:       int(row.PrevReps),
			Lapses:     int(row.PrevLapses),
			LastReview: fromTimestamp(row.PrevLastReview),
		},
	}, nil
}

func stateToDB(s domain.State) (string, error) {
	name, ok := stateNames[s]
	if !ok {
		return "", fmt.Errorf("state %d: %w", s, errUnmappable)
	}
	return name, nil
}

func stateFromDB(name string) (domain.State, error) {
	for state, n := range stateNames {
		if n == name {
			return state, nil
		}
	}
	return 0, fmt.Errorf("state %q: %w", name, errUnmappable)
}

func ratingFromDB(name string) (domain.Rating, error) {
	for rating, n := range ratingNames {
		if n == name {
			return rating, nil
		}
	}
	return 0, fmt.Errorf("rating %q: %w", name, errUnmappable)
}

// toInt32s converts counters for INTEGER columns. A plain int32(n) would
// silently wrap values outside the column's range (gosec G115).
func toInt32s(values ...int) ([]int32, error) {
	out := make([]int32, len(values))
	for i, v := range values {
		if v < math.MinInt32 || v > math.MaxInt32 {
			return nil, fmt.Errorf("%d: %w", v, errUnmappable)
		}
		out[i] = int32(v)
	}
	return out, nil
}

func toUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

// toTimestamp stores the zero time as NULL: the domain uses it for "never
// reviewed".
func toTimestamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: !t.IsZero()}
}

// fromTimestamp reads NULL as the zero time, and returns UTC so values compare
// equal to the ones the domain created (pgx returns local time).
func fromTimestamp(ts pgtype.Timestamptz) time.Time {
	if !ts.Valid {
		return time.Time{}
	}
	return ts.Time.UTC()
}

// fromPosition turns a pagination position into the (time, id) pair the
// keyset queries compare rows with. Without a position, '-infinity' sorts
// before every real time, so the first page starts at the beginning.
func fromPosition(after *ports.Position) (pgtype.Timestamptz, pgtype.UUID) {
	if after == nil {
		return pgtype.Timestamptz{InfinityModifier: pgtype.NegativeInfinity, Valid: true}, toUUID(uuid.Nil)
	}
	return pgtype.Timestamptz{Time: after.Due, Valid: true}, toUUID(after.CardID)
}

// toLimit converts a page size for the LIMIT parameter.
func toLimit(limit int) (int32, error) {
	if limit < 1 || limit > math.MaxInt32 {
		return 0, fmt.Errorf("limit %d: %w", limit, errUnmappable)
	}
	return int32(limit), nil
}
