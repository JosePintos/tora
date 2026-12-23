package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/user/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/user/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Repository struct {
	queries *sqlc.Queries
}

func New(queries *sqlc.Queries) *Repository {
	return &Repository{
		queries: queries,
	}
}

// Postgres error details this adapter translates into domain errors.
const (
	pgUniqueViolation      = "23505"
	usersUsernameUniqueKey = "users_username_key" // default name for users.username UNIQUE
)

func (r *Repository) Create(ctx context.Context, user *domain.User) error {
	_, err := r.queries.CreateUser(ctx, toDB(user))

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == pgUniqueViolation &&
		pgErr.ConstraintName == usersUsernameUniqueKey {
		return domain.ErrUsernameTaken
	}

	return err
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	panic("not implemented")
}

func (r *Repository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	// Postgres text can't hold a null character and rejects the query. No stored
	// username can contain one, so there is no such user.
	if strings.ContainsRune(username, 0) {
		return nil, nil
	}

	user, err := r.queries.GetUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return toDomain(user), nil
}

var _ ports.UserRepository = (*Repository)(nil)
