package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/kanjidic"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/internal/platform/database"
)

// covers: spec 0008 AC-16, spec 0010 AC-18. The command replaces a whole dictionary, so it must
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

			kanji, err := runKanji(context.Background(), cfg, missing, services.LoadOptions{})
			if kanji != nil || !errors.Is(err, tt.want) {
				t.Errorf("runKanji() = %v, %v, want %v", kanji, err, tt.want)
			}
		})
	}
}

// covers: spec 0010 AC-17. It only reads, but production isn't the place to measure.
func TestReportSplits_RefusesAnotherMachine(t *testing.T) {
	var out strings.Builder
	cfg := &config.Config{Environment: "development", Database: config.DatabaseConfig{URL: "postgres://db.example.com/tora"}}
	if err := reportSplits(context.Background(), cfg, &out); !errors.Is(err, database.ErrNotLocal) || out.Len() != 0 {
		t.Errorf("reportSplits() = %v and %q, want %v and nothing", err, out.String(), database.ErrNotLocal)
	}
}

// covers: spec 0010 AC-18. It never gets as far as the database.
func TestRunKanji_RefusesTheWords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "JMdict_e")
	if err := os.WriteFile(path, []byte("<JMdict></JMdict>"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Environment: "development", Database: config.DatabaseConfig{URL: "postgres://localhost:5432/tora"}}
	if got, err := runKanji(context.Background(), cfg, path, services.LoadOptions{}); got != nil || !errors.Is(err, kanjidic.ErrNotKanjidic) {
		t.Errorf("runKanji() = %v, %v, want %v", got, err, kanjidic.ErrNotKanjidic)
	}
}
