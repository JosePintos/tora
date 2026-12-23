package bootstrap

import (
	cardservices "github.com/JosePintos/tora/apps/api/internal/card/application/services"
	"github.com/JosePintos/tora/apps/api/internal/card/infrastructure/deckaccess"
	cardpostgres "github.com/JosePintos/tora/apps/api/internal/card/infrastructure/persistence/postgres"
	deckservices "github.com/JosePintos/tora/apps/api/internal/deck/application/services"
	deckpostgres "github.com/JosePintos/tora/apps/api/internal/deck/infrastructure/persistence/postgres"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
	reviewports "github.com/JosePintos/tora/apps/api/internal/review/application/ports"
	reviewservices "github.com/JosePintos/tora/apps/api/internal/review/application/services"
	"github.com/JosePintos/tora/apps/api/internal/review/infrastructure/cardaccess"
	"github.com/JosePintos/tora/apps/api/internal/review/infrastructure/fsrs"
	reviewpostgres "github.com/JosePintos/tora/apps/api/internal/review/infrastructure/persistence/postgres"
	"github.com/JosePintos/tora/apps/api/internal/user/application/ports"
	userservices "github.com/JosePintos/tora/apps/api/internal/user/application/services"
	"github.com/JosePintos/tora/apps/api/internal/user/infrastructure/auth"
	userpostgres "github.com/JosePintos/tora/apps/api/internal/user/infrastructure/persistence/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	UserService   *userservices.UserService
	DeckService   *deckservices.DeckService
	CardService   *cardservices.CardService
	ReviewService *reviewservices.ReviewService
	TokenProvider ports.TokenProvider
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

	// The card context reaches decks only through its DeckAccess port.
	cardRepository := cardpostgres.New(queries)
	cardService := cardservices.NewCardService(cardRepository, deckaccess.New(deckService))

	// The review context reaches cards only through its CardAccess port. Its
	// repository takes the pool, not the shared queries, because saving a
	// review needs a transaction.
	reviewService := reviewservices.NewReviewService(
		reviewpostgres.New(db),
		fsrs.New(),
		cardaccess.New(cardService),
		clock,
	)

	return &Container{
		UserService:   userService,
		DeckService:   deckService,
		CardService:   cardService,
		ReviewService: reviewService,
		TokenProvider: tokenProvider,
	}
}
