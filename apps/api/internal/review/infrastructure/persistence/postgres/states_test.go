package postgres

import (
	"maps"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	testdb "github.com/JosePintos/tora/apps/api/test/database"
	"github.com/google/uuid"
)

// covers: spec 0012 AC-6, AC-15
func TestListStates(t *testing.T) {
	db := testdb.New(t)
	repo, queries := New(db), sqlc.New(db)
	userID, cards := createCards(t, queries, 5)
	otherID, otherCards := createCards(t, queries, 1)

	review := func(userID, cardID uuid.UUID, state domain.State) {
		t.Helper()
		log, after := answer(t, domain.NewSchedule(userID, cardID, jan1), domain.Good, jan1)
		after.State = state
		if err := repo.SaveReview(t.Context(), log, after); err != nil {
			t.Fatal(err)
		}
	}
	states := []domain.State{domain.StateLearning, domain.StateReview, domain.StateRelearning}
	want := map[uuid.UUID]domain.State{}
	for i, state := range states {
		review(userID, cards[i], state)
		want[cards[i]] = state
	}
	// Two learners of one card each have a schedule. Only the user's own counts.
	review(otherID, cards[1], domain.StateLearning)
	review(otherID, cards[3], domain.StateReview)
	review(otherID, otherCards[0], domain.StateReview)

	asked := append([]uuid.UUID{otherCards[0], uuid.New()}, cards...)
	if got, err := repo.ListStates(t.Context(), userID, asked); err != nil || !maps.Equal(got, want) {
		t.Errorf("ListStates() = %v, %v, want %v", got, err, want)
	}
	// Only the cards asked for.
	if got, err := repo.ListStates(t.Context(), userID, cards[:1]); err != nil || len(got) != 1 {
		t.Errorf("ListStates() of one card = %v, %v", got, err)
	}
}
