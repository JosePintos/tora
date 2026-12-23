package services

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/JosePintos/tora/apps/api/internal/user/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/user/domain"
	"github.com/google/uuid"
)

var noon = time.Date(2026, time.March, 2, 12, 0, 0, 0, time.UTC)

type fixedClock struct{ now time.Time }

func (c *fixedClock) Now() time.Time { return c.now }

// fakeLoginAttempts keeps the counts in memory, by the same rules as the
// Postgres adapter. The Fn fields replace a call, to make it fail.
type fakeLoginAttempts struct {
	failures map[string]int
	started  map[string]time.Time

	CountFn         func(domain.LoginLimit) (int, error)
	DeleteExpiredFn func() error
	GiveBackFn      func() error
	RecordSuccessFn func() error
}

func newFakeLoginAttempts() *fakeLoginAttempts {
	return &fakeLoginAttempts{failures: map[string]int{}, started: map[string]time.Time{}}
}

func (f *fakeLoginAttempts) Count(_ context.Context, limit domain.LoginLimit, now time.Time) (int, error) {
	if f.CountFn != nil {
		return f.CountFn(limit)
	}
	if f.failures[limit.Key] == 0 || !f.started[limit.Key].After(domain.LoginWindowExpiry(now)) {
		f.failures[limit.Key] = 0
		f.started[limit.Key] = now
	}
	f.failures[limit.Key] = min(f.failures[limit.Key]+1, limit.MaxFailures+1)
	return f.failures[limit.Key], nil
}

func (f *fakeLoginAttempts) DeleteExpired(context.Context, time.Time) error {
	if f.DeleteExpiredFn != nil {
		return f.DeleteExpiredFn()
	}
	return nil
}

func (f *fakeLoginAttempts) GiveBack(_ context.Context, limit domain.LoginLimit) error {
	if f.GiveBackFn != nil {
		return f.GiveBackFn()
	}
	f.failures[limit.Key]--
	return nil
}

func (f *fakeLoginAttempts) RecordSuccess(_ context.Context, byIP, byUsername domain.LoginLimit) error {
	if f.RecordSuccessFn != nil {
		return f.RecordSuccessFn()
	}
	delete(f.failures, byUsername.Key)
	f.failures[byIP.Key]--
	return nil
}

// loginFixture has one user, alice, whose password is "correct".
type loginFixture struct {
	service  *UserService
	attempts *fakeLoginAttempts
	clock    *fixedClock
	compares int
}

func newLoginFixture() *loginFixture {
	f := &loginFixture{attempts: newFakeLoginAttempts(), clock: &fixedClock{now: noon}}
	repo := &MockUserRepository{GetByUsernameFn: func(_ context.Context, username string) (*domain.User, error) {
		if username != "alice" {
			return nil, nil
		}
		return &domain.User{ID: uuid.New(), Username: "alice", PasswordHash: "hash"}, nil
	}}
	hasher := MockPasswordHasher{CompareFn: func(_, password string) error {
		f.compares++
		if password != "correct" {
			return errors.New("mismatch")
		}
		return nil
	}}
	tokens := &MockTokenProvider{GenerateTokenFn: func(uuid.UUID) (string, error) { return "token", nil }}
	f.service = NewUserService(repo, hasher, tokens, f.attempts, f.clock, false)
	return f
}

func (f *loginFixture) login(username, password, ip string) error {
	token, err := f.service.Login(context.Background(), commands.LoginCommand{Username: username, Password: password, ClientIP: ip})
	if err != nil && token != "" {
		return fmt.Errorf("a failed login returned a token: %w", err)
	}
	return err
}

func (f *loginFixture) failTimes(t *testing.T, n int, username, ip string) {
	t.Helper()
	for i := range n {
		if err := f.login(username, "wrong", ip); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("wrong password %d for %s = %v, want ErrInvalidCredentials", i+1, username, err)
		}
	}
}

