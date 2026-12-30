package services

import (
	"context"
	"errors"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/JosePintos/tora/apps/api/internal/card/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/card/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/google/uuid"
)

// ErrCardNotFound is returned when a card doesn't exist or is in a deck the user
// doesn't own. Both cases look the same, so card IDs of other users can't be
// probed.
var ErrCardNotFound = apperror.New(apperror.NotFound, "card not found")

type CardService struct {
	cardRepository   ports.CardRepository
	deckAccess       ports.DeckAccess
	dictionaryAccess ports.DictionaryAccess
	clock            ports.Clock
}

func NewCardService(
	cardRepository ports.CardRepository,
	deckAccess ports.DeckAccess,
	dictionaryAccess ports.DictionaryAccess,
	clock ports.Clock,
) *CardService {
	return &CardService{
		cardRepository:   cardRepository,
		deckAccess:       deckAccess,
		dictionaryAccess: dictionaryAccess,
		clock:            clock,
	}
}

// Create adds a card to a deck the user owns. If the command repeats a request
// that already created a card, it returns that card and adds nothing. A command
// with a dictionary entry that doesn't exist fails with ports.ErrEntryNotFound.
//
// The cards for the kanji to learn are added to the same deck, just before the
// word. It returns only the word's card.
func (s *CardService) Create(ctx context.Context, cmd commands.CreateCardCommand) (*domain.Card, error) {
	card, err := domain.NewCard(cmd.DeckID, cmd.Front, cmd.Back, s.clock.Now())
	if err != nil {
		return nil, err
	}
	if cmd.Reading != nil {
		if err := card.SetReading(*cmd.Reading); err != nil {
			return nil, err
		}
	}
	if cmd.Sentence != nil {
		if err := card.SetSentence(*cmd.Sentence); err != nil {
			return nil, err
		}
	}
	card.DictionaryEntryID = cmd.DictionaryEntryID
	kanji, err := domain.NewWordKanji(cmd.UserID, card, cmd.Kanji)
	if err != nil {
		return nil, err
	}

	if err := s.deckAccess.EnsureOwnsDeck(ctx, cmd.UserID, cmd.DeckID); err != nil {
		return nil, err
	}

	// Only when the link is made. After that the entry may disappear, and the card
	// keeps its number.
	if cmd.DictionaryEntryID != nil {
		if err := s.dictionaryAccess.EnsureEntryExists(ctx, *cmd.DictionaryEntryID); err != nil {
			return nil, err
		}
	}

	// The stored card, not the one built above: for a repeat they differ.
	return s.cardRepository.Create(ctx, card, cmd.RequestID, kanji)
}

// Update replaces the front and back of a card in one of the user's decks, and
// its reading and sentence if the command has them. The card keeps its schedule
// and reviews. It returns ErrCardNotFound if the card is missing or not the user's.
func (s *CardService) Update(ctx context.Context, cmd commands.UpdateCardCommand) (*domain.Card, error) {
	// Reject bad input before touching anything else.
	if err := domain.ValidateSides(cmd.Front, cmd.Back); err != nil {
		return nil, err
	}
	if cmd.Reading != nil {
		if err := domain.ValidateReading(*cmd.Reading); err != nil {
			return nil, err
		}
	}
	if cmd.Sentence != nil {
		if err := domain.ValidateSentence(*cmd.Sentence); err != nil {
			return nil, err
		}
	}

	card, err := s.GetOwned(ctx, cmd.UserID, cmd.CardID)
	if err != nil {
		return nil, err
	}

	if err := card.Edit(cmd.Front, cmd.Back); err != nil {
		return nil, err
	}

	if cmd.Reading != nil {
		if err := card.SetReading(*cmd.Reading); err != nil {
			return nil, err
		}
	}

	if cmd.Sentence != nil {
		if err := card.SetSentence(*cmd.Sentence); err != nil {
			return nil, err
		}
	}

	stored, err := s.cardRepository.Update(ctx, card, ports.Keep{Reading: cmd.Reading == nil, Sentence: cmd.Sentence == nil})
	if err != nil {
		return nil, err
	}
	if stored == nil {
		// Deleted between the check and the update.
		return nil, ErrCardNotFound
	}
	// Not the card built above: its reading and sentence can be older than the stored ones.
	return stored, nil
}

// Delete permanently removes a card in one of the user's decks, along with its
// schedule and reviews. It returns ErrCardNotFound if the card is missing, not
// the user's, or already deleted.
func (s *CardService) Delete(ctx context.Context, userID, cardID uuid.UUID) error {
	if _, err := s.GetOwned(ctx, userID, cardID); err != nil {
		return err
	}

	found, err := s.cardRepository.Delete(ctx, cardID)
	if err != nil {
		return err
	}
	if !found {
		// Another request deleted it between the check and the delete.
		return ErrCardNotFound
	}
	return nil
}

