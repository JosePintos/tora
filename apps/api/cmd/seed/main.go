// Command seed adds a test user, with a deck of new cards, to the local
// development database. Run it again for another deck to study.
//
// The password is public, so it refuses any database that isn't on this machine.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"

	cardcommands "github.com/JosePintos/tora/apps/api/internal/card/application/commands"
	deckcommands "github.com/JosePintos/tora/apps/api/internal/deck/application/commands"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/internal/platform/clock"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/internal/platform/database"
	usercommands "github.com/JosePintos/tora/apps/api/internal/user/application/commands"
	userservices "github.com/JosePintos/tora/apps/api/internal/user/application/services"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

const (
	username = "study_test"
	password = "study-test-local" //nolint:gosec // G101: public on purpose, it only works on a local database
	deckName = "Test cards"
)

var cards = []struct{ front, back string }{
	{"猫", "cat (ねこ)"},
	{"水", "water (みず)"},
	{"食べる", "to eat (たべる)"},
	{"行く\n行きます", "to go (いく)\npolite form (いきます)"}, // line breaks
	{"勉強", "study (べんきょう)"},
	{"ありがとう", "thank you"},
}

var (
	errNotDevelopment = errors.New("APP_ENV must be development")
	errNotLocal       = errors.New("DATABASE_URL must point to this machine")
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Fatalf("load .env: %v", err)
	}
	if err := run(context.Background(), config.Load()); err != nil {
		log.Fatalf("seed: %v", err)
	}
	fmt.Printf("Added %d new cards for %q. Its password is in cmd/seed/main.go.\n", len(cards), username)
}

func run(ctx context.Context, cfg *config.Config) error {
	if err := checkLocal(cfg); err != nil {
		return err
	}

	db, err := database.New(cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	// The services, not SQL, so the data follows the same rules as the app's.
	app := bootstrap.New(db, cfg, clock.System{})

	user, err := app.UserService.GetByUsername(ctx, username)
	if errors.Is(err, userservices.ErrUserNotFound) {
		user, err = app.UserService.Create(ctx, usercommands.CreateUserCommand{Username: username, Password: password})
	}
	if err != nil {
		return fmt.Errorf("find or create user: %w", err)
	}

	deck, err := app.DeckService.Create(ctx, deckcommands.CreateDeckCommand{OwnerID: user.ID, Name: deckName})
	if err != nil {
		return fmt.Errorf("create deck: %w", err)
	}
	for _, card := range cards {
		if _, err := app.CardService.Create(ctx, cardcommands.CreateCardCommand{
			UserID: user.ID,
			DeckID: deck.ID,
			Front:  card.front,
			Back:   card.back,
		}); err != nil {
			return fmt.Errorf("create card: %w", err)
		}
	}
	return nil
}

func checkLocal(cfg *config.Config) error {
	if !cfg.IsDevelopment() {
		return errNotDevelopment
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
			return errNotLocal
		}
	}
	return nil
}