func TestLogin_UsernameLimit(t *testing.T) {
	// "nobody" doesn't exist: the answers must be the same, or the limit would
	// reveal which usernames do.
	for _, username := range []string{"alice", "nobody"} {
		t.Run(username, func(t *testing.T) {
			f := newLoginFixture()
			f.failTimes(t, domain.MaxFailuresPerUsername, username, "203.0.113.7")

			// Even the right password is refused, without being checked, and from
			// any address.
			before := f.compares
			err := f.login(username, "correct", "198.51.100.1")
			if !errors.Is(err, domain.ErrTooManyLoginAttempts) || apperror.KindOf(err) != apperror.RateLimited {
				t.Fatalf("11th login = %v, want ErrTooManyLoginAttempts", err)
			}
			if f.compares != before {
				t.Error("the password was checked although the login was refused")
			}
			if got := f.attempts.failures[domain.IPLoginLimit("198.51.100.1").Key]; got != 0 {
				t.Errorf("a login refused by username left %d attempts on the address, want 0", got)
			}

			// A blocked attempt doesn't extend the window.
			f.clock.now = noon.Add(domain.LoginWindow - time.Microsecond)
			if err := f.login(username, "wrong", "203.0.113.7"); !errors.Is(err, domain.ErrTooManyLoginAttempts) {
				t.Errorf("just before the window ends = %v, want ErrTooManyLoginAttempts", err)
			}
			f.clock.now = noon.Add(domain.LoginWindow)
			f.failTimes(t, 1, username, "203.0.113.7")
		})
	}
}

func TestLogin_IPLimit(t *testing.T) {
	const ip = "203.0.113.7"
	f := newLoginFixture()
	for i := range domain.MaxFailuresPerIP {
		f.failTimes(t, 1, fmt.Sprintf("user-%d", i), ip)
	}

	before := f.compares
	if err := f.login("alice", "correct", ip); !errors.Is(err, domain.ErrTooManyLoginAttempts) {
		t.Fatalf("31st login from one address = %v, want ErrTooManyLoginAttempts", err)
	}
	if f.compares != before {
		t.Error("the password was checked although the login was refused")
	}
	if got := f.attempts.failures[domain.UsernameLoginLimit("alice").Key]; got != 0 {
		t.Errorf("a login refused by address left %d attempts on the username, want 0", got)
	}
	if err := f.login("alice", "correct", "198.51.100.1"); err != nil {
		t.Errorf("login from another address = %v, want success", err)
	}
}

func TestLogin_SuccessDoesNotUseUpTheAllowance(t *testing.T) {
	const ip = "203.0.113.7"
	f := newLoginFixture()
	f.failTimes(t, 5, "bob", ip)
	f.failTimes(t, domain.MaxFailuresPerUsername-1, "alice", ip)

	if err := f.login("alice", "correct", ip); err != nil {
		t.Fatalf("10th login with the right password = %v, want success", err)
	}

	if got := f.attempts.failures[domain.UsernameLoginLimit("alice").Key]; got != 0 {
		t.Errorf("alice has %d attempts after a successful login, want 0", got)
	}
	// Only its own attempt is given back. The failures before it stay.
	if got := f.attempts.failures[domain.IPLoginLimit(ip).Key]; got != 14 {
		t.Errorf("the address has %d attempts, want the 14 failures", got)
	}
}

// The limiter fails closed: a login that can't be counted is refused.
func TestLogin_LimiterFailure(t *testing.T) {
	errDatabase := errors.New("connection refused")
	tests := []struct {
		name         string
		breakIt      func(*fakeLoginAttempts)
		wantCompares int
	}{
		{"count by address", func(a *fakeLoginAttempts) {
			a.CountFn = func(domain.LoginLimit) (int, error) { return 0, errDatabase }
		}, 0},
		{"clean up", func(a *fakeLoginAttempts) {
			a.DeleteExpiredFn = func() error { return errDatabase }
		}, 0},
		{"count by username", func(a *fakeLoginAttempts) {
			a.CountFn = func(l domain.LoginLimit) (int, error) {
				if l.MaxFailures == domain.MaxFailuresPerUsername {
					return 0, errDatabase
				}
				return 1, nil
			}
		}, 0},
		{"give back", func(a *fakeLoginAttempts) {
			a.CountFn = func(domain.LoginLimit) (int, error) { return domain.MaxFailuresPerUsername + 1, nil }
			a.GiveBackFn = func() error { return errDatabase }
		}, 0},
		{"record success", func(a *fakeLoginAttempts) {
			a.RecordSuccessFn = func() error { return errDatabase }
		}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newLoginFixture()
			tt.breakIt(f.attempts)

			err := f.login("alice", "correct", "203.0.113.7")
			if !errors.Is(err, errDatabase) || apperror.KindOf(err) != apperror.Internal {
				t.Errorf("Login() = %v, want the database error as Internal", err)
			}
			if f.compares != tt.wantCompares {
				t.Errorf("the password was checked %d times, want %d", f.compares, tt.wantCompares)
			}
		})
	}
}
