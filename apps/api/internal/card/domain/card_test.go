package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

// created is when the cards of these tests were made.
var created = time.Date(2026, time.December, 28, 9, 0, 0, 0, time.UTC)

func TestCardDomain_NewCard_Success(t *testing.T) {
	deckID := uuid.New()
	front := "Front of the card"
	back := "Back of the card"

	card, err := domain.NewCard(deckID, front, back, created)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if card == nil {
		t.Fatalf("expected card to be created, got nil")
	}
	if card.DeckID != deckID {
		t.Errorf("expected DeckID %v, got %v", deckID, card.DeckID)
	}
	if card.Front != front {
		t.Errorf("expected Front %v, got %v", front, card.Front)
	}
	if card.Back != back {
		t.Errorf("expected Back %v, got %v", back, card.Back)
	}
}

func TestCardDomain_NewCard_EmptyFront(t *testing.T) {
	deckID := uuid.New()
	front := ""
	back := "Back of the card"

	card, err := domain.NewCard(deckID, front, back, created)
	if !errors.Is(err, domain.ErrEmptyCardFront) {
		t.Fatalf("expected error %v, got %v", domain.ErrEmptyCardFront, err)
	}
	if card != nil {
		t.Fatalf("expected card to be nil, got %v", card)
	}
}

func TestCardDomain_NewCard_EmptyBack(t *testing.T) {
	deckID := uuid.New()
	front := "Front of the card"
	back := ""

	card, err := domain.NewCard(deckID, front, back, created)
	if !errors.Is(err, domain.ErrEmptyCardBack) {
		t.Fatalf("expected error %v, got %v", domain.ErrEmptyCardBack, err)
	}
	if card != nil {
		t.Fatalf("expected card to be nil, got %v", card)
	}
}

func TestCardDomain_NewCard_WhiteSpaceFront(t *testing.T) {
	deckID := uuid.New()
	front := "   "
	back := "Back of the card"

	card, err := domain.NewCard(deckID, front, back, created)
	if !errors.Is(err, domain.ErrEmptyCardFront) {
		t.Fatalf("expected error %v, got %v", domain.ErrEmptyCardFront, err)
	}
	if card != nil {
		t.Fatalf("expected card to be nil, got %v", card)
	}
}

func TestCardDomain_NewCard_TrailingFront(t *testing.T) {
	deckID := uuid.New()
	front := "  Front of the card  "
	back := "Back of the card"

	card, err := domain.NewCard(deckID, front, back, created)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if card == nil {
		t.Fatalf("expected card to be created, got nil")
	}
	expectedFront := "Front of the card"
	if card.Front != expectedFront {
		t.Errorf("expected Front %v, got %v", expectedFront, card.Front)
	}
}

func TestCardDomain_NewCard_SideRules(t *testing.T) {
	ok := strings.Repeat("語", domain.MaxCardTextLength)
	tooLong := ok + "語"

	tests := []struct {
		name        string
		front, back string
		wantErr     error
	}{
		{"both sides at the limit", ok, ok, nil},
		// The limit counts characters: 1000 kanji are 3000 bytes and still fit.
		{"front over the limit", tooLong, "back", domain.ErrCardFrontTooLong},
		{"back over the limit", "front", tooLong, domain.ErrCardBackTooLong},
		// Surrounding spaces are trimmed before the length is checked.
		{"padding does not count", "  " + ok + "  ", "back", nil},
		// Postgres can't store one.
		{"front with a null character", "猫\x00", "cat", domain.ErrCardFrontCharacter},
		{"back with a null character", "猫", "cat\x00", domain.ErrCardBackCharacter},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card, err := domain.NewCard(uuid.New(), tt.front, tt.back, created)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr != nil && card != nil {
				t.Fatalf("expected no card on error, got %v", card)
			}
		})
	}
}

func TestCardDomain_Edit(t *testing.T) {
	ok := strings.Repeat("語", domain.MaxCardTextLength)

	tests := []struct {
		name                string
		front, back         string
		wantFront, wantBack string
		wantErr             error
	}{
		{"replaces and trims both sides", " 犬 ", " dog ", "犬", "dog", nil},
		{"both sides at the limit", ok, ok, ok, ok, nil},
		{"blank front", "  ", "dog", "猫", "cat", domain.ErrEmptyCardFront},
		// A valid front must not be kept when the back is rejected.
		{"blank back", "犬", "  ", "猫", "cat", domain.ErrEmptyCardBack},
		{"front over the limit", ok + "語", "dog", "猫", "cat", domain.ErrCardFrontTooLong},
		{"back over the limit", "犬", ok + "語", "猫", "cat", domain.ErrCardBackTooLong},
		{"front with a null character", "犬\x00", "dog", "猫", "cat", domain.ErrCardFrontCharacter},
		{"back with a null character", "犬", "dog\x00", "猫", "cat", domain.ErrCardBackCharacter},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card, err := domain.NewCard(uuid.New(), "猫", "cat", created)
			if err != nil {
				t.Fatalf("failed to build card: %v", err)
			}
			want := *card
			want.Front, want.Back = tt.wantFront, tt.wantBack

			if err := card.Edit(tt.front, tt.back); !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			// Also covers the ID, deck and creation time, which never change.
			if *card != want {
				t.Fatalf("expected %+v, got %+v", want, *card)
			}
		})
	}
}

