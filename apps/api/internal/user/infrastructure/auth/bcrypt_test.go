package auth

import (
	"errors"
	"strings"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/apperror"
	"github.com/JosePintos/tora/apps/api/internal/user/application/ports"
)

func TestBcryptHasher_HashAndCompare(t *testing.T) {
	hasher := NewBcryptHasher()

	hash, err := hasher.Hash("correct horse")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if hash == "correct horse" {
		t.Fatal("expected a hash, got the plaintext password")
	}
	if err := hasher.Compare(hash, "correct horse"); err != nil {
		t.Fatalf("expected the right password to match, got %v", err)
	}
	if err := hasher.Compare(hash, "wrong horse"); err == nil {
		t.Fatal("expected the wrong password not to match")
	}
}

func TestBcryptHasher_PasswordLengthLimit(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"72 bytes is accepted", strings.Repeat("a", 72), false},
		{"73 bytes is rejected", strings.Repeat("a", 73), true},
		// The limit is in bytes: 24 Japanese characters are 72 bytes, 25 are 75.
		{"24 kana are accepted", strings.Repeat("あ", 24), false},
		{"25 kana are rejected", strings.Repeat("あ", 25), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewBcryptHasher().Hash(tt.password)
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if !errors.Is(err, ports.ErrPasswordTooLong) {
				t.Fatalf("expected ports.ErrPasswordTooLong, got %v", err)
			}
			if apperror.KindOf(err) != apperror.Invalid {
				t.Fatalf("expected an Invalid error so the client gets BAD_USER_INPUT, got %v", apperror.KindOf(err))
			}
		})
	}
}
