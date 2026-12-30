package postgres

import (
	"github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func toDomain(card sqlc.Card) *domain.Card {
	result := &domain.Card{
		ID:        card.ID.Bytes,
		DeckID:    card.DeckID.Bytes,
		Front:     card.Front,
		Back:      card.Back,
		Reading:   card.Reading,
		Sentence:  card.Sentence,
		KanjiWord: card.KanjiWord,
		CreatedAt: card.CreatedAt.Time,
	}
	if card.DictionaryEntryID.Valid {
		result.DictionaryEntryID = &card.DictionaryEntryID.Int32
	}
	return result
}

func toDB(card *domain.Card, requestID *uuid.UUID) sqlc.CreateCardParams {
	params := sqlc.CreateCardParams{
		ID:        pgtype.UUID{Bytes: card.ID, Valid: true},
		DeckID:    pgtype.UUID{Bytes: card.DeckID, Valid: true},
		Front:     card.Front,
		Back:      card.Back,
		Reading:   card.Reading,
		Sentence:  card.Sentence,
		KanjiWord: card.KanjiWord,
		CreatedAt: pgtype.Timestamptz{Time: card.CreatedAt, Valid: true},
	}
	if requestID != nil {
		params.RequestID = pgtype.UUID{Bytes: *requestID, Valid: true}
	}
	if card.DictionaryEntryID != nil {
		params.DictionaryEntryID = pgtype.Int4{Int32: *card.DictionaryEntryID, Valid: true}
	}
	return params
}
