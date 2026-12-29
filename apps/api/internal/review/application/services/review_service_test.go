package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/review/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/JosePintos/tora/apps/api/internal/review/infrastructure/fsrs"
	"github.com/google/uuid"
)

var jan1 = time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)

type fixedClock struct{ now time.Time }

func (c *fixedClock) Now() time.Time { return c.now }

type MockReviewRepository struct {
	GetScheduleFn func(ctx context.Context, userID, cardID uuid.UUID) (*domain.Schedule, error)
	ListStatesFn  func(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]domain.State, error)
	SaveReviewFn  func(ctx context.Context, review *domain.Review, after domain.Schedule) error
	ListDueFn     func(ctx context.Context, userID uuid.UUID, now time.Time, after *ports.Position, limit int) ([]domain.Schedule, error)
	ListNewFn     func(ctx context.Context, userID uuid.UUID, maxTotal int, after *ports.Position, limit int) ([]domain.Schedule, error)
	CountFirstFn  func(ctx context.Context, userID uuid.UUID, since time.Time) (int, error)
	GetStatsFn    func(ctx context.Context, userID uuid.UUID, now, startOfDay time.Time) (domain.StudyStats, error)
	ListCalls     int
	CountCalls    int
	SaveCalls     int
}

func (m *MockReviewRepository) GetSchedule(ctx context.Context, userID, cardID uuid.UUID) (*domain.Schedule, error) {
	if m.GetScheduleFn != nil {
		return m.GetScheduleFn(ctx, userID, cardID)
	}
	return nil, nil
}

func (m *MockReviewRepository) ListStates(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]domain.State, error) {
	if m.ListStatesFn != nil {
		return m.ListStatesFn(ctx, userID, cardIDs)
	}
	return nil, nil
}

func (m *MockReviewRepository) SaveReview(ctx context.Context, review *domain.Review, after domain.Schedule) error {
	m.SaveCalls++
	if m.SaveReviewFn != nil {
		return m.SaveReviewFn(ctx, review, after)
	}
	return nil
}

func (m *MockReviewRepository) ListReviews(context.Context, uuid.UUID, uuid.UUID) ([]*domain.Review, error) {
	return nil, nil
}

func (m *MockReviewRepository) ListDue(ctx context.Context, userID uuid.UUID, now time.Time, after *ports.Position, limit int) ([]domain.Schedule, error) {
	m.ListCalls++
	if m.ListDueFn != nil {
		return m.ListDueFn(ctx, userID, now, after, limit)
	}
	return nil, nil
}

func (m *MockReviewRepository) ListNew(ctx context.Context, userID uuid.UUID, maxTotal int, after *ports.Position, limit int) ([]domain.Schedule, error) {
	m.ListCalls++
	if m.ListNewFn != nil {
		return m.ListNewFn(ctx, userID, maxTotal, after, limit)
	}
	return nil, nil
}

func (m *MockReviewRepository) CountFirstReviewsSince(ctx context.Context, userID uuid.UUID, since time.Time) (int, error) {
	m.CountCalls++
	if m.CountFirstFn != nil {
		return m.CountFirstFn(ctx, userID, since)
	}
	return 0, nil
}

func (m *MockReviewRepository) GetStats(ctx context.Context, userID uuid.UUID, now, startOfDay time.Time) (domain.StudyStats, error) {
	if m.GetStatsFn != nil {
		return m.GetStatsFn(ctx, userID, now, startOfDay)
	}
	return domain.StudyStats{}, nil
}

type MockScheduler struct {
	NextFn func(current domain.Schedule, rating domain.Rating, now time.Time) (domain.Schedule, error)
}

func (m *MockScheduler) Next(current domain.Schedule, rating domain.Rating, now time.Time) (domain.Schedule, error) {
	if m.NextFn != nil {
		return m.NextFn(current, rating, now)
	}
	return wellBehaved(current, now), nil
}

// wellBehaved is what any valid algorithm could return.
func wellBehaved(current domain.Schedule, now time.Time) domain.Schedule {
	next := current
	next.State = domain.StateReview
	next.Stability, next.Difficulty = 3, 5
	next.Reps++
	next.LastReview = now
	next.Due = now.Add(72 * time.Hour)
	return next
}

type MockCardAccess struct {
	EnsureCanReviewFn func(ctx context.Context, userID, cardID uuid.UUID) error
	Calls             int
}

