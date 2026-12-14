package cardaccess

import (
	"context"
	"errors"
	"testing"

	cardservices "github.com/JosePintos/tora/apps/api/internal/card/application/services"
	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	"github.com/google/uuid"
)

type mockCardOwnership struct {
	GetOwnedFn func(ctx context.Context, userID, cardID uuid.UUID) (*domain.Card, error)
}

func (m mockCardOwnership) GetOwned(ctx context.Context, userID, cardID uuid.UUID) (*domain.Card, error) {
	return m.GetOwnedFn(ctx, userID, cardID)
}

func TestEnsureCanReview(t *testing.T) {
	errDatabase := errors.New("connection refused")

	tests := []struct {
		name    string
		card    *domain.Card
		err     error
		wantErr error
	}{
		{name: "own card", card: &domain.Card{}},
		{name: "card context's not-found becomes ours", err: cardservices.ErrCardNotFound, wantErr: ports.ErrCardNotFound},
		{name: "other failures pass through", err: errDatabase, wantErr: errDatabase},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adapter := New(mockCardOwnership{GetOwnedFn: func(context.Context, uuid.UUID, uuid.UUID) (*domain.Card, error) {
				return tt.card, tt.err
			}})

			err := adapter.EnsureCanReview(context.Background(), uuid.New(), uuid.New())

			if tt.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}
