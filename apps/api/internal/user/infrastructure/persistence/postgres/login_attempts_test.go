package postgres

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	"github.com/JosePintos/tora/apps/api/internal/user/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/user/application/services"
	"github.com/JosePintos/tora/apps/api/internal/user/domain"
	testdb "github.com/JosePintos/tora/apps/api/test/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var noon = time.Date(2026, time.March, 2, 12, 0, 0, 0, time.UTC)

func count(t *testing.T, attempts *LoginAttempts, limit domain.LoginLimit, now time.Time) int {
	t.Helper()
	got, err := attempts.Count(context.Background(), limit, now)
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}
	return got
}

// stored returns the saved count, or 0 when there is no row.
func stored(t *testing.T, db *pgxpool.Pool, limit domain.LoginLimit) int {
	t.Helper()
	var failures int
	err := db.QueryRow(context.Background(), `SELECT failures FROM login_attempts WHERE key = $1`, hashKey(limit)).Scan(&failures)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("read count: %v", err)
	}
	return failures
}

func TestLoginAttempts_CountStopsAndRestarts(t *testing.T) {
	attempts := NewLoginAttempts(testdb.New(t))
	limit := domain.UsernameLoginLimit("alice")

	for want := 1; want <= domain.MaxFailuresPerUsername+1; want++ {
		if got := count(t, attempts, limit, noon); got != want {
			t.Fatalf("Count() = %d, want %d", got, want)
		}
	}
	// It stops one past the limit, and blocked attempts don't move the window.
	justBefore := noon.Add(domain.LoginWindow - time.Microsecond)
	if got := count(t, attempts, limit, justBefore); got != domain.MaxFailuresPerUsername+1 {
		t.Errorf("Count() over the limit = %d, want it to stay at %d", got, domain.MaxFailuresPerUsername+1)
	}
	if got := count(t, attempts, limit, noon.Add(domain.LoginWindow)); got != 1 {
		t.Errorf("Count() once the window ended = %d, want 1", got)
	}
	// The restarted window lasts its full length.
	if got := count(t, attempts, limit, noon.Add(2*domain.LoginWindow-time.Microsecond)); got != 2 {
		t.Errorf("Count() in the second window = %d, want 2", got)
	}
}

func TestLoginAttempts_GiveBackAndRecordSuccess(t *testing.T) {
	db := testdb.New(t)
	attempts := NewLoginAttempts(db)
	ctx := context.Background()
	ip, username := domain.IPLoginLimit("203.0.113.7"), domain.UsernameLoginLimit("alice")

	for range 3 {
		count(t, attempts, ip, noon)
		count(t, attempts, username, noon)
	}

	if err := attempts.RecordSuccess(ctx, ip, username); err != nil {
		t.Fatalf("RecordSuccess() error = %v", err)
	}
	if gotIP, gotName := stored(t, db, ip), stored(t, db, username); gotIP != 2 || gotName != 0 {
		t.Errorf("after a success: address %d, username %d, want 2 and 0", gotIP, gotName)
	}

	// The last one deletes the row, and one more is harmless.
	for _, want := range []int{1, 0, 0} {
		if err := attempts.GiveBack(ctx, ip); err != nil {
			t.Fatalf("GiveBack() error = %v", err)
		}
		if got := stored(t, db, ip); got != want {
			t.Errorf("after GiveBack() = %d, want %d", got, want)
		}
	}
}

func TestLoginAttempts_DeleteExpired(t *testing.T) {
	db := testdb.New(t)
	attempts := NewLoginAttempts(db)
	ctx := context.Background()

	for i := range maxExpiredRows + 5 {
		count(t, attempts, domain.UsernameLoginLimit(fmt.Sprintf("old-%d", i)), noon)
	}
	now := noon.Add(domain.LoginWindow)
	current := domain.UsernameLoginLimit("current")
	count(t, attempts, current, now.Add(-time.Microsecond))

	// One call removes only so many; the next takes the rest.
	for _, want := range []int{5 + 1, 1} {
		if err := attempts.DeleteExpired(ctx, now); err != nil {
			t.Fatalf("DeleteExpired() error = %v", err)
		}
		var rows int
		if err := db.QueryRow(ctx, `SELECT count(*) FROM login_attempts`).Scan(&rows); err != nil {
			t.Fatal(err)
		}
		if rows != want {
			t.Errorf("rows left = %d, want %d", rows, want)
		}
	}
	if got := stored(t, db, current); got != 1 {
		t.Errorf("a window that is still open was deleted")
	}
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return noon }

// countingHasher refuses every password and counts how many it was asked about.
type countingHasher struct{ compares atomic.Int32 }

func (*countingHasher) Hash(string) (string, error) { return "hash", nil }

