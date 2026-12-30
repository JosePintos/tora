package postgres

import (
	"context"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/card/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	testdb "github.com/JosePintos/tora/apps/api/test/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type kanjiTest struct {
	db     *pgxpool.Pool
	repo   *Repository
	userID uuid.UUID
	deckID uuid.UUID
}

func newKanjiTest(t *testing.T) kanjiTest {
	t.Helper()
	db := testdb.New(t)
	queries := sqlc.New(db)
	test := kanjiTest{db: db, repo: New(db)}
	test.useNewLearner(t, queries)
	return test
}

func (k *kanjiTest) useNewLearner(t *testing.T, queries *sqlc.Queries) {
	t.Helper()
	k.deckID = createDeck(t, queries)
	deck, err := queries.GetDeckByID(t.Context(), toUUID(k.deckID))
	if err != nil {
		t.Fatal(err)
	}
	k.userID = deck.OwnerID.Bytes
}

// word builds a word that brings in all its kanji. Those in known get "I know it".
func (k *kanjiTest) word(t *testing.T, front string, now time.Time, known string) (*domain.Card, domain.WordKanji) {
	t.Helper()
	card, err := domain.NewCard(k.deckID, front, "a word", now)
	if err != nil {
		t.Fatal(err)
	}
	entryID := int32(1)
	card.DictionaryEntryID = &entryID
	var inputs []domain.KanjiInput
	for _, literal := range strings.Split(front, "") {
		input := domain.KanjiInput{Kanji: literal, Readings: []string{"か"}, Choice: domain.KanjiChoiceLearn, Meaning: "a kanji"}
		if strings.Contains(known, literal) {
			input.Choice = domain.KanjiChoiceKnown
		}
		inputs = append(inputs, input)
	}
	kanji, err := domain.NewWordKanji(k.userID, card, inputs)
	if err != nil {
		t.Fatal(err)
	}
	return card, kanji
}

func (k *kanjiTest) save(t *testing.T, front string, now time.Time, known string) *domain.Card {
	t.Helper()
	card, kanji := k.word(t, front, now, known)
	stored, err := k.repo.Create(t.Context(), card, nil, kanji)
	if err != nil {
		t.Fatalf("save %s: %v", front, err)
	}
	return stored
}

func (k *kanjiTest) assertFronts(t *testing.T, want ...string) []*domain.Card {
	t.Helper()
	cards, err := k.repo.ListByDeck(t.Context(), k.deckID)
	if err != nil {
		t.Fatal(err)
	}
	var fronts []string
	for _, card := range cards {
		fronts = append(fronts, card.Front)
	}
	if !slices.Equal(fronts, want) {
		t.Fatalf("got the cards %v, want %v", fronts, want)
	}
	return cards
}

func (k *kanjiTest) assertStatuses(t *testing.T, want map[string]domain.KanjiStatus) {
	t.Helper()
	got, err := k.repo.ListKanjiStatuses(t.Context(), k.userID, []string{"世", "間", "界"})
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("got the statuses %v, %v, want %v", got, err, want)
	}
}

func (k *kanjiTest) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var count int
	if err := k.db.QueryRow(t.Context(), query, args...).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

// covers: spec 0010 AC-8, AC-9, AC-12, AC-16
func TestCreate_KanjiBeforeTheWord(t *testing.T) {
	test := newKanjiTest(t)

	test.save(t, "世間", created, "")
	cards := test.assertFronts(t, "世", "間", "世間")
	if cards[0].KanjiWord != "世間" || cards[0].Reading != "か" || cards[2].KanjiWord != "" {
		t.Errorf("got %+v and %+v", cards[0], cards[2])
	}

	readings, err := test.repo.ListKanjiReadings(t.Context(), cards[2].ID)
	want := []domain.KanjiReading{{Position: 0, Kanji: "世", Reading: "か"}, {Position: 1, Kanji: "間", Reading: "か"}}
	if err != nil || !slices.Equal(readings, want) {
		t.Errorf("ListKanjiReadings() = %v, %v, want %v", readings, err, want)
	}
	if readings, err := test.repo.ListKanjiReadings(t.Context(), cards[0].ID); err != nil || len(readings) != 0 {
		t.Errorf("a kanji card has the readings %v, %v, want none", readings, err)
	}

	// The second word brings in only what is new.
	test.save(t, "世界", created.Add(time.Minute), "")
	test.assertFronts(t, "世", "間", "世間", "界", "世界")
	if got := test.count(t, "SELECT count(*) FROM card_kanji WHERE kanji = '世'"); got != 2 {
		t.Errorf("世 has %d readings, want one for each word", got)
	}
	hasCard := domain.KanjiHasCard
	test.assertStatuses(t, map[string]domain.KanjiStatus{"世": hasCard, "間": hasCard, "界": hasCard})

	// A kanji card is not the word.
	found, err := test.repo.ListForWords(t.Context(), []uuid.UUID{test.deckID}, nil, []string{"世", "世間"})
	if err != nil || len(found) != 1 || found[0].Front != "世間" {
		t.Errorf("ListForWords() = %v, %v, want only 世間", found, err)
	}

	// Another learner starts with nothing, and can have the same kanji.
	test.useNewLearner(t, sqlc.New(test.db))
	test.assertStatuses(t, map[string]domain.KanjiStatus{})
	test.save(t, "世間", created, "")
	test.assertFronts(t, "世", "間", "世間")
}

