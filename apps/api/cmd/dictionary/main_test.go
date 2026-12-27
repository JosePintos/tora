package main

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/internal/platform/database"
)

// covers: spec 0008 AC-16. The command replaces a whole dictionary, so it must
// refuse production before it does anything else, even look at the file.
func TestRun_ChecksTheDatabaseBeforeTheFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "JMdict_e.gz")

	for _, tt := range []struct {
		name, environment, url string
		want                   error
	}{
		{"production", "production", "postgres://localhost:5432/tora", database.ErrNotDevelopment},
		{"another machine", "development", "postgres://db.example.com/tora", database.ErrNotLocal},
		{"this machine, without the file", "development", "postgres://localhost:5432/tora", fs.ErrNotExist},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{Environment: tt.environment, Database: config.DatabaseConfig{URL: tt.url}}

			result, err := run(context.Background(), cfg, missing, services.LoadOptions{})

			if result != nil || !errors.Is(err, tt.want) {
				t.Errorf("run() = %v, %v, want %v", result, err, tt.want)
			}
		})
	}
}