func (h *countingHasher) Compare(string, string) error {
	h.compares.Add(1)
	return errors.New("mismatch")
}

type noTokens struct{}

func (noTokens) GenerateToken(uuid.UUID) (string, error) { return "", errors.New("unexpected token") }
func (noTokens) ParseToken(string) (uuid.UUID, error)    { return uuid.Nil, errors.New("unused") }

// Guesses sent at the same moment must not all pass the limit before the first
// one is recorded (check then act). Only a real database proves that.
func TestLogin_ParallelGuessesCannotPassTheLimit(t *testing.T) {
	const guesses = 50
	tests := []struct {
		name    string
		command func(i int) commands.LoginCommand
		allowed int32
	}{
		{"one username, many addresses", func(i int) commands.LoginCommand {
			return commands.LoginCommand{Username: "alice", Password: "x", ClientIP: fmt.Sprintf("203.0.113.%d", i)}
		}, domain.MaxFailuresPerUsername},
		{"one address, many usernames", func(i int) commands.LoginCommand {
			return commands.LoginCommand{Username: fmt.Sprintf("user-%d", i), Password: "x", ClientIP: "203.0.113.7"}
		}, domain.MaxFailuresPerIP},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := testdb.New(t)
			hasher := &countingHasher{}
			service := services.NewUserService(New(sqlc.New(db)), hasher, noTokens{}, NewLoginAttempts(db), fixedClock{}, false)

			var blocked atomic.Int32
			var wg sync.WaitGroup
			start := make(chan struct{})
			for i := range guesses {
				wg.Go(func() {
					<-start
					_, err := service.Login(context.Background(), tt.command(i))
					switch {
					case errors.Is(err, domain.ErrTooManyLoginAttempts):
						blocked.Add(1)
					case !errors.Is(err, services.ErrInvalidCredentials):
						t.Errorf("Login() = %v", err)
					}
				})
			}
			close(start)
			wg.Wait()

			if got := hasher.compares.Load(); got != tt.allowed {
				t.Errorf("%d of %d guesses reached the password check, want %d", got, guesses, tt.allowed)
			}
			if got := blocked.Load(); got != guesses-tt.allowed {
				t.Errorf("%d guesses were blocked, want %d", got, guesses-tt.allowed)
			}
		})
	}
}

// Postgres can't store a null character, so looking up such a username used to
// fail as an internal error, which anyone could trigger without signing in.
func TestLogin_NullCharacterIsAnUnknownUsername(t *testing.T) {
	db := testdb.New(t)
	hasher := &countingHasher{}
	service := services.NewUserService(New(sqlc.New(db)), hasher, noTokens{}, NewLoginAttempts(db), fixedClock{}, false)

	_, err := service.Login(context.Background(), commands.LoginCommand{Username: "a\x00b", Password: "x", ClientIP: "203.0.113.7"})

	if !errors.Is(err, services.ErrInvalidCredentials) {
		t.Errorf("Login() = %v, want ErrInvalidCredentials", err)
	}
	// The dummy comparison still runs, so the response takes as long as any other.
	if got := hasher.compares.Load(); got != 1 {
		t.Errorf("%d password comparisons, want 1", got)
	}
	if got := stored(t, db, domain.UsernameLoginLimit("a\x00b")); got != 1 {
		t.Errorf("the attempt was counted %d times, want 1", got)
	}
}

// Taking an attempt back either subtracts 1 or deletes the row. Without the row
// lock, two logins could both read "2 left", both subtract, and leave a count of
// 0, which the table refuses. Covers AC-5: a success uses up nothing.
func TestLoginAttempts_ParallelSuccessesGiveBackExactlyTheirOwn(t *testing.T) {
	const logins = 20
	for _, failuresBefore := range []int{0, 5} {
		t.Run(fmt.Sprintf("%d earlier failures", failuresBefore), func(t *testing.T) {
			db := testdb.New(t)
			attempts := NewLoginAttempts(db)
			ip := domain.IPLoginLimit("203.0.113.7")
			for range failuresBefore + logins {
				count(t, attempts, ip, noon)
			}

			var wg sync.WaitGroup
			start := make(chan struct{})
			for i := range logins {
				// Two logins share each username, so they also compete for that row.
				username := domain.UsernameLoginLimit(fmt.Sprintf("user-%d", i/2))
				wg.Go(func() {
					<-start
					if err := attempts.RecordSuccess(context.Background(), ip, username); err != nil {
						t.Errorf("RecordSuccess() error = %v", err)
					}
				})
			}
			close(start)
			wg.Wait()

			if got := stored(t, db, ip); got != failuresBefore {
				t.Errorf("the address has %d attempts, want the %d earlier failures", got, failuresBefore)
			}
		})
	}
}