// ListByDeck returns the cards of a deck the user owns, oldest first.
func (s *CardService) ListByDeck(ctx context.Context, userID, deckID uuid.UUID) ([]*domain.Card, error) {
	if err := s.deckAccess.EnsureOwnsDeck(ctx, userID, deckID); err != nil {
		return nil, err
	}

	return s.cardRepository.ListByDeck(ctx, deckID)
}

// ListByDecks returns the cards of several decks the user owns, keyed by deck
// ID, using one ownership check and one query whatever the number of decks.
// Every requested deck has an entry; a deck without cards maps to an empty
// slice. If any deck is missing or not owned, the whole call fails with
// ports.ErrDeckNotFound.
func (s *CardService) ListByDecks(ctx context.Context, userID uuid.UUID, deckIDs []uuid.UUID) (map[uuid.UUID][]*domain.Card, error) {
	result := make(map[uuid.UUID][]*domain.Card, len(deckIDs))
	if len(deckIDs) == 0 {
		return result, nil
	}

	if err := s.deckAccess.EnsureOwnsDecks(ctx, userID, deckIDs); err != nil {
		return nil, err
	}

	cards, err := s.cardRepository.ListByDecks(ctx, deckIDs)
	if err != nil {
		return nil, err
	}

	for _, id := range deckIDs {
		result[id] = []*domain.Card{}
	}
	for _, card := range cards {
		result[card.DeckID] = append(result[card.DeckID], card)
	}

	return result, nil
}

// CountByDecks returns how many cards each of several decks the user owns has,
// keyed by deck ID, using one ownership check and one query whatever the
// number of decks. Every requested deck has an entry; a deck without cards
// maps to 0. If any deck is missing or not owned, the whole call fails with
// ports.ErrDeckNotFound.
func (s *CardService) CountByDecks(ctx context.Context, userID uuid.UUID, deckIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	result := make(map[uuid.UUID]int, len(deckIDs))
	if len(deckIDs) == 0 {
		return result, nil
	}

	if err := s.deckAccess.EnsureOwnsDecks(ctx, userID, deckIDs); err != nil {
		return nil, err
	}

	counts, err := s.cardRepository.CountByDecks(ctx, deckIDs)
	if err != nil {
		return nil, err
	}

	for _, id := range deckIDs {
		result[id] = counts[id]
	}

	return result, nil
}

// GetOwned returns the card if it is in a deck the user owns, or
// ErrCardNotFound. Other contexts use it to check access to a card, for example
// before reviewing it.
func (s *CardService) GetOwned(ctx context.Context, userID, cardID uuid.UUID) (*domain.Card, error) {
	card, err := s.cardRepository.GetByID(ctx, cardID)
	if err != nil {
		return nil, err
	}
	if card == nil {
		return nil, ErrCardNotFound
	}

	// A card belongs to whoever owns its deck. Not owning the deck must look
	// exactly like the card not existing.
	err = s.deckAccess.EnsureOwnsDeck(ctx, userID, card.DeckID)
	if errors.Is(err, ports.ErrDeckNotFound) {
		return nil, ErrCardNotFound
	}
	if err != nil {
		return nil, err
	}
	return card, nil
}

// GetOwnedWithKanji is GetOwned, and also returns how the kanji of the card sound in
// it, in the order of the front. A card that was typed by hand has none, and neither
// does a kanji card.
func (s *CardService) GetOwnedWithKanji(ctx context.Context, userID, cardID uuid.UUID) (*domain.Card, []domain.KanjiReading, error) {
	card, err := s.GetOwned(ctx, userID, cardID)
	if err != nil {
		return nil, nil, err
	}
	readings, err := s.cardRepository.ListKanjiReadings(ctx, cardID)
	if err != nil {
		return nil, nil, err
	}
	return card, readings, nil
}

// GetOwnedMany is the batch version of GetOwned: it returns the cards with the
// given IDs, keyed by ID, checking ownership of all their decks at once. IDs
// of cards that don't exist are left out of the map.
//
// If any card is in a deck the user doesn't own, the whole call fails with
// ErrCardNotFound, so one batch can't reveal another user's cards.
func (s *CardService) GetOwnedMany(ctx context.Context, userID uuid.UUID, cardIDs []uuid.UUID) (map[uuid.UUID]*domain.Card, error) {
	result := make(map[uuid.UUID]*domain.Card, len(cardIDs))
	if len(cardIDs) == 0 {
		return result, nil
	}

	cards, err := s.cardRepository.ListByIDs(ctx, cardIDs)
	if err != nil {
		return nil, err
	}

	seen := make(map[uuid.UUID]bool)
	var deckIDs []uuid.UUID
	for _, card := range cards {
		result[card.ID] = card
		if !seen[card.DeckID] {
			seen[card.DeckID] = true
			deckIDs = append(deckIDs, card.DeckID)
		}
	}
	if len(deckIDs) == 0 {
		return result, nil
	}

	err = s.deckAccess.EnsureOwnsDecks(ctx, userID, deckIDs)
	if errors.Is(err, ports.ErrDeckNotFound) {
		return nil, ErrCardNotFound
	}
	if err != nil {
		return nil, err
	}
	return result, nil
}
