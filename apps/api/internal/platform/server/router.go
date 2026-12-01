package server

import (
	"log/slog"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/vektah/gqlparser/v2/ast"

	handlers "github.com/JosePintos/tora/apps/api/internal/platform/server/handlers"

	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/auth"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/errorpresenter"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/generated"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/guard"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/loaders"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/resolvers"
)

// ComplexityLimit caps how expensive a single operation may be. Every field
// costs 1 plus its children, so `{ decks { name cards { front back } } }`
// costs 5. The limit leaves plenty of room for real queries while rejecting
// amplification attacks, such as one query that repeats `decks { cards }`
// under hundreds of aliases.
const ComplexityLimit = 200

// RouterOptions holds settings that differ between environments.
type RouterOptions struct {
	// Introspection allows __schema and __type queries. Enable it only in
	// development: in production it hands attackers a map of the whole API.
	Introspection bool
}

func NewRouter(resolver *resolvers.Resolver, logger *slog.Logger, opts RouterOptions) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", handlers.HealthHandler)

	mux.Handle("/query", auth.AuthMiddleware(resolver.Container.TokenProvider,
		// Order matters: AuthMiddleware puts the user ID in the context, and the
		// loaders middleware needs it to build per-user, per-request DataLoaders.
		loaders.Middleware(resolver.Container.CardService, newGraphQLServer(resolver, logger, opts))))

	return mux
}

// newGraphQLServer builds the gqlgen handler explicitly instead of using the
// deprecated handler.NewDefaultServer, which also enables WebSocket, GET and
// multipart transports, automatic persisted queries and introspection, none of
// which Tora uses.
func newGraphQLServer(resolver *resolvers.Resolver, logger *slog.Logger, opts RouterOptions) *handler.Server {
	srv := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: resolver}))

	srv.AddTransport(transport.POST{})

	// Parsed and validated queries are cached by query text, so repeated
	// queries skip parsing.
	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	if opts.Introspection {
		srv.Use(extension.Introspection{})
	} else {
		srv.Use(guard.NoIntrospection{})
	}
	srv.Use(extension.FixedComplexityLimit(ComplexityLimit))

	srv.SetErrorPresenter(errorpresenter.New(logger))
	srv.SetRecoverFunc(errorpresenter.Recover(logger))

	return srv
}
