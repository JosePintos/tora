package ports

import "time"

// Clock tells the card context what time it is. Implementations should return UTC
// truncated to microseconds, the precision that Postgres stores.
type Clock interface {
	Now() time.Time
}
