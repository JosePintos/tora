package mapper

import (
	"encoding/json"
	"testing"
	"time"

	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
)

// "No story" must not look like an empty story, and a list must never be null. As JSON,
// the generated models leave out what a client gets as null.
//
// covers: spec 0011 AC-9, AC-10, AC-18, and spec 0012 AC-6
func TestToGraphQLCardStories(t *testing.T) {
	date := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name string
		page domain.Page
		want string
	}{
		{
			"every story",
			domain.Page{WordStory: "a letter", KanjiSourceDate: &date, Kanji: []domain.Kanji{{
				Literal: "紙", Meanings: []string{"paper"}, MeaningStory: "threads", Learned: true,
				Readings: []domain.Reading{{Base: "かみ", Sounds: []string{"がみ"}, Story: "a god"}},
			}}},
			`{"card":null,"wordStory":"a letter","kanji":[{"kanji":"紙","meanings":["paper"],"meaningStory":"threads",` +
				`"readings":[{"reading":"かみ","sounds":["がみ"],"story":"a god"}],"learned":true}],"kanjiSourceDate":"2026-12-28"}`,
		},
		{
			"no story and no kanji data",
			domain.Page{Kanji: []domain.Kanji{{Literal: "紙", Readings: []domain.Reading{{Base: "かみ"}}}, {Literal: "手"}}},
			`{"card":null,"kanji":[{"kanji":"紙","meanings":[],"readings":[{"reading":"かみ","sounds":[]}],"learned":false},` +
				`{"kanji":"手","meanings":[],"readings":[],"learned":false}]}`,
		},
		{"no kanji", domain.Page{}, `{"card":null,"kanji":[]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := ToGraphQLCardStories(&carddomain.Card{Front: "手紙"}, &tt.page)
			if got.Card == nil || got.Card.Front != "手紙" {
				t.Errorf("card = %+v, want 手紙", got.Card)
			}
			got.Card = nil // The rest is what this test is about.
			text, err := json.Marshal(got)
			if err != nil || string(text) != tt.want {
				t.Errorf("got  %s, %v\nwant %s", text, err, tt.want)
			}
		})
	}
}
