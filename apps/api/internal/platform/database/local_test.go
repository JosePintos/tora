package database

import (
	"errors"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/platform/config"
)

func TestCheckLocal(t *testing.T) {
	const local = "postgres://localhost:5432/tora"

	for _, tt := range []struct {
		name, environment, url string
		want                   error
	}{
		{"localhost", "development", local, nil},
		{"IPv4", "development", "postgres://127.0.0.1:5432/tora", nil},
		{"IPv6", "development", "postgres://[::1]:5432/tora", nil},
		{"production", "production", local, ErrNotDevelopment},
		{"no environment", "", local, ErrNotDevelopment},
		{"another machine", "development", "postgres://db.example.com/tora", ErrNotLocal},
		{"a name that starts like localhost", "development", "postgres://localhost.example.com/tora", ErrNotLocal},
		{"a second host", "development", "postgres://localhost,db.example.com/tora", ErrNotLocal},
		{"a host in the query", "development", "postgres://localhost/tora?host=db.example.com", ErrNotLocal},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{Environment: tt.environment, Database: config.DatabaseConfig{URL: tt.url}}
			if err := CheckLocal(cfg); !errors.Is(err, tt.want) {
				t.Errorf("CheckLocal() = %v, want %v", err, tt.want)
			}
		})
	}
}
