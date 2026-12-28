package domain

import (
	"strings"
	"testing"
	"time"
)

// testKanji holds the readings as KANJIDIC2 has them.
func testKanji() map[string]Kanji {
	known := map[string]Kanji{}
	for literal, readings := range map[string][2]string{
		"世": {"セイ セ ソウ", "よ"},
		"間": {"カン ケン", "あいだ ま あい"},
		"手": {"シュ ズ", "て て- -て た-"},
		"紙": {"シ", "かみ"},
		"学": {"ガク", "まな.ぶ"},
		"校": {"コウ キョウ", ""},
		"一": {"イチ イツ", "ひと- ひと.つ"},
		"本": {"ホン", "もと"},
		"人": {"ジン ニン", "ひと -り -と"},
		"日": {"ニチ ジツ", "ひ -び -か"},
		"曜": {"ヨウ", ""},
		"受": {"ジュ", "う.ける -う.け う.かる"},
		"付": {"フ", "つ.ける -つ.ける -づ.ける つ.け つ.く"},
		"月": {"ゲツ ガツ", "つき"},
		"話": {"ワ", "はな.す はなし"},
		"帰": {"キ", "かえ.る かえ.す"},
		"道": {"ドウ トウ", "みち"},
		"今": {"コン キン", "いま"},
		"大": {"ダイ タイ", "おお- おお.きい"},
		"明": {"メイ ミョウ ミン", "あ.かり あか.るい あき.らか あ.ける あ.く あ.くる あ.かす"},
		"甲": {"カ カカ", ""},
		"乙": {"カ カカ", ""},
	} {
		known[literal] = Kanji{Literal: literal, On: strings.Fields(readings[0]), Kun: strings.Fields(readings[1])}
	}
	return known
}

// covers: spec 0010 AC-1, AC-4
func TestSplitReading(t *testing.T) {
	known := testKanji()
	for _, tt := range []struct{ writing, reading, want string }{
		{"世間", "せけん", "世せ 間けん"},
		{"世間", "セケン", "世せ 間けん"},
		{"手紙", "てがみ", "手て 紙がみ"},
		{"学校", "がっこう", "学がっ 校こう"},
		{"一本", "いっぽん", "一いっ 本ぽん"},
		{"食べる", "たべる", "食た"}, // Its only kanji, so it needs no list of readings.
		{"お人", "おひと", "人ひと"},
		{"人々", "ひとびと", "人ひと 人びと"},
		{"日曜日", "にちようび", "日にち 曜よう 日び"},
		{"受付", "うけつけ", "受うけ 付つけ"},
		{"一ヶ月", "いっかげつ", "一いっ 月げつ"},
		{"一ケ月", "いっかげつ", "一いっ 月げつ"},
		{"帰り道", "かえりみち", "帰かえ 道みち"},
		{"帰道", "かえりみち", "帰かえり 道みち"},
		{"カップ", "カップ", ""},

		{"今日", "きょう", "no"},
		{"大人", "おとな", "no"},
		{"明日", "あした", "no"},
		{"ＣＤ", "シーディー", "no"},
		{"ＣＤ化", "シーディーか", "no"},
		{"食べる", "のむ", "no"},
		{"食べる", "べる", "no"},
		{"世鬱", "せうつ", "no"}, // The kanji dictionary doesn't have the second one.
		{"々人", "ひとびと", "no"},
		{"世間", "", "no"},
		{"世間", "seken", "no"},
		// か and かか, or かか and か: as good as each other.
		{"甲乙", "かかか", "no"},
	} {
		t.Run(tt.writing+" "+tt.reading, func(t *testing.T) {
			parts, ok := SplitReading(tt.writing, tt.reading, known)
			var texts []string
			for _, part := range parts {
				texts = append(texts, part.Kanji+part.Reading)
			}
			got := strings.Join(texts, " ")
			if !ok {
				got = "no"
			}
			if got != tt.want {
				t.Errorf("SplitReading() = %q, want %q", got, tt.want)
			}
		})
	}
}