// covers: spec 0010 AC-2, AC-3, AC-13
func TestCreate_KnownThenLearnedThenDeleted(t *testing.T) {
	test := newKanjiTest(t)

	word := test.save(t, "世間", created, "世間")
	test.assertFronts(t, "世間")
	test.assertStatuses(t, map[string]domain.KanjiStatus{"世": domain.KanjiKnown, "間": domain.KanjiKnown})

	test.save(t, "世界", created.Add(time.Minute), "界")
	cards := test.assertFronts(t, "世間", "世", "世界")
	learned := map[string]domain.KanjiStatus{"世": domain.KanjiHasCard, "間": domain.KanjiKnown, "界": domain.KanjiKnown}
	test.assertStatuses(t, learned)

	// "I know it" doesn't take a card away, and deleting a word keeps the kanji.
	test.save(t, "世", created.Add(2*time.Minute), "世")
	if _, err := test.repo.Delete(t.Context(), word.ID); err != nil {
		t.Fatal(err)
	}
	test.assertStatuses(t, learned)

	if _, err := test.repo.Delete(t.Context(), cards[1].ID); err != nil {
		t.Fatal(err)
	}
	delete(learned, "世")
	test.assertStatuses(t, learned)
}

// covers: spec 0010 AC-9. Without one order for the locks, this ends in a deadlock.
func TestCreate_SharedKanjiAtTheSameMoment(t *testing.T) {
	test := newKanjiTest(t)
	const rounds = 10
	for round := range rounds {
		if _, err := test.db.Exec(t.Context(), "DELETE FROM learner_kanji"); err != nil {
			t.Fatal(err)
		}
		if _, err := test.db.Exec(t.Context(), "DELETE FROM cards"); err != nil {
			t.Fatal(err)
		}
		fronts := []string{"世間", "間世", "世間界", "界間世"}
		errs := make([]error, len(fronts))
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i, front := range fronts {
			card, kanji := test.word(t, front, created, "")
			wg.Go(func() {
				<-start
				_, errs[i] = test.repo.Create(context.Background(), card, nil, kanji)
			})
		}
		close(start)
		wg.Wait()
		for i, err := range errs {
			if err != nil {
				t.Fatalf("round %d: save %s: %v", round, fronts[i], err)
			}
		}
		if got := test.count(t, "SELECT count(*) FROM cards"); got != 7 {
			t.Fatalf("round %d: got %d cards, want 4 words and 3 kanji", round, got)
		}
		if got := test.count(t, "SELECT count(*) FROM learner_kanji k JOIN cards c ON c.id = k.card_id AND c.front = k.kanji"); got != 3 {
			t.Fatalf("round %d: got %d kanji with their own card, want 3", round, got)
		}
	}
}

// covers: spec 0010 AC-8
func TestCreate_KanjiRepeatedRequest(t *testing.T) {
	test := newKanjiTest(t)
	requestID := uuid.New()
	const requests = 6
	ids, errs := make([]uuid.UUID, requests), make([]error, requests)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range requests {
		card, kanji := test.word(t, "世間", created, "")
		wg.Go(func() {
			<-start
			stored, err := test.repo.Create(context.Background(), card, &requestID, kanji)
			if errs[i] = err; err == nil {
				ids[i] = stored.ID
			}
		})
	}
	close(start)
	wg.Wait()
	for i := range requests {
		if errs[i] != nil || ids[i] != ids[0] {
			t.Fatalf("request %d: got %v, %v, want card %v", i, ids[i], errs[i], ids[0])
		}
	}
	test.assertFronts(t, "世", "間", "世間")
	if got := test.count(t, "SELECT count(*) FROM card_kanji"); got != 2 {
		t.Errorf("got %d readings, want 2", got)
	}
}