// covers: spec 0007 AC-4, AC-5
func TestCardDomain_SetReading(t *testing.T) {
	ok := strings.Repeat("ね", domain.MaxCardTextLength)

	tests := []struct {
		name    string
		reading string
		want    string
		wantErr error
	}{
		{"hiragana", "ねこ", "ねこ", nil},
		{"katakana", "ネコ", "ネコ", nil},
		{"half width katakana", "ﾈｺ", "ﾈｺ", nil},
		{"half width with marks", "ｶﾞｰﾙ", "ｶﾞｰﾙ", nil},
		{"long vowel mark", "コーヒー", "コーヒー", nil},
		{"a separate voicing mark", "か\u3099", "か\u3099", nil},
		{"Japanese punctuation", "にち、ひ", "にち、ひ", nil},
		{"Latin punctuation and a space", "にち, ひ", "にち, ひ", nil},
		{"wave dash", "〜さん", "〜さん", nil},
		{"full width tilde", "～さん", "～さん", nil},
		{"middle dot", "アイス・クリーム", "アイス・クリーム", nil},
		{"two lines", "にち\nひ", "にち\nひ", nil},
		{"a wide space inside", "おはよう　ございます", "おはよう　ございます", nil},
		{"rare small katakana", "ㇰ", "ㇰ", nil},
		{"iteration mark", "こゝろ", "こゝろ", nil},

		{"kanji", "猫", "", domain.ErrCardReadingNotKana},
		{"kana and kanji", "ねこ猫", "", domain.ErrCardReadingNotKana},
		{"romaji", "neko", "", domain.ErrCardReadingNotKana},
		{"kana and a digit", "ねこ1", "", domain.ErrCardReadingNotKana},
		{"only punctuation", "、", "", domain.ErrCardReadingNotKana},
		{"only a long vowel mark", "ー", "", domain.ErrCardReadingNotKana},
		{"only half width marks", "ｰﾞﾟ", "", domain.ErrCardReadingNotKana},
		{"only a full width tilde", "～", "", domain.ErrCardReadingNotKana},
		{"Latin tilde", "~さん", "", domain.ErrCardReadingNotKana},
		{"full width letter", "ねこＡ", "", domain.ErrCardReadingNotKana},
		{"emoji", "ねこ🐈", "", domain.ErrCardReadingNotKana},
		{"a hidden character", "ね\u200Bこ", "", domain.ErrCardReadingNotKana},
		{"broken UTF-8", "ね\xff", "", domain.ErrCardReadingNotKana},

		// 1000 kana are 3000 bytes and still fit.
		{"at the limit", ok, ok, nil},
		{"padding does not count", " " + ok + "\n", ok, nil},
		{"over the limit", ok + "ね", "", domain.ErrCardReadingTooLong},

		{"wide spaces at the ends", "　ねこ　", "ねこ", nil},
		{"empty", "", "", nil},
		{"only spaces", " 　\n", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card, err := domain.NewCard(uuid.New(), "猫", "cat", created)
			if err != nil {
				t.Fatalf("failed to build card: %v", err)
			}
			card.Reading = "まえ"
			want := *card
			if tt.wantErr == nil {
				want.Reading = tt.want
			}

			if err := card.SetReading(tt.reading); !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if *card != want {
				t.Fatalf("expected %+v, got %+v", want, *card)
			}
			if err := domain.ValidateReading(tt.reading); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateReading: expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

// covers: spec 0014 AC-5
func TestCardDomain_SetSentence(t *testing.T) {
	ok := strings.Repeat("語", domain.MaxCardTextLength)

	tests := []struct {
		name     string
		sentence string
		want     string
		wantErr  error
	}{
		{"Japanese", "猫が寝ている。", "猫が寝ている。", nil},
		{"Latin text", "The cat (猫) sleeps, 100%.", "The cat (猫) sleeps, 100%.", nil},
		{"two lines", "猫が寝ている。\nThe cat sleeps.", "猫が寝ている。\nThe cat sleeps.", nil},
		{"emoji", "猫🐈", "猫🐈", nil},

		// 1000 characters are 3000 bytes and still fit.
		{"at the limit", ok, ok, nil},
		{"padding does not count", " " + ok + "\n", ok, nil},
		{"over the limit", ok + "語", "", domain.ErrCardSentenceTooLong},
		{"a null character", "猫\x00", "", domain.ErrCardSentenceCharacter},
		{"only a null character", "\x00", "", domain.ErrCardSentenceCharacter},

		{"wide spaces at the ends", "　猫がいる　", "猫がいる", nil},
		{"empty", "", "", nil},
		{"only spaces", " 　\n", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card, err := domain.NewCard(uuid.New(), "猫", "cat", created)
			if err != nil {
				t.Fatalf("failed to build card: %v", err)
			}
			card.Sentence = "前の文。"
			want := *card
			if tt.wantErr == nil {
				want.Sentence = tt.want
			}

			if err := card.SetSentence(tt.sentence); !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if *card != want {
				t.Fatalf("expected %+v, got %+v", want, *card)
			}
			if err := domain.ValidateSentence(tt.sentence); !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateSentence: expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

// covers: spec 0014 AC-6
func TestCardDomain_SetSentence_KanjiCard(t *testing.T) {
	card, err := domain.NewCard(uuid.New(), "間", "interval", created)
	if err != nil {
		t.Fatalf("failed to build card: %v", err)
	}
	card.KanjiWord = "世間"
	want := *card

	for sentence, wantErr := range map[string]error{"世間は狭い。": domain.ErrKanjiSentence, "": nil, " 　": nil} {
		if err := card.SetSentence(sentence); !errors.Is(err, wantErr) {
			t.Errorf("SetSentence(%q) = %v, want %v", sentence, err, wantErr)
		}
		if *card != want {
			t.Errorf("SetSentence(%q) changed the card to %+v", sentence, *card)
		}
	}
}
