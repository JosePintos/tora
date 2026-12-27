// Command dictionary loads a JMdict file into the local development database. It
// replaces the dictionary that is there, and changes no cards.
//
//	go run ./cmd/dictionary <path to JMdict_e.gz>
//
// Like cmd/seed, it refuses any database that isn't on this machine.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/jmdict"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/internal/platform/clock"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/internal/platform/database"
	"github.com/joho/godotenv"
)

func main() {
	flag.Usage = func() {
		_, _ = fmt.Fprintln(flag.CommandLine.Output(), "usage: go run ./cmd/dictionary <path to JMdict_e.gz>")
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	result, err := run(context.Background(), config.Load(), flag.Arg(0))
	if err != nil {
		log.Fatalf("dictionary: %v", err)
	}
	fmt.Printf("Loaded the dictionary of %s in %s: %d entries, %d terms, %d skipped, %d MB on disk.\n",
		result.SourceDate.Format(time.DateOnly), result.Duration.Round(time.Millisecond),
		result.Entries, result.Terms, result.Skipped, result.Bytes>>20)
}

func run(ctx context.Context, cfg *config.Config, path string) (*services.LoadResult, error) {
	if err := database.CheckLocal(cfg); err != nil {
		return nil, err
	}

	file, err := os.Open(path) //nolint:gosec // G304: the person who runs the command chooses the file
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	source, err := jmdict.New(file)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	db, err := database.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	return bootstrap.NewDictionaryLoader(db, clock.System{}).Load(ctx, source)
}
