package config

import (
	"errors"
	"fmt"
	"os"
)

// MinSecretLength is the shortest secret accepted in production. Anything
// shorter could be guessed offline: one valid JWT is enough to try secrets
// against without ever calling the API.
const MinSecretLength = 32

type Config struct {
	Environment string
	Server      ServerConfig
	Database    DatabaseConfig
	JWT         JWTConfig
	// RegistrationEnabled opens the public register mutation. It is true only
	// when REGISTRATION_ENABLED is exactly "true", so a missing or misspelled
	// setting leaves registration closed.
	RegistrationEnabled bool
}

type ServerConfig struct {
	Port string
	// OriginSecret proves that a request came through CloudFront. When it is
	// empty (locally) the check is off.
	OriginSecret string
}

type DatabaseConfig struct {
	URL string
}

type JWTConfig struct {
	Secret string
}

func Load() *Config {
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	return &Config{
		Environment: os.Getenv("APP_ENV"),
		Server: ServerConfig{
			Port:         port,
			OriginSecret: os.Getenv("ORIGIN_SECRET"),
		},
		Database: DatabaseConfig{
			URL: os.Getenv("DATABASE_URL"),
		},
		JWT: JWTConfig{
			Secret: os.Getenv("JWT_SECRET"),
		},
		RegistrationEnabled: os.Getenv("REGISTRATION_ENABLED") == "true",
	}
}

// Validate reports every setting that stops the server from starting. Its
// messages name the settings and never include their values.
func (c *Config) Validate() error {
	if !c.IsProduction() {
		if c.JWT.Secret == "" {
			return errors.New("JWT_SECRET must be set")
		}
		return nil
	}

	var errs []error
	if c.Database.URL == "" {
		errs = append(errs, errors.New("DATABASE_URL must be set"))
	}
	for _, secret := range []struct{ name, value string }{
		{"JWT_SECRET", c.JWT.Secret},
		{"ORIGIN_SECRET", c.Server.OriginSecret},
	} {
		switch {
		case secret.value == "":
			errs = append(errs, fmt.Errorf("%s must be set", secret.name))
		case len(secret.value) < MinSecretLength:
			errs = append(errs, fmt.Errorf("%s must have at least %d characters", secret.name, MinSecretLength))
		}
	}
	return errors.Join(errs...)
}

// IsDevelopment reports whether APP_ENV is "development". Settings that are
// only safe locally, such as GraphQL introspection, check this, so they stay
// off when APP_ENV is unset or misspelled.
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsProduction reports whether APP_ENV is "production", which turns on strict
// setting checks and JSON logs.
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}