func (m *MockCardAccess) EnsureCanReview(ctx context.Context, userID, cardID uuid.UUID) error {
	m.Calls++
	if m.EnsureCanReviewFn != nil {
		return m.EnsureCanReviewFn(ctx, userID, cardID)
	}
	return nil
}

type deps struct {
	repo      *MockReviewRepository
	scheduler ports.Scheduler
	cards     *MockCardAccess
	clock     *fixedClock
}

func newDeps() deps {
	return deps{
		repo:      &MockReviewRepository{},
		scheduler: &MockScheduler{},
		cards:     &MockCardAccess{},
		clock:     &fixedClock{now: jan1},
	}
}

func (d deps) service() *ReviewService {
	return NewReviewService(d.repo, d.scheduler, d.cards, d.clock)
}

func answerCmd(rating domain.Rating) commands.AnswerCardCommand {
	return commands.AnswerCardCommand{UserID: uuid.New(), CardID: uuid.New(), Rating: rating}
}

func TestAnswer_FirstReviewStartsFromANewSchedule(t *testing.T) {
	d := newDeps()
	cmd := answerCmd(domain.Good)

	var scheduledFrom domain.Schedule
	d.scheduler = &MockScheduler{NextFn: func(current domain.Schedule, _ domain.Rating, now time.Time) (domain.Schedule, error) {
		scheduledFrom = current
		return wellBehaved(current, now), nil
	}}
	var saved *domain.Review
	d.repo.SaveReviewFn = func(_ context.Context, review *domain.Review, _ domain.Schedule) error {
		saved = review
		return nil
	}

	after, err := d.service().Answer(context.Background(), cmd)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	if want := domain.NewSchedule(cmd.UserID, cmd.CardID, jan1); scheduledFrom != want {
		t.Fatalf("expected the algorithm to start from a New schedule, got %+v", scheduledFrom)
	}
	if saved == nil || saved.Rating != domain.Good || !saved.ReviewedAt.Equal(jan1) || saved.Before != scheduledFrom {
		t.Fatalf("expected the review to be saved with the rating, the clock's time and the previous schedule, got %+v", saved)
	}
	if after.Reps != 1 || !after.Due.Equal(jan1.Add(72*time.Hour)) {
		t.Fatalf("expected the new schedule to be returned, got %+v", after)
	}
}

func TestAnswer_LaterReviewStartsFromTheStoredSchedule(t *testing.T) {
	d := newDeps()
	cmd := answerCmd(domain.Easy)
	stored := wellBehaved(domain.NewSchedule(cmd.UserID, cmd.CardID, jan1), jan1)
	d.clock.now = stored.Due
	d.repo.GetScheduleFn = func(context.Context, uuid.UUID, uuid.UUID) (*domain.Schedule, error) {
		return &stored, nil
	}

	var scheduledFrom domain.Schedule
	d.scheduler = &MockScheduler{NextFn: func(current domain.Schedule, _ domain.Rating, now time.Time) (domain.Schedule, error) {
		scheduledFrom = current
		return wellBehaved(current, now), nil
	}}

	after, err := d.service().Answer(context.Background(), cmd)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if scheduledFrom != stored {
		t.Fatalf("expected the algorithm to start from the stored schedule, got %+v", scheduledFrom)
	}
	if after.Reps != 2 {
		t.Fatalf("expected the second review to be counted, got %d reps", after.Reps)
	}
}

func TestAnswer_InvalidRatingIsRejectedFirst(t *testing.T) {
	d := newDeps()

	_, err := d.service().Answer(context.Background(), answerCmd(0))

	if !errors.Is(err, domain.ErrInvalidRating) {
		t.Fatalf("expected ErrInvalidRating, got %v", err)
	}
	if d.cards.Calls != 0 || d.repo.SaveCalls != 0 {
		t.Fatalf("expected nothing to be checked or saved, got %d access checks and %d saves", d.cards.Calls, d.repo.SaveCalls)
	}
}

func TestAnswer_CardNotReviewable(t *testing.T) {
	d := newDeps()
	d.cards.EnsureCanReviewFn = func(context.Context, uuid.UUID, uuid.UUID) error { return ports.ErrCardNotFound }
	d.repo.GetScheduleFn = func(context.Context, uuid.UUID, uuid.UUID) (*domain.Schedule, error) {
		t.Fatal("must not read the schedule of a card the user can't review")
		return nil, nil
	}

	_, err := d.service().Answer(context.Background(), answerCmd(domain.Good))

	if !errors.Is(err, ports.ErrCardNotFound) {
		t.Fatalf("expected ErrCardNotFound, got %v", err)
	}
	if d.repo.SaveCalls != 0 {
		t.Fatalf("expected nothing saved, got %d saves", d.repo.SaveCalls)
	}
}

