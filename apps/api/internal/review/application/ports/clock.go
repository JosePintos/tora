package ports

import "time"

// Clock tells the review context what time it is.
//
// Scheduling depends on time everywhere: when a card is due, how many days
// passed since the last review. Taking time from a Clock instead of calling
// time.Now lets tests move time forward ("review it again three days later")
// without sleeping.
//
// Implementations should return UTC truncated to microseconds. Postgres stores
// timestamps with microsecond precision, so a time with nanoseconds would not
// compare equal to itself after a round trip through the database.
type Clock interface {
	Now() time.Time
}
