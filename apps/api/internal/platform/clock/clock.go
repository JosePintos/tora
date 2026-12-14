// Package clock provides the real clock behind the Clock ports.
package clock

import "time"

// System reads the machine's clock.
type System struct{}

// Now returns the current time in UTC, truncated to microseconds.
//
// Postgres stores timestamps with microsecond precision. A time with
// nanoseconds would not equal itself after a round trip through the database,
// which would break comparisons such as the review repository's optimistic
// check on last_review. UTC also drops Go's monotonic clock reading, which
// otherwise takes part in == comparisons.
func (System) Now() time.Time {
	return time.Now().UTC().Truncate(time.Microsecond)
}
