package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

type mockRepository struct {
	SearchFn    func(ctx context.Context, key string, limit int) (ports.Found, error)
	FindKanjiFn func(ctx context.Context, literals []string) (*time.Time, map[string]domain.Kanji, error)
}

func (m *mockRepository) FindKanji(ctx context.Context, literals []string) (*time.Time, map[string]domain.Kanji, error) {
	return m.FindKanjiFn(ctx, literals)
}

func (m *mockRepository) Search(ctx context.Context, key string, limit int) (ports.Found, error) {
	return m.SearchFn(ctx, key, limit)
}

func (m *mockRepository) EntryExists(context.Context, int32) (bool, error) { return true, nil }

func (m *mockRepository) MissingEntries(context.Context, []int32) ([]int32, error) { return nil, nil }

// covers: spec 0008 AC-2
func TestSearch_RefusesBadTextBeforeReading(t *testing.T) {
	service := NewDictionaryService(&mockRepository{SearchFn: func(context.Context, string, int) (ports.Found, error) {
		t.Error("the dictionary was read")
		return ports.Found{}, nil
	}})
	for _, tt := range []struct {
		name, text string
		want       error
	}{
		{"nothing", "", domain.ErrEmptySearch},
		{"only spaces", " 　", domain.ErrEmptySearch},
		{"101 characters", strings.Repeat("あ", 101), domain.ErrBadSearch},
		{"a null character", "あ\x00", domain.ErrBadSearch},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := service.Search(context.Background(), tt.text); !errors.Is(err, tt.want) {
				t.Errorf("Search() error = %v, want %v", err, tt.want)
			}
		})
	}
}

// covers: spec 0008 AC-4
func TestSearch_Limit(t *testing.T) {
	for _, tt := range []struct {
		matches, wantWords int
		wantMore           bool
	}{{0, 0, false}, {20, 20, false}, {21, 20, true}} {
		date := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
		service := NewDictionaryService(&mockRepository{SearchFn: func(_ context.Context, key string, limit int) (ports.Found, error) {
			if want := strings.Repeat("あ", 100); key != want || limit != 21 {
				t.Errorf("searched for %q with limit %d, want %q and 21", key, limit, want)
			}
			found := ports.Found{SourceDate: &date}
			for range tt.matches {
				found.Entries = append(found.Entries, &domain.Entry{Readings: []domain.Reading{{Text: "あ"}}})
			}
			return found, nil
		}})

		result, err := service.Search(context.Background(), strings.Repeat("ア", 100))
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Words) != tt.wantWords || result.HasMore != tt.wantMore || result.SourceDate != &date {
			t.Errorf("%d matches: got %d words, more = %v", tt.matches, len(result.Words), result.HasMore)
		}
		for _, word := range result.Words {
			if len(word.Forms) != 1 {
				t.Errorf("got %d forms, want 1", len(word.Forms))
			}
		}
	}
}
