package mapper

import (
	"fmt"
	"math"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/model"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
)

// ToDomainRating maps a GraphQL rating to the domain's. An unknown value maps
// to the zero Rating, which the review service rejects with ErrInvalidRating,
// so the rule about valid ratings stays in one place.
func ToDomainRating(rating model.Rating) domain.Rating {
	switch rating {
	case model.RatingAgain:
		return domain.Again
	case model.RatingHard:
		return domain.Hard
	case model.RatingGood:
		return domain.Good
	case model.RatingEasy:
		return domain.Easy
	default:
		return 0
	}
}

// ToGraphQLCardSchedule maps a schedule to its GraphQL model. It fails only on
// values the domain never produces (an unknown state, a counter beyond int32),
// which would be a bug, not a client error.
func ToGraphQLCardSchedule(schedule domain.Schedule) (*model.CardSchedule, error) {
	state, err := toGraphQLCardState(schedule.State)
	if err != nil {
		return nil, err
	}
	reps, err := toInt32(schedule.Reps)
	if err != nil {
		return nil, fmt.Errorf("mapper: reps: %w", err)
	}
	lapses, err := toInt32(schedule.Lapses)
	if err != nil {
		return nil, fmt.Errorf("mapper: lapses: %w", err)
	}

	// RFC3339Nano keeps the stored microseconds (and drops trailing zeros).
	// Plain RFC3339 would round the due time down to the second, so a client
	// could think a card is due up to a second before the server does.
	result := &model.CardSchedule{
		CardID: schedule.CardID.String(),
		State:  state,
		Due:    schedule.Due.Format(time.RFC3339Nano),
		Reps:   reps,
		Lapses: lapses,
	}
	if !schedule.LastReview.IsZero() {
		lastReview := schedule.LastReview.Format(time.RFC3339Nano)
		result.LastReview = &lastReview
	}
	return result, nil
}

func toGraphQLCardState(state domain.State) (model.CardState, error) {
	switch state {
	case domain.StateNew:
		return model.CardStateNew, nil
	case domain.StateLearning:
		return model.CardStateLearning, nil
	case domain.StateReview:
		return model.CardStateReview, nil
	case domain.StateRelearning:
		return model.CardStateRelearning, nil
	default:
		return "", fmt.Errorf("mapper: unknown card state %d", state)
	}
}

// ToGraphQLStudyStats maps the study counts to their GraphQL model. It fails
// only on a count beyond int32. The time until the next card is capped instead:
// FSRS can plan a card up to 100 years ahead, which is a real value.
func ToGraphQLStudyStats(stats domain.StudyStats) (*model.StudyStats, error) {
	result := &model.StudyStats{CardsByState: &model.CardsByState{}}
	for _, count := range []struct {
		to   *int32
		from int
	}{
		{&result.DueNow, stats.DueNow},
		{&result.NewLeftToday, stats.NewLeftToday()},
		{&result.ReviewedToday, stats.ReviewedToday},
		{&result.CardsByState.New, stats.Cards.New},
		{&result.CardsByState.Learning, stats.Cards.Learning},
		{&result.CardsByState.Review, stats.Cards.Review},
		{&result.CardsByState.Relearning, stats.Cards.Relearning},
		{&result.NewCardsResetInSeconds, stats.NewCardsResetInSeconds()},
	} {
		n, err := ToGraphQLCount(count.from)
		if err != nil {
			return nil, err
		}
		*count.to = n
	}
	if seconds, ok := stats.NextDueInSeconds(); ok {
		capped, err := toInt32(min(seconds, math.MaxInt32))
		if err != nil {
			return nil, fmt.Errorf("mapper: next due: %w", err)
		}
		result.NextDueInSeconds = &capped
	}
	return result, nil
}

// ToGraphQLCount converts a count, such as a deck's number of cards, for
// GraphQL's 32-bit Int. It fails only on a count no real deck reaches.
func ToGraphQLCount(n int) (int32, error) {
	count, err := toInt32(n)
	if err != nil {
		return 0, fmt.Errorf("mapper: count: %w", err)
	}
	return count, nil
}

// toInt32 converts a counter for GraphQL's 32-bit Int, refusing to wrap around.
func toInt32(n int) (int32, error) {
	if n < math.MinInt32 || n > math.MaxInt32 {
		return 0, fmt.Errorf("%d does not fit in a GraphQL Int", n)
	}
	return int32(n), nil
}