// covers: spec 0010 AC-8
func TestCreate_KanjiFailureSavesNothing(t *testing.T) {
	test := newKanjiTest(t)
	card, kanji := test.word(t, "世間", created, "")
	kanji.Chosen[1].Card.DeckID = uuid.New() // No such deck.

	if _, err := test.repo.Create(t.Context(), card, nil, kanji); err == nil {
		t.Fatal("a card in a deck that doesn't exist was saved")
	}
	test.assertFronts(t)
	test.assertStatuses(t, map[string]domain.KanjiStatus{})
	if got := test.count(t, "SELECT count(*) FROM card_kanji"); got != 0 {
		t.Errorf("got %d readings, want 0", got)
	}
}

// covers: spec 0010 AC-10
func TestUpdate_NewFrontRemovesKanjiReadings(t *testing.T) {
	test := newKanjiTest(t)
	word := test.save(t, "世間", created, "")
	for _, tt := range []struct {
		front, back string
		want        int
	}{{"世間", "society", 2}, {"世間体", "society", 0}} {
		word.Front, word.Back = tt.front, tt.back
		if _, err := test.repo.Update(t.Context(), word, ports.Keep{Reading: true, Sentence: true}); err != nil {
			t.Fatal(err)
		}
		if got := test.count(t, "SELECT count(*) FROM card_kanji WHERE card_id = $1", toUUID(word.ID)); got != tt.want {
			t.Errorf("after the front %s: %d readings, want %d", tt.front, got, tt.want)
		}
	}
	test.assertFronts(t, "世", "間", "世間体")
}

func (k *kanjiTest) addDeck(t *testing.T) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := k.db.Exec(t.Context(), "INSERT INTO decks (id, owner_id, name, created_at) VALUES ($1, $2, 'Another deck', $3)",
		toUUID(id), toUUID(k.userID), created); err != nil {
		t.Fatal(err)
	}
	return id
}

// covers: spec 0010 AC-9, AC-13. One card for each kanji, across all decks. A deck
// takes its cards with it, so its kanji are new again.
func TestCreate_KanjiAcrossDecks(t *testing.T) {
	test := newKanjiTest(t)
	first := test.deckID
	test.save(t, "世間", created, "")

	test.deckID = test.addDeck(t)
	test.save(t, "世界", created.Add(time.Minute), "")
	test.assertFronts(t, "界", "世界")

	if _, err := test.db.Exec(t.Context(), "DELETE FROM decks WHERE id = $1", toUUID(first)); err != nil {
		t.Fatal(err)
	}
	test.assertStatuses(t, map[string]domain.KanjiStatus{"界": domain.KanjiHasCard})
	test.save(t, "世間", created.Add(2*time.Minute), "")
	test.assertFronts(t, "界", "世界", "世", "間", "世間")
}

