package services

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/JosePintos/tora/apps/api/internal/user/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/user/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/user/domain"
)

var (
	ErrUserPasswordTooShort = apperror.New(apperror.Invalid, "user password is too short")
	ErrEmptyUsername        = domain.ErrEmptyUsername // alias: the domain owns this rule
	ErrUsernameTooLong      = apperror.New(apperror.Invalid, "username cannot exceed 100 characters")
	ErrUserNotFound         = apperror.New(apperror.NotFound, "user not found")

	// ErrInvalidCredentials is returned by Login for both an unknown username and
	// a wrong password. Using one error (and one response time) for both stops
	// callers from discovering which usernames exist (user enumeration).
	ErrInvalidCredentials = apperror.New(apperror.Unauthenticated, "invalid username or password")

	ErrRegistrationClosed = apperror.New(apperror.Forbidden, "registration is closed")
)

// dummyPassword is hashed once to give Login a real hash to compare against when
// the username does not exist. Its value is irrelevant; it never matches anything
// that grants access.
const dummyPassword = "tora-login-timing-equalizer" //nolint:gosec // G101 false positive: not a credential, it guards nothing

type UserService struct {
	userRepository ports.UserRepository
	passwordHasher ports.PasswordHasher
	tokenProvider  ports.TokenProvider
	loginAttempts  ports.LoginAttempts
	clock          ports.Clock

	registrationOpen bool

	dummyHashOnce sync.Once
	dummyHash     string
}

// NewUserService builds the service. registrationOpen decides whether Register
// accepts new users; Create ignores it.
func NewUserService(
	userRepository ports.UserRepository,
	passwordHasher ports.PasswordHasher,
	tokenProvider ports.TokenProvider,
	loginAttempts ports.LoginAttempts,
	clock ports.Clock,
	registrationOpen bool,
) *UserService {
	return &UserService{
		userRepository:   userRepository,
		passwordHasher:   passwordHasher,
		tokenProvider:    tokenProvider,
		loginAttempts:    loginAttempts,
		clock:            clock,
		registrationOpen: registrationOpen,
	}
}

// Register is public sign up: Create, but only while registration is open. The
// switch is checked before anything else, so a closed API doesn't reveal which
// usernames are taken or spend CPU on hashing.
func (s *UserService) Register(ctx context.Context, cmd commands.CreateUserCommand) (*domain.User, error) {
	if !s.registrationOpen {
		return nil, ErrRegistrationClosed
	}
	return s.Create(ctx, cmd)
}

// Create adds a user whether or not registration is open. Only trusted callers
// may use it, such as the operator's create_user command. Public sign up goes
// through Register.
func (s *UserService) Create(ctx context.Context, cmd commands.CreateUserCommand) (*domain.User, error) {
	if err := validateUserCredentials(cmd.Username, cmd.Password); err != nil {
		return nil, err
	}

	hash, err := s.passwordHasher.Hash(cmd.Password)
	if err != nil {
		return nil, err
	}

	user, err := domain.NewUser(cmd.Username, hash)
	if err != nil {
		return nil, err
	}

	if err := s.userRepository.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	user, err := s.userRepository.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// Login checks a username and password and returns a session token.
//
// The attempt is counted before the password is checked, and given back if the
// login succeeds. Counting afterwards would let parallel guesses all pass the
// limit before the first one is recorded. If counting fails, so does the login.
func (s *UserService) Login(ctx context.Context, cmd commands.LoginCommand) (string, error) {
	byIP, byUsername := domain.IPLoginLimit(cmd.ClientIP), domain.UsernameLoginLimit(cmd.Username)
	if err := s.countLoginAttempt(ctx, byIP, byUsername); err != nil {
		return "", err
	}

	user, err := s.userRepository.GetByUsername(ctx, cmd.Username)
	if err != nil {
		return "", err
	}
	if user == nil {
		// Do the same expensive work as a real login so an unknown username
		// doesn't answer measurably faster than a wrong password.
		s.compareWithDummyHash(cmd.Password)
		return "", ErrInvalidCredentials
	}

	if err := s.passwordHasher.Compare(user.PasswordHash, cmd.Password); err != nil {
		return "", ErrInvalidCredentials
	}

	token, err := s.tokenProvider.GenerateToken(user.ID)
	if err != nil {
		return "", err
	}

	if err := s.loginAttempts.RecordSuccess(ctx, byIP, byUsername); err != nil {
		return "", fmt.Errorf("record successful login: %w", err)
	}

	return token, nil
}

// countLoginAttempt counts the attempt by IP address, then by username, and
// returns domain.ErrTooManyLoginAttempts when either is over its limit. It does
// the same for usernames that don't exist, so the limit doesn't reveal them.
func (s *UserService) countLoginAttempt(ctx context.Context, byIP, byUsername domain.LoginLimit) error {
	now := s.clock.Now()

	failures, err := s.loginAttempts.Count(ctx, byIP, now)
	if err != nil {
		return fmt.Errorf("count login attempt by IP address: %w", err)
	}
	if err := s.loginAttempts.DeleteExpired(ctx, now); err != nil {
		return fmt.Errorf("delete expired login attempts: %w", err)
	}
	if byIP.Exceeded(failures) {
		return domain.ErrTooManyLoginAttempts
	}

	failures, err = s.loginAttempts.Count(ctx, byUsername, now)
	if err != nil {
		return fmt.Errorf("count login attempt by username: %w", err)
	}
	if byUsername.Exceeded(failures) {
		// No password was checked, so this attempt doesn't count against the
		// address. Otherwise one blocked name could block everyone behind it.
		if err := s.loginAttempts.GiveBack(ctx, byIP); err != nil {
			return fmt.Errorf("give back login attempt: %w", err)
		}
		return domain.ErrTooManyLoginAttempts
	}
	return nil
}

// compareWithDummyHash runs a password comparison whose result is ignored. The
// dummy hash is created lazily through the PasswordHasher port, so it uses the
// same algorithm and cost as real password hashes without this service knowing
// which algorithm that is.
func (s *UserService) compareWithDummyHash(password string) {
	s.dummyHashOnce.Do(func() {
		// Hashing a short constant can't fail with bcrypt. If a future hasher
		// did fail, the comparison below fails fast: login stays correct, only
		// the timing protection is lost.
		s.dummyHash, _ = s.passwordHasher.Hash(dummyPassword)
	})
	_ = s.passwordHasher.Compare(s.dummyHash, password)
}

func validateUserCredentials(username string, password string) error {
	if strings.TrimSpace(username) == "" {
		return ErrEmptyUsername
	}

	if utf8.RuneCountInString(username) > 100 {
		return ErrUsernameTooLong
	}
	if len(password) < 8 {
		return ErrUserPasswordTooShort
	}
	return nil
}
