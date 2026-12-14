package mapper

import (
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/review/domain"
	"github.com/google/uuid"
)

func TestCursor_RoundTrip(t *testing.T) {
	// Microseconds survive: that's the precision Postgres stores and compares.
	due := time.Date(2026, time.March, 2, 8, 30, 0, 123456000, time.UTC)
	cardID := uuid.New()

	gotDue, gotID, err := DecodeCursor(EncodeCursor(due, cardID))
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if !gotDue.Equal(due) || gotID != cardID {
		t.Fatalf("expected (%v, %v), got (%v, %v)", due, cardID, gotDue, gotID)
	}
}

func TestDecodeCursor_RejectsAnythingElse(t *testing.T) {
	encode := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	tests := map[string]string{
		"not base64":   "%%%",
		"no separator": encode("2026-03-02T08:30:00Z"),
		"bad time":     encode("yesterday|" + uuid.NewString()),
		"bad id":       encode("2026-03-02T08:30:00Z|not-a-uuid"),
		"empty":        "",
	}
	for name, cursor := range tests {
		if _, _, err := DecodeCursor(cursor); !errors.Is(err, ErrInvalidCursor) {
			t.Errorf("%s: expected ErrInvalidCursor, got %v", name, err)
		}
	}
}

func TestToScheduledCardConnection(t *testing.T) {
	userID := uuid.New()
	first := domain.NewSchedule(userID, uuid.New(), time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC))
	last := domain.NewSchedule(userID, uuid.New(), time.Date(2026, time.March, 2, 0, 0, 0, 0, time.UTC))

	conn, err := ToScheduledCardConnection([]domain.Schedule{first, last}, true)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if len(conn.Edges) != 2 || conn.Edges[0].Node.Schedule.CardID != first.CardID.String() {
		t.Fatalf("expected 2 edges in order, got %+v", conn.Edges)
	}
	if !conn.PageInfo.HasNextPage || conn.PageInfo.EndCursor == nil || *conn.PageInfo.EndCursor != EncodeCursor(last.Due, last.CardID) {
		t.Fatalf("expected endCursor to be the last edge's cursor, got %+v", conn.PageInfo)
	}

	empty, err := ToScheduledCardConnection(nil, false)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if empty.Edges == nil || len(empty.Edges) != 0 || empty.PageInfo.EndCursor != nil || empty.PageInfo.HasNextPage {
		t.Fatalf("expected [] edges and no endCursor for an empty page, got %+v", empty)
	}
}
