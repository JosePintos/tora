package postgres

import (
	"errors"
	"maps"
	"sync"
	"testing"
	"time"

	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	cardpostgres "github.com/JosePintos/tora/apps/api/internal/card/infrastructure/persistence/postgres"
	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/story/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/story/domain"
	testdb "github.com/JosePintos/tora/apps/api/test/database"
	"github.com/JosePintos/tora/apps/api/test/fixtures"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var now = time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)

type storyTest struct {
	db     *pgxpool.Pool
	repo   *Repository
	cards  *cardpostgres.Repository
	userID uuid.UUID
	deckID uuid.UUID
}

func newStoryTest(t *testing.T) storyTest {
	t.Helper()
	db := testdb.New(t)
	queries := sqlc.New(db)
	user := fixtures.CreateUser(t, queries)
	deckID := uuid.New()
	if _, err := queries.CreateDeck(t.Context(), sqlc.CreateDeckParams{ID: toUUID(deckID), OwnerID: user.ID, Name: "deck", CreatedAt: toTime(now)}); err != nil {
		t.Fatal(err)
	}
	return storyTest{db: db, repo: New(queries), cards: cardpostgres.New(db), userID: user.ID.Bytes, deckID: deckID}
}

func (s storyTest) card(t *testing.T, front, kanjiWord string) uuid.UUID {
	t.Helper()
	card, err := carddomain.NewCard(s.deckID, front, "back", now)
	if err != nil {
		t.Fatal(err)
	}
	card.KanjiWord = kanjiWord
	if _, err := s.cards.Create(t.Context(), card, nil, carddomain.WordKanji{}); err != nil {
		t.Fatal(err)
	}
	return card.ID
}

func (s storyTest) assertWord(t *testing.T, cardID uuid.UUID, want string) {
	t.Helper()
	if got, err := s.repo.WordStory(t.Context(), cardID); err != nil || got != want {
		t.Errorf("WordStory() = %q, %v, want %q", got, err, want)
	}
}

func (s storyTest) assertKanji(t *testing.T, userID uuid.UUID, want map[domain.Subject]string) {
	t.Helper()
	if got, err := s.repo.KanjiStories(t.Context(), userID, []string{"世", "間"}); err != nil || !maps.Equal(got, want) {
		t.Errorf("KanjiStories() = %v, %v, want %v", got, err, want)
	}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// covers: spec 0011 AC-1, AC-12, AC-13, AC-15
func TestStories(t *testing.T) {
	test := newStoryTest(t)
	card := test.card(t, "世間", "")
	other := fixtures.CreateUser(t, sqlc.New(test.db)).ID.Bytes

	test.assertWord(t, card, "")
	check(t, test.repo.SaveWordStory(t.Context(), card, "first", now))
	check(t, test.repo.SaveWordStory(t.Context(), card, "second\nline", now.Add(time.Minute)))
	test.assertWord(t, card, "second\nline")
	var updated time.Time
	check(t, test.db.QueryRow(t.Context(), "SELECT updated_at FROM card_stories").Scan(&updated))
	if !updated.Equal(now.Add(time.Minute)) {
		t.Errorf("updated_at = %v, want the time of the last save", updated)
	}
	for range 2 {
		check(t, test.repo.RemoveWordStory(t.Context(), card))
	}
	test.assertWord(t, card, "")

	meaning, ken, kan := domain.Subject{Kanji: "間"}, domain.Subject{Kanji: "間", Reading: "けん"}, domain.Subject{Kanji: "間", Reading: "かん"}
	for subject, story := range map[domain.Subject]string{meaning: "gate", ken: "old", kan: "time", {Kanji: "界"}: "not asked for"} {
		check(t, test.repo.SaveKanjiStory(t.Context(), test.userID, subject, story, now))
	}
	check(t, test.repo.SaveKanjiStory(t.Context(), test.userID, ken, "world", now))
	test.assertKanji(t, test.userID, map[domain.Subject]string{meaning: "gate", ken: "world", kan: "time"})
	test.assertKanji(t, other, map[domain.Subject]string{})

	// Another user's removal touches nothing.
	check(t, test.repo.RemoveKanjiStory(t.Context(), other, ken))
	for range 2 {
		check(t, test.repo.RemoveKanjiStory(t.Context(), test.userID, kan))
	}
	test.assertKanji(t, test.userID, map[domain.Subject]string{meaning: "gate", ken: "world"})
}

// covers: spec 0011 AC-13
func TestSave_AtTheSameMoment(t *testing.T) {
	test := newStoryTest(t)
	card := test.card(t, "世間", "")
	subject := domain.Subject{Kanji: "間", Reading: "けん"}
	const saves = 8

	errs := make(chan error, 2*saves)
	var group sync.WaitGroup
	for range saves {
		group.Go(func() { errs <- test.repo.SaveWordStory(t.Context(), card, "same", now) })
		group.Go(func() { errs <- test.repo.SaveKanjiStory(t.Context(), test.userID, subject, "same", now) })
	}
	group.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	test.assertWord(t, card, "same")
	test.assertKanji(t, test.userID, map[domain.Subject]string{subject: "same"})
}

// covers: spec 0011 AC-15, AC-17
func TestDeletedCard(t *testing.T) {
	test := newStoryTest(t)
	word, kanji := test.card(t, "世間", ""), test.card(t, "間", "世間")
	subject := domain.Subject{Kanji: "間", Reading: "けん"}
	check(t, test.repo.SaveWordStory(t.Context(), word, "a word", now))
	check(t, test.repo.SaveKanjiStory(t.Context(), test.userID, subject, "a kanji", now))

	for _, id := range []uuid.UUID{word, kanji} {
		if found, err := test.cards.Delete(t.Context(), id); err != nil || !found {
			t.Fatalf("Delete() = %v, %v", found, err)
		}
	}

	test.assertWord(t, word, "")
	test.assertKanji(t, test.userID, map[domain.Subject]string{subject: "a kanji"})
	if err := test.repo.SaveWordStory(t.Context(), word, "too late", now); !errors.Is(err, ports.ErrCardNotFound) {
		t.Errorf("a story for a deleted card: %v, want %v", err, ports.ErrCardNotFound)
	}
}
