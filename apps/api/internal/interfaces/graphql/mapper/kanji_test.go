package mapper

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	"github.com/google/uuid"
)

func assertJSON(t *testing.T, got any, want string) {
	t.Helper()
	text, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if string(text) != want {
		t.Errorf("got  %s\nwant %s", text, want)
	}
}

// The schema allows no null in a list, and gqlgen reports a nil slice as one.
//
// covers: spec 0013 AC-9, AC-16
func TestToGraphQLKanjiPage_Empty(t *testing.T) {
	assertJSON(t, ToGraphQLKanjiPage(&domain.KanjiPage{Kanji: "間"}),
		`{"kanji":"間","meanings":[],"onReadings":[],"kunReadings":[],"progress":"NO_CARD","readings":[],"otherWords":[],"hasMore":false}`)
}

// covers: spec 0013 AC-6, AC-8
func TestToGraphQLKanjiPage(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	page := &domain.KanjiPage{
		Kanji: "間", Progress: domain.ProgressLearning, KanjiCardID: &id,
		Readings:   []domain.ReadingGroup{{Base: "けん", Story: "Ken", Words: []domain.WordInGroup{{Word: domain.Word{CardID: id, Front: "人間", Reading: "にんげん", Back: "human"}, Sounds: []string{"げん"}}}}},
		OtherWords: []domain.WordInGroup{{Word: domain.Word{CardID: id, Front: "間", Back: "x"}}},
	}
	assertJSON(t, ToGraphQLKanjiPage(page), `{"kanji":"間","meanings":[],"onReadings":[],"kunReadings":[],"progress":"LEARNING",`+
		`"kanjiCardId":"11111111-1111-1111-1111-111111111111","readings":[{"reading":"けん","story":"Ken","words":[`+
		`{"cardId":"11111111-1111-1111-1111-111111111111","front":"人間","reading":"にんげん","back":"human","sounds":["げん"]}]}],"otherWords":[`+
		`{"cardId":"11111111-1111-1111-1111-111111111111","front":"間","back":"x","sounds":[]}],"hasMore":false}`)
}

// covers: spec 0013 AC-11, AC-12
func TestToGraphQLMyKanji(t *testing.T) {
	assertJSON(t, ToGraphQLMyKanji(&domain.KanjiList{}), `{"kanji":[]}`)
	assertJSON(t, ToGraphQLMyKanji(&domain.KanjiList{Kanji: []domain.ListedKanji{
		{Literal: "間", Meaning: "interval", Words: 3, Progress: domain.ProgressLearned}, {Literal: "鬱"},
	}}), `{"kanji":[{"kanji":"間","meaning":"interval","wordCount":3,"progress":"LEARNED"},{"kanji":"鬱","wordCount":0,"progress":"NO_CARD"}]}`)
}

// covers: spec 0013 AC-1, AC-7, AC-10, AC-16
func TestToGraphQLKanjiPage_Facts(t *testing.T) {
	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	assertJSON(t, ToGraphQLKanjiPage(&domain.KanjiPage{
		Kanji: "間", Meanings: []string{"interval", "space"}, On: []string{"カン", "ケン"}, Kun: []string{"あいだ", "ま"},
		KanjiSourceDate: &date, Progress: domain.ProgressLearned, MeaningStory: "A gate", HasMore: true,
	}), `{"kanji":"間","meanings":["interval","space"],"onReadings":["カン","ケン"],"kunReadings":["あいだ","ま"],`+
		`"kanjiSourceDate":"2026-12-28","progress":"LEARNED","meaningStory":"A gate","readings":[],"otherWords":[],"hasMore":true}`)
	assertJSON(t, ToGraphQLMyKanji(&domain.KanjiList{KanjiSourceDate: &date}), `{"kanjiSourceDate":"2026-12-28","kanji":[]}`)
}