// covers: spec 0010 AC-10. The readings are stored for every kanji, also for known
// ones and ones without a choice, but never an empty one.
func TestCreate_StoresEachReadingAtItsPlace(t *testing.T) {
	test := newKanjiTest(t)
	card, err := domain.NewCard(test.deckID, "日曜日の人々", "a word", created)
	if err != nil {
		t.Fatal(err)
	}
	entryID := int32(1)
	card.DictionaryEntryID = &entryID
	kanji, err := domain.NewWordKanji(test.userID, card, []domain.KanjiInput{
		{Kanji: "日", Readings: []string{"にち", "び"}, Choice: domain.KanjiChoiceKnown},
		{Kanji: "曜", Readings: []string{""}, Choice: domain.KanjiChoiceLearn, Meaning: "weekday"},
		{Kanji: "人", Readings: []string{"ひと", "びと"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := test.repo.Create(t.Context(), card, nil, kanji); err != nil {
		t.Fatal(err)
	}

	var got string
	if err := test.db.QueryRow(t.Context(),
		"SELECT string_agg(position || kanji || reading, ' ' ORDER BY position) FROM card_kanji WHERE card_id = $1", toUUID(card.ID)).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := "0日にち 2日び 3人ひと 4人びと"; got != want {
		t.Errorf("stored %q, want %q", got, want)
	}
	if cards := test.assertFronts(t, "曜", "日曜日の人々"); cards[0].Reading != "" || cards[0].Back != "weekday" {
		t.Errorf("got %+v, want 曜 without a reading", cards[0])
	}
}

// covers: spec 0010 AC-13, AC-14. An edited kanji card is still the card of its kanji.
func TestUpdate_KanjiCardStaysTheKanjiCard(t *testing.T) {
	test := newKanjiTest(t)
	test.save(t, "世間", created, "")
	card := test.assertFronts(t, "世", "間", "世間")[0]
	card.Back, card.Reading = "generation", "よ"

	stored, err := test.repo.Update(t.Context(), card, ports.Keep{})

	if err != nil || stored.Back != "generation" || stored.Reading != "よ" || stored.KanjiWord != "世間" {
		t.Fatalf("Update() = %+v, %v, want the new texts, still in 世間", stored, err)
	}
	hasCard := domain.KanjiHasCard
	test.assertStatuses(t, map[string]domain.KanjiStatus{"世": hasCard, "間": hasCard})
}

// covers: spec 0012 AC-6, AC-15
func TestListLearnerKanji(t *testing.T) {
	test := newKanjiTest(t)
	test.save(t, "世間", created, "間")
	card := test.assertFronts(t, "世", "世間")[0]

	kanji := []string{"世", "間", "界"}
	got, err := test.repo.ListLearnerKanji(t.Context(), test.userID, kanji)
	if err != nil || len(got) != 2 {
		t.Fatalf("ListLearnerKanji() = %v, %v, want 世 and 間", got, err)
	}
	if id := got["世"].CardID; id == nil || *id != card.ID {
		t.Errorf("世 has the card %v, want %v", id, card.ID)
	}
	if known, ok := got["間"]; !ok || known.CardID != nil {
		t.Errorf("間 = %+v, %v, want it without a card", known, ok)
	}

	// A deleted kanji card leaves nothing behind.
	if _, err := test.repo.Delete(t.Context(), card.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := test.repo.ListLearnerKanji(t.Context(), test.userID, kanji); err != nil || len(got) != 1 {
		t.Errorf("after the delete: %v, %v, want only 間", got, err)
	}

	test.useNewLearner(t, sqlc.New(test.db))
	if got, err := test.repo.ListLearnerKanji(t.Context(), test.userID, kanji); err != nil || len(got) != 0 {
		t.Errorf("another learner: %v, %v, want nothing", got, err)
	}
}

func (k *kanjiTest) typeWord(t *testing.T, deckID uuid.UUID, front string, now time.Time) *domain.Card {
	t.Helper()
	card, err := domain.NewCard(deckID, front, "a word", now)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := k.repo.Create(t.Context(), card, nil, domain.WordKanji{})
	if err != nil {
		t.Fatal(err)
	}
	return stored
}

// covers: spec 0013 AC-2, AC-10, AC-12, AC-15
func TestListWithKanji(t *testing.T) {
	test := newKanjiTest(t)
	first := test.save(t, "世間", created, "") // Also adds the kanji cards 世 and 間.
	second := test.typeWord(t, test.deckID, "時間", created.Add(time.Minute))
	test.typeWord(t, test.deckID, "世界", created.Add(2*time.Minute))
	third := test.typeWord(t, test.deckID, "間", created.Add(3*time.Minute)) // Typed, so it is a word.
	sameMoment := test.typeWord(t, test.deckID, "人間", created.Add(3*time.Minute))
	otherDeck := createDeck(t, sqlc.New(test.db))
	test.typeWord(t, otherDeck, "仲間", created.Add(4*time.Minute))

	// Cards of one moment are sorted by their ID, the highest first.
	newest := []uuid.UUID{third.ID, sameMoment.ID}
	slices.SortFunc(newest, func(a, b uuid.UUID) int { return strings.Compare(b.String(), a.String()) })
	all := append(newest, second.ID, first.ID)

	for limit, want := range map[int][]uuid.UUID{10: all, 3: all[:3]} {
		cards, err := test.repo.ListWithKanji(t.Context(), []uuid.UUID{test.deckID}, "間", limit)
		if err != nil {
			t.Fatal(err)
		}
		var got []uuid.UUID
		for _, card := range cards {
			got = append(got, card.ID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("limit %d: got %v, want %v", limit, got, want)
		}
	}

	fronts, err := test.repo.ListWordFronts(t.Context(), []uuid.UUID{test.deckID})
	if err != nil || len(fronts) != 5 || !slices.Equal(fronts[:3], []string{"世間", "時間", "世界"}) {
		t.Errorf("ListWordFronts() = %v, %v, want the five words, oldest first", fronts, err)
	}
}

// covers: spec 0013 AC-3
func TestListReadingsOfKanji(t *testing.T) {
	test := newKanjiTest(t)
	save := func(front string, inputs ...domain.KanjiInput) uuid.UUID {
		t.Helper()
		card, err := domain.NewCard(test.deckID, front, "a word", created)
		if err != nil {
			t.Fatal(err)
		}
		entryID := int32(1)
		card.DictionaryEntryID = &entryID
		kanji, err := domain.NewWordKanji(test.userID, card, inputs)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := test.repo.Create(t.Context(), card, nil, kanji); err != nil {
			t.Fatal(err)
		}
		return card.ID
	}
	sunday := save("日曜日", domain.KanjiInput{Kanji: "日", Readings: []string{"にち", "び"}}, domain.KanjiInput{Kanji: "曜", Readings: []string{"よう"}})
	people := save("日々", domain.KanjiInput{Kanji: "日", Readings: []string{"ひ", "び"}})
	typed := test.typeWord(t, test.deckID, "日本", created).ID
	notAsked := save("毎日", domain.KanjiInput{Kanji: "日", Readings: []string{"にち"}})

	got, err := test.repo.ListReadingsOfKanji(t.Context(), []uuid.UUID{people, typed, sunday}, "日")
	if err != nil || len(got) != 2 || !slices.Equal(got[sunday], []string{"にち", "び"}) || !slices.Equal(got[people], []string{"ひ", "び"}) {
		t.Errorf("ListReadingsOfKanji() = %v, %v, want 日曜日 and 日々 in the order of their fronts, without %v", got, err, notAsked)
	}
}

// covers: spec 0013 AC-11, AC-15
func TestListAllLearnerKanji(t *testing.T) {
	test := newKanjiTest(t)
	test.save(t, "世間", created, "間")
	card := test.assertFronts(t, "世", "世間")[0]

	got, err := test.repo.ListAllLearnerKanji(t.Context(), test.userID)
	if err != nil || len(got) != 2 || got["世"].CardID == nil || *got["世"].CardID != card.ID || got["間"].CardID != nil {
		t.Errorf("ListAllLearnerKanji() = %v, %v, want 世 with its card and 間 without", got, err)
	}
	test.useNewLearner(t, sqlc.New(test.db))
	if got, err := test.repo.ListAllLearnerKanji(t.Context(), test.userID); err != nil || len(got) != 0 {
		t.Errorf("another learner: %v, %v, want nothing", got, err)
	}
}

// A word that is a card in two decks has two rows.
//
// covers: spec 0013 AC-2, AC-4
func TestListWithKanji_SeveralDecks(t *testing.T) {
	test := newKanjiTest(t)
	otherDeck := createDeck(t, sqlc.New(test.db))
	oldest := test.typeWord(t, test.deckID, "時間", created)
	copied := test.typeWord(t, otherDeck, "時間", created.Add(time.Minute))
	newest := test.typeWord(t, test.deckID, "人間", created.Add(2*time.Minute))

	cards, err := test.repo.ListWithKanji(t.Context(), []uuid.UUID{test.deckID, otherDeck}, "間", 10)
	if err != nil {
		t.Fatal(err)
	}
	var got []uuid.UUID
	for _, card := range cards {
		got = append(got, card.ID)
	}
	if want := []uuid.UUID{newest.ID, copied.ID, oldest.ID}; !slices.Equal(got, want) {
		t.Errorf("ListWithKanji() = %v, want %v", got, want)
	}
}

// covers: spec 0014 AC-2, AC-6
func TestCreate_OnlyTheWordHasTheSentence(t *testing.T) {
	test := newKanjiTest(t)
	word, kanji := test.word(t, "世間", created, "")
	if err := word.SetSentence("世間は狭い。"); err != nil {
		t.Fatal(err)
	}
	if _, err := test.repo.Create(t.Context(), word, nil, kanji); err != nil {
		t.Fatal(err)
	}

	cards := test.assertFronts(t, "世", "間", "世間")
	if cards[0].Sentence != "" || cards[1].Sentence != "" || cards[2].Sentence != "世間は狭い。" {
		t.Errorf("got the sentences %q, %q and %q, want only the last", cards[0].Sentence, cards[1].Sentence, cards[2].Sentence)
	}
}
