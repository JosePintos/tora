package services

import (
	"context"
	"maps"
	"slices"
)

// CountCardsWithoutEntry counts the cards whose dictionary entry is gone, because
// a newer version of the dictionary removed it or joined it into another. These
// cards still work, only their link leads nowhere.
//
// It counts the cards of all users and checks no owner. Only the owner's private
// commands may use it, so never offer it in GraphQL.
func (s *CardService) CountCardsWithoutEntry(ctx context.Context) (int, error) {
	cards, err := s.cardRepository.CountByEntry(ctx)
	if err != nil {
		return 0, err
	}
	missing, err := s.dictionaryAccess.MissingEntries(ctx, slices.Collect(maps.Keys(cards)))
	if err != nil {
		return 0, err
	}
	total := 0
	for _, id := range missing {
		total += cards[id]
	}
	return total, nil
}
