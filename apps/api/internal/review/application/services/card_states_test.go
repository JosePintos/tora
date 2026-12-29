package services

import (
	"context"
	"errors"
	"maps"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

// covers: spec 0012 AC-6, AC-15
func TestCardStates(t *testing.T) {
	user, reviewed, fresh := uuid.New(), uuid.New(), uuid.New()
	errDatabase := errors.New("connection refused")
	var fail error
	calls := 0
	d := newDeps()
	d.repo.ListStatesFn = func(_ context.Context, userID uuid.UUID, _ []uuid.UUID) (map[uuid.UUID]domain.State, error) {
		calls++
		if userID != user {
			t.Errorf("asked for user %v, want %v", userID, user)
		}
		if fail != nil {
			return nil, fail
		}
		return map[uuid.UUID]domain.State{reviewed: domain.StateReview}, nil
	}

	if got, err := d.service().CardStates(context.Background(), user, nil); err != nil || len(got) != 0 || calls != 0 {
		t.Errorf("without cards: %v, %v after %d calls, want nothing and no call", got, err, calls)
	}
	want := map[uuid.UUID]domain.State{reviewed: domain.StateReview, fresh: domain.StateNew}
	if got, err := d.service().CardStates(context.Background(), user, []uuid.UUID{reviewed, fresh}); err != nil || !maps.Equal(got, want) {
		t.Errorf("CardStates() = %v, %v, want %v", got, err, want)
	}
	fail = errDatabase
	if got, err := d.service().CardStates(context.Background(), user, []uuid.UUID{reviewed}); got != nil || !errors.Is(err, errDatabase) {
		t.Errorf("CardStates() = %v, %v, want %v", got, err, errDatabase)
	}
}
