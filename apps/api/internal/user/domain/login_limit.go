package domain

import (
	"time"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
)

// The login limit: how many failed logins one username, and one IP address, may
// have in a window. The username limit protects one account from many machines.
// The IP limit stops one machine from trying a common password on many accounts.
const (
	LoginWindow            = 15 * time.Minute
	MaxFailuresPerUsername = 10
	MaxFailuresPerIP       = 30
)

// ErrTooManyLoginAttempts is returned for a login refused by either limit,
// without checking its password.
var ErrTooManyLoginAttempts = apperror.New(apperror.RateLimited, "too many sign in attempts, try again in a few minutes")

// LoginLimit is what failed logins are counted by, and how many are allowed.
type LoginLimit struct {
	Key         string
	MaxFailures int
}

// UsernameLoginLimit limits logins for a username, exactly as it was typed,
// because usernames are matched exactly.
func UsernameLoginLimit(username string) LoginLimit {
	return LoginLimit{Key: "username:" + username, MaxFailures: MaxFailuresPerUsername}
}

// IPLoginLimit limits logins from an IP address.
func IPLoginLimit(ip string) LoginLimit {
	return LoginLimit{Key: "ip:" + ip, MaxFailures: MaxFailuresPerIP}
}

// Exceeded reports whether an attempt must be refused, given the count that
// includes it.
func (l LoginLimit) Exceeded(failures int) bool {
	return failures > l.MaxFailures
}

// LoginWindowExpiry returns the latest start of a window that is over at now.
func LoginWindowExpiry(now time.Time) time.Time {
	return now.Add(-LoginWindow)
}
