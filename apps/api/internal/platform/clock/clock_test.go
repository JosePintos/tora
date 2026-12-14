package clock

import (
	"testing"
	"time"
)

func TestSystem_Now(t *testing.T) {
	before := time.Now()
	now := System{}.Now()
	after := time.Now()

	if now.Location() != time.UTC {
		t.Errorf("expected UTC, got %v", now.Location())
	}
	if now.Nanosecond()%1000 != 0 {
		t.Errorf("expected microsecond precision, got %d ns", now.Nanosecond())
	}
	if now.Before(before.Truncate(time.Microsecond)) || now.After(after) {
		t.Errorf("expected a time between %v and %v, got %v", before, after, now)
	}
	if now != now.Round(0) {
		t.Error("expected no monotonic clock reading")
	}
}
