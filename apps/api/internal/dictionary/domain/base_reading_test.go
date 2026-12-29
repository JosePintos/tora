package domain

import (
	"strings"
	"testing"
	"time"
)

// The readings are as KANJIDIC2 has them.
//
// covers: spec 0011 AC-2, AC-3
func TestBaseReading(t *testing.T) {
	for _, tt := range []struct{ kanji, on, kun, sound, want string }{
		{"紙", "シ", "かみ", "がみ", "かみ"},
		{"食", "ショク ジキ", "く.う く.らう た.べる は.む", "た", "た"},
		{"受", "ジュ", "う.ける -う.け う.かる", "うけ", "う"},
		{"受", "ジュ", "う.ける -う.け う.かる", "う", "う"},
		{"間", "カン ケン", "あいだ ま あい", "けん", "けん"},
		{"間", "カン ケン", "あいだ ま あい", "かん", "かん"},
		{"間", "カン ケン", "あいだ ま あい", "あいだ", "あいだ"},
		{"間", "カン ケン", "あいだ ま あい", "げん", "けん"},
		{"一", "イチ イツ", "ひと- ひと.つ", "いっ", "いち"},
		{"日", "ニチ ジツ", "ひ -び -か", "び", "ひ"},
		{"日", "ニチ ジツ", "ひ -び -か", "にち", "にち"},
		{"日", "ニチ ジツ", "ひ -び -か", "か", "か"},
		{"本", "ホン", "もと", "ぽん", "ほん"},
		{"学", "ガク", "まな.ぶ", "がっ", "がく"},
		{"時", "ジ", "とき -どき", "どき", "とき"},
		{"付", "フ", "つ.ける -つ.ける -づ.ける つ.け つ.く", "づけ", "つ"},
		{"人", "ジン ニン", "ひと -り -と", "り", "り"},
		{"人", "ジン ニン", "ひと -り -と", "びと", "ひと"},
		{"話", "ワ", "はな.す はなし", "はなし", "はなし"},
		{"話", "ワ", "はな.す はなし", "ばなし", "はなし"},

		{"katakana", "ケン", "", "ゲン", "けん"},
		{"no reading matches", "フ", "ちち", "とう", "とう"},
		{"no readings", "", "", "ウツ", "うつ"},
		{"a voiced on'yomi of its own", "カイ ガイ", "", "がい", "がい"},
		{"an ending that is no voiced form", "", "み -べ", "べ", "べ"},
	} {
		t.Run(tt.kanji+" "+tt.sound, func(t *testing.T) {
			kanji := Kanji{Literal: tt.kanji, On: strings.Fields(tt.on), Kun: strings.Fields(tt.kun)}
			if got := BaseReading(kanji, tt.sound); got != tt.want {
				t.Errorf("BaseReading() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestKanaSound(t *testing.T) {
	for text, want := range map[string]string{"がみ": "がみ", "ケン": "けん", "ｹﾞﾝ": "げん", "コー": "こー", "せ、よ": "no", "紙": "no", "": "no"} {
		got, ok := KanaSound(text)
		if !ok {
			got = "no"
		}
		if got != want {
			t.Errorf("KanaSound(%q) = %q, want %q", text, got, want)
		}
	}
}

// Anyone can save a card this long, and opening its page splits it.
//
// covers: spec 0011 AC-4
func TestSplitReading_LongCard(t *testing.T) {
	known := map[string]Kanji{"生": {Kun: strings.Fields("お.う おう う な なま なまな")}}
	done := make(chan bool, 1)
	go func() {
		SplitReading(strings.Repeat("生", 500), strings.Repeat("おう", 500), known)
		SplitReading(strings.Repeat("生", 500), strings.Repeat("なま", 499)+"か", known)
		done <- true
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("a card of 500 kanji and 1,000 kana took more than 5 seconds")
	}
}
