package config

import (
	"strings"
	"testing"
)

func TestLoad_RegistrationIsOpenOnlyWhenExactlyTrue(t *testing.T) {
	for value, want := range map[string]bool{
		"":      false,
		"false": false,
		"1":     false,
		"TRUE":  false,
		"true ": false,
		"true":  true,
	} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("REGISTRATION_ENABLED", value)
			if got := Load().RegistrationEnabled; got != want {
				t.Errorf("RegistrationEnabled = %v for %q, want %v", got, value, want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	const url = "postgres://localhost/tora"
	long := strings.Repeat("s", MinSecretLength)
	short := long[1:]

	production := func(url, jwt, origin string) Config {
		return Config{
			Environment: "production",
			Server:      ServerConfig{OriginSecret: origin},
			Database:    DatabaseConfig{URL: url},
			JWT:         JWTConfig{Secret: jwt},
		}
	}

	for _, tt := range []struct {
		name   string
		config Config
		// wantNamed are the settings the error must name. None means valid.
		wantNamed []string
	}{
		{"production with everything", production(url, long, long), nil},
		{"production without a database", production("", long, long), []string{"DATABASE_URL"}},
		{"production without a JWT secret", production(url, "", long), []string{"JWT_SECRET"}},
		{"production with a short JWT secret", production(url, short, long), []string{"JWT_SECRET"}},
		{"production without an origin secret", production(url, long, ""), []string{"ORIGIN_SECRET"}},
		{"production with a short origin secret", production(url, long, short), []string{"ORIGIN_SECRET"}},
		{"production with nothing", production("", "", ""), []string{"DATABASE_URL", "JWT_SECRET", "ORIGIN_SECRET"}},
		{"development with a short JWT secret", Config{Environment: "development", JWT: JWTConfig{Secret: "dev"}}, nil},
		{"development without a JWT secret", Config{Environment: "development"}, []string{"JWT_SECRET"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if len(tt.wantNamed) == 0 {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatal("Validate() = nil, want an error")
			}
			for _, name := range tt.wantNamed {
				if !strings.Contains(err.Error(), name) {
					t.Errorf("error %q does not name %s", err, name)
				}
			}
			if strings.Contains(err.Error(), short) {
				t.Errorf("error %q contains a secret", err)
			}
		})
	}
}