// Without remembered results, each kanji would multiply the work.
//
// covers: spec 0010 AC-4
func TestSplitReading_LongWords(t *testing.T) {
	known := map[string]Kanji{}
	var writing strings.Builder
	for i := range MaxSplitKanji + 1 {
		literal := string(rune('一' + i))
		known[literal] = Kanji{Literal: literal, On: []string{"カ", "カカ", "カカカ"}}
		writing.WriteString(literal)
	}
	done := make(chan bool, 1)
	twenty := strings.TrimSuffix(writing.String(), string(rune('一'+MaxSplitKanji)))
	go func() {
		_, ok := SplitReading(twenty, strings.Repeat("か", 40), known)
		done <- ok
	}()
	select {
	case ok := <-done:
		if ok {
			t.Error("a word with many equal splits was split")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a word with 20 kanji took more than 5 seconds")
	}

	if _, ok := SplitReading(twenty, strings.Repeat("か", 20), known); !ok {
		t.Error("a word with 20 kanji wasn't split")
	}
	if _, ok := SplitReading(writing.String(), strings.Repeat("か", 21), known); ok {
		t.Error("a word with 21 kanji was split")
	}
}

func TestIsKanji(t *testing.T) {
	for text, want := range map[string]bool{"世": true, "𠮟": true, "々": false, "せ": false, "A": false, "世間": false, "": false} {
		if got := IsKanji(text); got != want {
			t.Errorf("IsKanji(%q) = %v, want %v", text, got, want)
		}
	}
}

// One example for each rule that the words above don't reach. Each has its own
// readings, so a word can't split because of another rule.
//
// covers: spec 0010 AC-1, AC-4
func TestSplitReading_Rules(t *testing.T) {
	type readings map[string][2]string // on and kun, as KANJIDIC2 has them
	for _, tt := range []struct {
		name, writing, reading, want string
		known                        readings
	}{
		{"a kun reading with its ending", "話家", "はなしか", "話はなし 家か", readings{"話": {"ワ", "はな.し"}, "家": {"カ", ""}}},
		{"the noun of a verb in む", "申込", "もうしこみ", "申もうし 込こみ", readings{"申": {"シン", "もう.す"}, "込": {"", "こ.む"}}},
		{"no noun of a word that isn't a verb", "赤本", "あきほん", "no", readings{"赤": {"", "あ.か"}, "本": {"ホン", ""}}},
		{"readings with a dash", "一人", "ひとり", "一ひと 人り", readings{"一": {"", "ひと-"}, "人": {"", "-り"}}},
		{"voiced inside the word", "会社会", "かいしゃがい", "会かい 社しゃ 会がい", readings{"会": {"カイ", ""}, "社": {"シャ", ""}}},
		{"never voiced at the start", "紙手", "がみて", "no", readings{"紙": {"", "かみ"}, "手": {"", "て"}}},
		{"shortened, and the next sound becomes ぱ", "鉄砲", "てっぽう", "鉄てっ 砲ぽう", readings{"鉄": {"テツ", ""}, "砲": {"ホウ", ""}}},
		{"voiced and shortened at once", "新学期", "しんがっき", "新しん 学がっ 期き", readings{"新": {"シン", ""}, "学": {"カク", ""}, "期": {"キ", ""}}},
		{"shortened from き", "石器", "せっき", "石せっ 器き", readings{"石": {"セキ", ""}, "器": {"キ", ""}}},
		{"shortened from ち", "日記", "にっき", "日にっ 記き", readings{"日": {"ニチ", ""}, "記": {"キ", ""}}},
		{"never shortened at the end", "入学", "にゅうがっ", "no", readings{"入": {"ニュウ", ""}, "学": {"ガク", ""}}},
		// か and かか costs 1, かか and か costs 0.
		{"the cheaper of two splits", "甲乙", "かかか", "甲かか 乙か", readings{"甲": {"カ カカ", ""}, "乙": {"", "か.か"}}},
		{"a tie after a kanji with only one way", "世甲乙", "せかかか", "no", readings{"世": {"セ", ""}, "甲": {"カ カカ", ""}, "乙": {"カ カカ", ""}}},
		{"a verb in わる keeps its る or becomes わり", "終話", "おわわ", "no", readings{"終": {"", "お.わる"}, "話": {"ワ", ""}}},
		{"a small ヶ that sounds like が", "関ヶ原", "せきがはら", "関せき 原はら", readings{"関": {"", "せき"}, "原": {"", "はら"}}},
		{"a small ヵ that sounds like か", "二ヵ国", "にかこく", "二に 国こく", readings{"二": {"ニ", ""}, "国": {"コク", ""}}},
		{"a reading listed twice is no tie", "甲乙", "かき", "甲か 乙き", readings{"甲": {"カ", "か か- -か"}, "乙": {"キ", ""}}},
		{"a kanji without readings", "世乁", "せい", "no", readings{"世": {"セ", ""}, "乁": {"", ""}}},
		{"the long vowel mark", "生ビール", "なまビール", "生なま", nil},
		{"a kanji outside the first 65,536 characters", "𠮟る", "しかる", "𠮟しか", nil},
		{"a small ケ after a kanji at the end isn't a counter", "一ケ", "いっか", "no", nil},
		{"kana with a longer reading", "カップ", "カップル", "no", nil},
		{"the wrong kana before the only kanji", "お茶", "ごちゃ", "no", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			known := map[string]Kanji{}
			for literal, texts := range tt.known {
				known[literal] = Kanji{Literal: literal, On: strings.Fields(texts[0]), Kun: strings.Fields(texts[1])}
			}

			parts, ok := SplitReading(tt.writing, tt.reading, known)

			var texts []string
			for _, part := range parts {
				texts = append(texts, part.Kanji+part.Reading)
			}
			got := strings.Join(texts, " ")
			if !ok {
				got = "no"
			}
			if got != tt.want {
				t.Errorf("SplitReading(%s, %s) = %q, want %q", tt.writing, tt.reading, got, tt.want)
			}
		})
	}
}
