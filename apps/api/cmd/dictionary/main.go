// Command dictionary loads a JMdict file, or with -kanji a KANJIDIC2 file, into the
// local development database. It replaces the data that is there, and changes no
// cards.
//
//	go run ./cmd/dictionary [-allow-smaller] [-allow-older] <path to JMdict_e.gz>
//	go run ./cmd/dictionary [-allow-smaller] [-allow-older] -kanji <path to kanjidic2.xml.gz>
//	go run ./cmd/dictionary -check-splits
//
// The last one loads nothing. It measures how well Tora splits the reading of a
// word by its kanji (docs/specs/_root/0010-kanji-before-words, AC-17).
//
// It refuses a file that lost many entries, or is older than the data you have.
// Each flag switches off one of these checks, for this load.
//
// Like cmd/seed, it refuses any database that isn't on this machine.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"strings"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/jmdict"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/kanjidic"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/internal/platform/clock"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/internal/platform/database"
	"github.com/joho/godotenv"
)

func main() {
	var options services.LoadOptions
	flag.BoolVar(&options.AllowSmaller, "allow-smaller", false, "accept a file with fewer than 90% of the entries you have now")
	flag.BoolVar(&options.AllowOlder, "allow-older", false, "accept a file older than the data you have now")
	kanjiPath := flag.String("kanji", "", "load this KANJIDIC2 `file` in place of the words")
	checkSplits := flag.Bool("check-splits", false, "measure how well readings are split by kanji, and load nothing")
	flag.Usage = func() {
		_, _ = fmt.Fprintln(flag.CommandLine.Output(), "usage: go run ./cmd/dictionary [flags] <path to JMdict_e.gz>\n       go run ./cmd/dictionary [flags] -kanji <path to kanjidic2.xml.gz>\n       go run ./cmd/dictionary -check-splits")
		flag.PrintDefaults()
	}
	flag.Parse()
	// Exactly one of the three.
	wordsPath := flag.Arg(0)
	if flag.NArg() > 1 || count(wordsPath != "", *kanjiPath != "", *checkSplits) != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}

	var err error
	switch ctx, cfg := context.Background(), config.Load(); {
	case *checkSplits:
		err = reportSplits(ctx, cfg, os.Stdout)
	case *kanjiPath != "":
		err = reportKanji(ctx, cfg, *kanjiPath, options)
	default:
		err = reportWords(ctx, cfg, wordsPath, options)
	}
	if err != nil {
		log.Fatalf("dictionary: %v", err)
	}
}

func count(conditions ...bool) int {
	total := 0
	for _, condition := range conditions {
		if condition {
			total++
		}
	}
	return total
}

func reportWords(ctx context.Context, cfg *config.Config, path string, options services.LoadOptions) error {
	result, err := run(ctx, cfg, path, options)
	if err != nil {
		return err
	}
	fmt.Printf("Loaded the dictionary of %s in %s: %d entries, %d terms, %d skipped, %d MB on disk.\n",
		result.SourceDate.Format(time.DateOnly), result.Duration.Round(time.Millisecond),
		result.Entries, result.Terms, result.Skipped, result.Bytes>>20)
	if result.Warning != nil {
		log.Printf("warning: %v", result.Warning)
	}
	return nil
}

func run(ctx context.Context, cfg *config.Config, path string, options services.LoadOptions) (*services.LoadResult, error) {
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

	return bootstrap.NewDictionaryLoader(db, clock.System{}).Load(ctx, source, options)
}

func reportKanji(ctx context.Context, cfg *config.Config, path string, options services.LoadOptions) error {
	result, err := runKanji(ctx, cfg, path, options)
	if err != nil {
		return err
	}
	fmt.Printf("Loaded %d kanji of %s in %s.\n", result.Kanji,
		result.SourceDate.Format(time.DateOnly), result.Duration.Round(time.Millisecond))
	return nil
}

func runKanji(ctx context.Context, cfg *config.Config, path string, options services.LoadOptions) (*services.KanjiLoadResult, error) {
	if err := database.CheckLocal(cfg); err != nil {
		return nil, err
	}

	file, err := os.Open(path) //nolint:gosec // G304: the person who runs the command chooses the file
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	source, err := kanjidic.New(file)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	db, err := database.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	return bootstrap.NewKanjiLoader(db, clock.System{}).Load(ctx, source, options)
}

func reportSplits(ctx context.Context, cfg *config.Config, out io.Writer) error {
	if err := database.CheckLocal(cfg); err != nil {
		return err
	}
	db, err := database.New(cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	check, err := bootstrap.NewSplitCheck(db).Check(ctx)
	if err != nil {
		return err
	}
	var text strings.Builder
	fmt.Fprintln(&text, "Common writings that didn't split:")
	for _, failed := range check.Failed {
		fmt.Fprintf(&text, "  %s (%s)\n", failed.Writing, failed.Reading)
	}
	fmt.Fprintf(&text, "\n%d random splits to check by eye:\n", len(check.Samples))
	for i, sample := range check.Samples {
		fmt.Fprintf(&text, "%3d. %s (%s):", i+1, sample.Writing, sample.Reading)
		for _, part := range sample.Parts {
			fmt.Fprintf(&text, " %s=%s", part.Kanji, part.Reading)
		}
		fmt.Fprintln(&text)
	}
	fmt.Fprintf(&text, "\nCommon writings with two or more kanji: %d of %d split (%.1f%%).\n",
		check.Several.Split, check.Several.Total, check.Several.Percent())
	fmt.Fprintf(&text, "All common writings with kanji: %d of %d split (%.1f%%).\n",
		check.All.Split, check.All.Total, check.All.Percent())
	_, err = io.WriteString(out, text.String())
	return err
}
