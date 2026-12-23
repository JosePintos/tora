package ports

import (
	"context"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/user/domain"
)

// LoginAttempts counts recent failed logins. The count must be shared by every
// running copy of the API, so it can't live in memory.
type LoginAttempts interface {
	// Count adds one attempt and returns how many the current window holds,
	// this one included. A new window starts once the last one is over. Parallel
	// calls must each see a different count, up to one more than the limit.
	Count(ctx context.Context, limit domain.LoginLimit, now time.Time) (int, error)
	// DeleteExpired removes some of the counts whose window is over. Running it as
	// attempts arrive keeps old ones from piling up without a scheduled job.
	DeleteExpired(ctx context.Context, now time.Time) error
	// GiveBack takes one attempt back.
	GiveBack(ctx context.Context, limit domain.LoginLimit) error
	// RecordSuccess forgets the username's attempts and takes one back from the
	// address. The address keeps its other failures: otherwise an attacker could
	// reset them at any time by signing in to an account of their own.
	RecordSuccess(ctx context.Context, byIP, byUsername domain.LoginLimit) error
}
