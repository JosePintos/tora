package auth

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/JosePintos/tora/apps/api/internal/user/application/ports"
)

var _ ports.PasswordHasher = (*BcryptHasher)(nil)

type BcryptHasher struct{}

func NewBcryptHasher() *BcryptHasher {
	return &BcryptHasher{}
}

// Hash rejects passwords over 72 bytes (bcrypt's limit) with
// ports.ErrPasswordTooLong, so the client gets BAD_USER_INPUT instead of an
// internal error.
func (b *BcryptHasher) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return "", fmt.Errorf("%w: %w", ports.ErrPasswordTooLong, err)
	}
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// Compare ignores everything after the first 72 bytes of password (bcrypt's
// own behaviour). So a stored 72-byte password also matches any longer input
// that starts with it. That is harmless: matching still requires all 72
// stored bytes, and Hash never stores a longer password.
func (b *BcryptHasher) Compare(hash string, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
