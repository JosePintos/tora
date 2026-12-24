package main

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
		{"production", "production", local, errNotDevelopment},
		{"no environment", "", local, errNotDevelopment},
		{"another machine", "development", "postgres://db.example.com/tora", errNotLocal},
		{"a name that starts like localhost", "development", "postgres://localhost.example.com/tora", errNotLocal},
		{"a second host", "development", "postgres://localhost,db.example.com/tora", errNotLocal},
		{"a host in the query", "development", "postgres://localhost/tora?host=db.example.com", errNotLocal},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{Environment: tt.environment, Database: config.DatabaseConfig{URL: tt.url}}
			if err := checkLocal(cfg); !errors.Is(err, tt.want) {
				t.Errorf("checkLocal() = %v, want %v", err, tt.want)
			}
		})
	}
}
