package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/user/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/user/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.LoginAttempts = (*LoginAttempts)(nil)

// maxExpiredRows caps how many old rows one login cleans up, so no single login
// pays for a large backlog.
const maxExpiredRows = 100

// LoginAttempts stores login counts in Postgres. It holds the pool, not only the
// queries, because taking an attempt back needs a transaction.
type LoginAttempts struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewLoginAttempts(pool *pgxpool.Pool) *LoginAttempts {
	return &LoginAttempts{pool: pool, queries: sqlc.New(pool)}
}

func (a *LoginAttempts) Count(ctx context.Context, limit domain.LoginLimit, now time.Time) (int, error) {
	failures, err := a.queries.CountLoginAttempt(ctx, sqlc.CountLoginAttemptParams{
		Key:       hashKey(limit),
		Now:       pgtype.Timestamptz{Time: now, Valid: true},
		ExpiredAt: expiredAt(now),
		MaxCount:  int64(limit.MaxFailures) + 1,
	})
	return int(failures), err
}

func (a *LoginAttempts) DeleteExpired(ctx context.Context, now time.Time) error {
	return a.queries.DeleteExpiredLoginAttempts(ctx, sqlc.DeleteExpiredLoginAttemptsParams{
		ExpiredAt: expiredAt(now),
		MaxRows:   maxExpiredRows,
	})
}

func expiredAt(now time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: domain.LoginWindowExpiry(now), Valid: true}
}

func (a *LoginAttempts) GiveBack(ctx context.Context, limit domain.LoginLimit) error {
	return pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		return giveBack(ctx, a.queries.WithTx(tx), limit)
	})
}

func (a *LoginAttempts) RecordSuccess(ctx context.Context, byIP, byUsername domain.LoginLimit) error {
	return pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		queries := a.queries.WithTx(tx)
		// Always the username first, then the address. Nothing else locks two
		// rows while waiting, so logins can't deadlock.
		if err := queries.DeleteLoginAttempts(ctx, hashKey(byUsername)); err != nil {
			return err
		}
		return giveBack(ctx, queries, byIP)
	})
}

// giveBack takes one attempt back, and deletes the row when none is left. It
// must run in a transaction: the lock keeps the count from changing in between.
func giveBack(ctx context.Context, queries *sqlc.Queries, limit domain.LoginLimit) error {
	key := hashKey(limit)
	failures, err := queries.LockLoginAttempts(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // expired and cleaned up in the meantime
	}
	if err != nil {
		return err
	}
	if failures <= 1 {
		return queries.DeleteLoginAttempts(ctx, key)
	}
	return queries.DecrementLoginAttempts(ctx, key)
}

// hashKey gives every key the same size, however long the username is. It does
// not make IP addresses anonymous: there are few enough to try them all.
func hashKey(limit domain.LoginLimit) string {
	sum := sha256.Sum256([]byte(limit.Key))
	return hex.EncodeToString(sum[:])
}
