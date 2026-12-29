package reviewaccess

import (
	"context"
	"errors"
	"maps"
	"testing"

	reviewdomain "github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

type mockReviews struct {
	CardStatesFn func(userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]reviewdomain.State, error)
}

func (m mockReviews) CardStates(_ context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]reviewdomain.State, error) {
	return m.CardStatesFn(userID, cardIDs)
}

// covers: spec 0012 AC-6, AC-15
func TestInReview(t *testing.T) {
	user := uuid.New()
	states := map[uuid.UUID]reviewdomain.State{}
	var cards []uuid.UUID
	for _, state := range []reviewdomain.State{
		reviewdomain.StateReview, reviewdomain.StateNew, reviewdomain.StateLearning, reviewdomain.StateRelearning,
	} {
		id := uuid.New()
		cards = append(cards, id)
		states[id] = state
	}
	adapter := New(mockReviews{CardStatesFn: func(userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]reviewdomain.State, error) {
		if userID != user || len(cardIDs) != len(cards) {
			t.Errorf("asked for %v of %v", cardIDs, userID)
		}
		return states, nil
	}})
	if got, err := adapter.InReview(context.Background(), user, cards); err != nil || !maps.Equal(got, map[uuid.UUID]bool{cards[0]: true}) {
		t.Errorf("InReview() = %v, %v, want only %v", got, err, cards[0])
	}

	errDatabase := errors.New("connection refused")
	broken := New(mockReviews{CardStatesFn: func(uuid.UUID, []uuid.UUID) (map[uuid.UUID]reviewdomain.State, error) { return nil, errDatabase }})
	if _, err := broken.InReview(context.Background(), user, cards); !errors.Is(err, errDatabase) {
		t.Errorf("InReview() = %v, want %v", err, errDatabase)
	}
}
