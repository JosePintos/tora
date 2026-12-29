package bootstrap

import (
	cardservices "github.com/JosePintos/tora/apps/api/internal/card/application/services"
	"github.com/JosePintos/tora/apps/api/internal/card/infrastructure/deckaccess"
	"github.com/JosePintos/tora/apps/api/internal/card/infrastructure/dictionaryaccess"
	cardpostgres "github.com/JosePintos/tora/apps/api/internal/card/infrastructure/persistence/postgres"
	deckservices "github.com/JosePintos/tora/apps/api/internal/deck/application/services"
	deckpostgres "github.com/JosePintos/tora/apps/api/internal/deck/infrastructure/persistence/postgres"
	dictionaryports "github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	dictionaryservices "github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	dictionarypostgres "github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/persistence/postgres"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	reviewports "github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	reviewservices "github.com/JosePintos/tora/apps/api/internal/review/application/services"
	"github.com/JosePintos/tora/apps/api/internal/review/infrastructure/cardaccess"
	"github.com/JosePintos/tora/apps/api/internal/review/infrastructure/fsrs"
	reviewpostgres "github.com/JosePintos/tora/apps/api/internal/review/infrastructure/persistence/postgres"
	storyservices "github.com/JosePintos/tora/apps/api/internal/story/application/services"
	storycardaccess "github.com/JosePintos/tora/apps/api/internal/story/infrastructure/cardaccess"
	storydictionaryaccess "github.com/JosePintos/tora/apps/api/internal/story/infrastructure/dictionaryaccess"
	storypostgres "github.com/JosePintos/tora/apps/api/internal/story/infrastructure/persistence/postgres"
	storyreviewaccess "github.com/JosePintos/tora/apps/api/internal/story/infrastructure/reviewaccess"
	"github.com/JosePintos/tora/apps/api/internal/user/application/ports"
	userservices "github.com/JosePintos/tora/apps/api/internal/user/application/services"
	"github.com/JosePintos/tora/apps/api/internal/user/infrastructure/auth"
	userpostgres "github.com/JosePintos/tora/apps/api/internal/user/infrastructure/persistence/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	UserService       *userservices.UserService
	DeckService       *deckservices.DeckService
	CardService       *cardservices.CardService
	DictionaryService *dictionaryservices.DictionaryService
	ReviewService     *reviewservices.ReviewService
	StoryService      *storyservices.StoryService
	TokenProvider     ports.TokenProvider
}

// NewDictionaryLoader wires the use case that replaces the dictionary. It is
// apart from Container because the API never loads one: only private commands do.
func NewDictionaryLoader(db *pgxpool.Pool, clock dictionaryports.Clock) *dictionaryservices.LoadService {
	return dictionaryservices.NewLoadService(dictionarypostgres.New(db), clock)
}

// NewKanjiLoader wires the use case that replaces the kanji dictionary, for the
// same private commands.
func NewKanjiLoader(db *pgxpool.Pool, clock dictionaryports.Clock) *dictionaryservices.KanjiLoadService {
	return dictionaryservices.NewKanjiLoadService(dictionarypostgres.New(db), clock)
}

// NewSplitCheck wires the use case that measures the splitting of readings, for
// the local command.
func NewSplitCheck(db *pgxpool.Pool) *dictionaryservices.SplitCheckService {
	return dictionaryservices.NewSplitCheckService(dictionarypostgres.New(db))
}

// NewDictionaryMeter wires the use case that times searches, for the same private
// commands.
func NewDictionaryMeter(db *pgxpool.Pool, clock dictionaryports.Clock) *dictionaryservices.MeasureService {
	repository := dictionarypostgres.New(db)
	return dictionaryservices.NewMeasureService(dictionaryservices.NewDictionaryService(repository), repository, clock)
}

// NewDictionaryAge wires the use case that tells how old the dictionary is, for
// the same private commands.
func NewDictionaryAge(db *pgxpool.Pool, clock dictionaryports.Clock) *dictionaryservices.AgeService {
	return dictionaryservices.NewAgeService(dictionarypostgres.New(db), clock)
}

// the bootstrap needs the config because it is responsible for wiring concrete infrastructure, and the JWT adapter needs the secret from configuration.
// The clock is a parameter so the end-to-end test can move time forward to when a card is due.
// The login limit uses it too.
func New(db *pgxpool.Pool, cfg *config.Config, clock reviewports.Clock) *Container {
	queries := sqlc.New(db)

	userRepository := userpostgres.New(queries)

	passwordHasher := auth.NewBcryptHasher()

	tokenProvider := auth.NewJWTProvider(cfg.JWT.Secret)

	userService := userservices.NewUserService(
		userRepository,
		passwordHasher,
		tokenProvider,
		userpostgres.NewLoginAttempts(db),
		clock,
		cfg.RegistrationEnabled,
	)

	deckRepository := deckpostgres.New(queries)
	deckService := deckservices.NewDeckService(deckRepository)

	dictionaryService := dictionaryservices.NewDictionaryService(dictionarypostgres.New(db))

	// The card context reaches decks and the dictionary only through its
	// DeckAccess and DictionaryAccess ports.
	cardRepository := cardpostgres.New(db)
	cardService := cardservices.NewCardService(
		cardRepository,
		deckaccess.New(deckService),
		dictionaryaccess.New(dictionaryService),
		clock,
	)

	// The review context reaches cards only through its CardAccess port. Its
	// repository takes the pool, not the shared queries, because saving a
	// review needs a transaction.
	reviewService := reviewservices.NewReviewService(
		reviewpostgres.New(db),
		fsrs.New(),
		cardaccess.New(cardService),
		clock,
	)

	// Stories reach cards, the dictionary and reviews only through ports. None of the
	// three knows about stories.
	storyService := storyservices.NewStoryService(
		storypostgres.New(queries),
		storycardaccess.New(cardService),
		storydictionaryaccess.New(dictionaryService),
		storyreviewaccess.New(reviewService),
		clock,
	)

	return &Container{
		UserService:       userService,
		DeckService:       deckService,
		CardService:       cardService,
		DictionaryService: dictionaryService,
		ReviewService:     reviewService,
		StoryService:      storyService,
		TokenProvider:     tokenProvider,
	}
}
