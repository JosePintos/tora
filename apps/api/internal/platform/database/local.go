package database

import (
	"errors"
	"fmt"

	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/jackc/pgx/v5"
)

var (
	ErrNotDevelopment = errors.New("APP_ENV must be development")
	ErrNotLocal       = errors.New("DATABASE_URL must point to this machine")
)

// CheckLocal returns an error unless cfg is for development and its database is
// on this machine. Commands that must never touch production call it first.
func CheckLocal(cfg *config.Config) error {
	if !cfg.IsDevelopment() {
		return ErrNotDevelopment
	}
	// pgx's own parser, so this checks the hosts that it really connects to.
	conn, err := pgx.ParseConfig(cfg.Database.URL)
	if err != nil {
		return fmt.Errorf("read DATABASE_URL: %w", err)
	}
	hosts := []string{conn.Host}
	for _, fallback := range conn.Fallbacks {
		hosts = append(hosts, fallback.Host)
	}
	for _, host := range hosts {
		if host != "localhost" && host != "127.0.0.1" && host != "::1" {
			return ErrNotLocal
		}
	}
	return nil
}
