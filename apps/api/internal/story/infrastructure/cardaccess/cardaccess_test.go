package cardaccess

import (
	"context"
	"errors"
	"reflect"
	"testing"

	cardservices "github.com/JosePintos/tora/apps/api/internal/card/application/services"
	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/story/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	"github.com/google/uuid"
)

type mockCards struct {
	GetOwnedWithKanjiFn func() (*carddomain.Card, []carddomain.KanjiReading, error)
}

func (m mockCards) GetOwnedWithKanji(context.Context, uuid.UUID, uuid.UUID) (*carddomain.Card, []carddomain.KanjiReading, error) {
	return m.GetOwnedWithKanjiFn()
}

func TestCard(t *testing.T) {
	id := uuid.New()
	adapter := New(mockCards{GetOwnedWithKanjiFn: func() (*carddomain.Card, []carddomain.KanjiReading, error) {
		return &carddomain.Card{ID: id, Front: "紙", Reading: "がみ", KanjiWord: "手紙"},
			[]carddomain.KanjiReading{{Position: 0, Kanji: "紙", Reading: "がみ"}}, nil
	}})
	got, err := adapter.Card(context.Background(), uuid.New(), id)
	want := domain.Card{ID: id, Front: "紙", Reading: "がみ", IsKanjiCard: true, Sounds: []domain.Sound{{Kanji: "紙", Text: "がみ"}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Card() = %+v, %v, want %+v", got, err, want)
	}

	errDatabase := errors.New("connection refused")
	for from, want := range map[error]error{cardservices.ErrCardNotFound: ports.ErrCardNotFound, errDatabase: errDatabase} {
		adapter := New(mockCards{GetOwnedWithKanjiFn: func() (*carddomain.Card, []carddomain.KanjiReading, error) { return nil, nil, from }})
		if _, err := adapter.Card(context.Background(), uuid.New(), id); !errors.Is(err, want) {
			t.Errorf("Card() = %v, want %v", err, want)
		}
	}
}
