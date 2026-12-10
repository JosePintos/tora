package ports

import "github.com/JosePintos/tora/apps/api/internal/apperror"

// ErrPasswordTooLong is returned by Hash when the password is longer than the
// hashing algorithm accepts. Each adapter decides its own limit (bcrypt: 72
// bytes), so the service never needs to know which algorithm is in use.
var ErrPasswordTooLong = apperror.New(apperror.Invalid, "user password is too long")

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}
