package ports

import "time"

// Clock tells the user context what time it is, so tests can move past a login
// limit without sleeping. Implementations should return UTC truncated to
// microseconds, the precision Postgres stores.
type Clock interface {
	Now() time.Time
}