func TestAnswer_BadAlgorithmResultIsNotSaved(t *testing.T) {
	d := newDeps()
	d.scheduler = &MockScheduler{NextFn: func(current domain.Schedule, _ domain.Rating, now time.Time) (domain.Schedule, error) {
		next := wellBehaved(current, now)
		next.Reps = current.Reps // forgot to count the review
		return next, nil
	}}

	_, err := d.service().Answer(context.Background(), answerCmd(domain.Good))

	if !errors.Is(err, domain.ErrInconsistentReview) {
		t.Fatalf("expected ErrInconsistentReview, got %v", err)
	}
	if d.repo.SaveCalls != 0 {
		t.Fatalf("expected an inconsistent schedule not to be saved, got %d saves", d.repo.SaveCalls)
	}
}

func TestAnswer_ErrorsArePassedThrough(t *testing.T) {
	errDatabase := errors.New("connection refused")
	errAlgorithm := errors.New("fsrs: invalid stability")

	tests := []struct {
		name  string
		setup func(*deps)
		want  error
	}{
		{"reading the schedule fails", func(d *deps) {
			d.repo.GetScheduleFn = func(context.Context, uuid.UUID, uuid.UUID) (*domain.Schedule, error) { return nil, errDatabase }
		}, errDatabase},
		{"the algorithm fails", func(d *deps) {
			d.scheduler = &MockScheduler{NextFn: func(domain.Schedule, domain.Rating, time.Time) (domain.Schedule, error) {
				return domain.Schedule{}, errAlgorithm
			}}
		}, errAlgorithm},
		{"answered elsewhere in between", func(d *deps) {
			d.repo.SaveReviewFn = func(context.Context, *domain.Review, domain.Schedule) error { return domain.ErrReviewConflict }
		}, domain.ErrReviewConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := newDeps()
			tt.setup(&d)

			after, err := d.service().Answer(context.Background(), answerCmd(domain.Good))

			if !errors.Is(err, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, err)
			}
			if after != (domain.Schedule{}) {
				t.Fatalf("expected no schedule on failure, got %+v", after)
			}
		})
	}
}

func TestAnswer_AnsweredElsewhereAfterOurClockRead(t *testing.T) {
	// The stored answer is a millisecond later than our now: another request
	// (or an instance with a slightly faster clock) saved it between reading
	// the clock and loading the schedule.
	d := newDeps()
	d.repo.GetScheduleFn = func(_ context.Context, userID, cardID uuid.UUID) (*domain.Schedule, error) {
		s := domain.NewSchedule(userID, cardID, jan1)
		s.LastReview = jan1.Add(time.Millisecond)
		s.Reps = 1
		return &s, nil
	}

	_, err := d.service().Answer(context.Background(), answerCmd(domain.Good))

	if !errors.Is(err, domain.ErrReviewConflict) {
		t.Fatalf("expected ErrReviewConflict, got %v", err)
	}
	if d.repo.SaveCalls != 0 {
		t.Fatalf("expected nothing saved, got %d saves", d.repo.SaveCalls)
	}
}

func TestAnswer_WithFSRS(t *testing.T) {
	// The real algorithm (pure code, no I/O) through the service: a card
	// answered Good each time it comes due is scheduled further out each time.
	d := newDeps()
	d.scheduler = fsrs.New()
	cmd := answerCmd(domain.Good)

	var stored *domain.Schedule
	d.repo.GetScheduleFn = func(context.Context, uuid.UUID, uuid.UUID) (*domain.Schedule, error) { return stored, nil }
	d.repo.SaveReviewFn = func(_ context.Context, _ *domain.Review, after domain.Schedule) error {
		stored = &after
		return nil
	}

	var previous time.Duration
	for i := range 5 {
		after, err := d.service().Answer(context.Background(), cmd)
		if err != nil {
			t.Fatalf("answer %d: unexpected error %v", i+1, err)
		}
		interval := after.Due.Sub(d.clock.now)
		if interval < previous {
			t.Fatalf("answer %d: interval shrank from %v to %v", i+1, previous, interval)
		}
		previous = interval
		d.clock.now = after.Due // come back exactly when it's due
	}
	if stored.Reps != 5 || stored.State != domain.StateReview {
		t.Fatalf("expected 5 reviews ending in Review, got %+v", *stored)
	}
}
