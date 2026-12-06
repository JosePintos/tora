package mapper

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/model"
	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

// ErrInvalidCursor is returned for an `after` argument that isn't a cursor
// this API produced.
var ErrInvalidCursor = apperror.New(apperror.Invalid, "invalid cursor")

// EncodeCursor turns a position in a list ordered by (due, card ID) into an
// opaque cursor. It's base64 so clients treat it as a token rather than build
// or edit one; it isn't a secret, and DecodeCursor validates whatever it gets.
func EncodeCursor(due time.Time, cardID uuid.UUID) string {
	raw := due.UTC().Format(time.RFC3339Nano) + "|" + cardID.String()
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor reverses EncodeCursor. Anything else is ErrInvalidCursor.
func DecodeCursor(cursor string) (time.Time, uuid.UUID, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, ErrInvalidCursor
	}
	dueText, idText, ok := strings.Cut(string(raw), "|")
	if !ok {
		return time.Time{}, uuid.Nil, ErrInvalidCursor
	}
	due, err := time.Parse(time.RFC3339Nano, dueText)
	if err != nil {
		return time.Time{}, uuid.Nil, ErrInvalidCursor
	}
	cardID, err := uuid.Parse(idText)
	if err != nil {
		return time.Time{}, uuid.Nil, ErrInvalidCursor
	}
	return due, cardID, nil
}

// ToScheduledCardConnection maps a page of schedules to a Relay connection.
// Each edge's card is left for the ScheduledCard.card resolver, which loads
// all the page's cards in one batch.
func ToScheduledCardConnection(schedules []domain.Schedule, hasNextPage bool) (*model.ScheduledCardConnection, error) {
	edges := make([]*model.ScheduledCardEdge, 0, len(schedules))
	for _, schedule := range schedules {
		node, err := ToGraphQLCardSchedule(schedule)
		if err != nil {
			return nil, err
		}
		edges = append(edges, &model.ScheduledCardEdge{
			Cursor: EncodeCursor(schedule.Due, schedule.CardID),
			Node:   &model.ScheduledCard{Schedule: node},
		})
	}

	pageInfo := &model.PageInfo{HasNextPage: hasNextPage}
	if len(edges) > 0 {
		pageInfo.EndCursor = &edges[len(edges)-1].Cursor
	}
	return &model.ScheduledCardConnection{Edges: edges, PageInfo: pageInfo}, nil
}
