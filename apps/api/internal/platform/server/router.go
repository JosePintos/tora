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

	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	dictionaryservices "github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/auth"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/errorpresenter"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/generated"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/guard"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/loaders"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/model"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/origin"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/resolvers"
	reviewservices "github.com/JosePintos/tora/apps/api/internal/review/application/services"
)

// ComplexityLimit caps how expensive a single operation may be. Every field
// costs 1 plus its children. A list costs its children times how many items
// it may return: a paginated field uses the page size (pagedComplexity), and
// a list without pagination uses UnpaginatedListEstimate (listComplexity).
// So `{ decks { name cards { front back } } }` costs 10 × (1 + 10 × 2) = 210,
// and a full page of 50 due cards with every field costs 1,100, exactly this
// limit. The next field on a card or its schedule puts that page over it, so it
// needs a decision: raise the limit, or let that page ask for less. A higher limit
// also makes room for more copies of the operations with a fixed price below, so
// raise those prices with it.
// The limit fits those while rejecting amplification attacks, such as one
// query that repeats `dueCards` or `decks { cards }` under many aliases.
const ComplexityLimit = 1100

// UnpaginatedListEstimate is how many items `decks`, `cards` and `Deck.cards`
// are assumed to return when pricing a query. They return every row (a known
// gap), so the real size is unknown before running the query. Nested lists
// multiply (`decks { cards }` is priced at 10 × 10 cards), which is why the
// estimate is small. Replace it with pagedComplexity once they are paginated.
const UnpaginatedListEstimate = 10

// StudyStatsCost is the fixed price of `studyStats`, on top of its fields. It
// returns a handful of numbers, but reads all of the user's cards and schedules
// to count them. Priced like an ordinary field, 500 aliased copies would fit in
// one request; at this price only a few do.
const StudyStatsCost = 220

// CredentialsCost is the fixed price of `login` and `register`, on top of their
// fields. Anyone can call both, and each one costs several queries (login counts
// the attempt even when it refuses it) or a password hash. Priced like ordinary
// fields, 500 aliased copies would fit in one request; at this price two do.
const CredentialsCost = 400

// DictionarySearchCost is the fixed price of `searchDictionary`, on top of its
// fields. One kana can match many thousands of words, which Postgres reads and
// sorts to find the first few. Then the kanji of every form are read and matched.
const DictionarySearchCost = 110

// SearchKanjiEstimate is how many kanji a search is assumed to return when pricing
// it. The real number depends on the words that it finds.
const SearchKanjiEstimate = 10

// KanjiInputCost is the price of each kanji that `createCard` brings in, on top of
// the card itself. Each one can take three statements, and a word may have 20 of
// them. Without a price, 500 aliased copies would fit in one request and run about
// 30,000 statements; at this price only five words with 20 kanji fit.
const KanjiInputCost = 10

// StoriesCost is the fixed price of `cardStories`, `saveWordStory` and
// `saveKanjiStory`, on top of their fields. Each one runs up to about twelve small
// queries, and matches a reading of up to 1,000 kana. Priced like ordinary fields,
// about 500 aliased copies would fit in one request; at this price ten do.
const StoriesCost = 105

// KanjiCost is the fixed price of `kanjiPage` and `myKanji`, on top of their fields.
// Like `studyStats`, both read all of the user's cards, and `kanjiPage` can match the
// readings of 200 of them. At this price four fit in one request, or one with every field.
const KanjiCost = 220

// MaxRequestBodyBytes caps a /query request body at 1 MiB. Real operations
// are a few KB at most (a card side is at most 1000 characters, about 4 KB),
// so the cap only stops a client from making the server read and parse an
// unbounded body.
const MaxRequestBodyBytes = 1 << 20

// RouterOptions holds settings that differ between environments.
type RouterOptions struct {
	// Introspection allows __schema and __type queries. Enable it only in
	// development: in production it hands attackers a map of the whole API.
	Introspection bool
	// OriginSecret is the secret CloudFront adds to each request. When it is set,
	// /query refuses requests without it. Empty (locally) turns the check off.
	OriginSecret string
}

func NewRouter(resolver *resolvers.Resolver, logger *slog.Logger, opts RouterOptions) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", handlers.HealthHandler)

	// /health skips the origin check: the Lambda Web Adapter calls it directly,
	// and API Gateway never exposes it.
	mux.Handle("/query", origin.Middleware(opts.OriginSecret, http.MaxBytesHandler(auth.AuthMiddleware(resolver.Container.TokenProvider,
		// Order matters: AuthMiddleware puts the user ID in the context, and the
		// loaders middleware needs it to build per-user, per-request DataLoaders.
		loaders.Middleware(resolver.Container.CardService, newGraphQLServer(resolver, logger, opts))),
		MaxRequestBodyBytes)))

	return mux
}

// newGraphQLServer builds the gqlgen handler explicitly instead of using the
// deprecated handler.NewDefaultServer, which also enables WebSocket, GET and
// multipart transports, automatic persisted queries and introspection, none of
// which Tora uses.
func newGraphQLServer(resolver *resolvers.Resolver, logger *slog.Logger, opts RouterOptions) *handler.Server {
	cfg := generated.Config{Resolvers: resolver}
	cfg.Complexity.Query.DueCards = pagedComplexity
	cfg.Complexity.Query.NewCards = pagedComplexity
	cfg.Complexity.Query.Decks = listComplexity
	cfg.Complexity.Query.Cards = func(childComplexity int, _ string) int { return listComplexity(childComplexity) }
	cfg.Complexity.Deck.Cards = listComplexity
	cfg.Complexity.Query.StudyStats = func(childComplexity int) int { return StudyStatsCost + childComplexity }
	cfg.Complexity.Mutation.Login = func(childComplexity int, _ model.LoginInput) int { return CredentialsCost + childComplexity }
	cfg.Complexity.Mutation.Register = func(childComplexity int, _ model.RegisterInput) int { return CredentialsCost + childComplexity }
	cfg.Complexity.Mutation.CreateCard = createCardComplexity
	cfg.Complexity.Query.SearchDictionary = func(childComplexity int, _ string) int { return DictionarySearchCost + childComplexity }
	// The lists inside an entry cost the same as one item, because they arrive in
	// the entry's own row.
	cfg.Complexity.DictionarySearch.Entries = func(childComplexity int) int {
		return childComplexity * dictionaryservices.MaxSearchResults
	}
	cfg.Complexity.DictionarySearch.Kanji = func(childComplexity int) int {
		return childComplexity * SearchKanjiEstimate
	}
	cfg.Complexity.Query.CardStories = func(childComplexity int, _ string) int { return StoriesCost + childComplexity }
	cfg.Complexity.Mutation.SaveWordStory = func(childComplexity int, _ model.SaveWordStoryInput) int { return StoriesCost + childComplexity }
	cfg.Complexity.Mutation.SaveKanjiStory = func(childComplexity int, _ model.SaveKanjiStoryInput) int { return StoriesCost + childComplexity }
	// The readings of a kanji count as one item: a kanji has one or two in a word.
	cfg.Complexity.CardStories.Kanji = listComplexity
	cfg.Complexity.Query.KanjiPage = func(childComplexity int, _ string) int { return KanjiCost + childComplexity }
	cfg.Complexity.KanjiPage.Readings = listComplexity
	cfg.Complexity.KanjiPage.OtherWords = listComplexity
	cfg.Complexity.KanjiPageReading.Words = listComplexity
	cfg.Complexity.Query.MyKanji = func(childComplexity int) int { return KanjiCost + childComplexity }
	cfg.Complexity.MyKanji.Kanji = listComplexity
	srv := handler.New(generated.NewExecutableSchema(cfg))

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

// pagedComplexity prices a paginated list as its children times the page
// size: 50 cards cost 50 times one card. Without it a page costs the same as a
// single item, and the complexity limit couldn't bound list sizes. A size
// above the maximum is priced at the maximum; the service rejects it anyway.
func pagedComplexity(childComplexity int, first *int32, _ *string) int {
	size := resolvers.DefaultPageSize
	if first != nil {
		size = int(*first)
	}
	size = max(1, min(size, reviewservices.MaxPageSize))
	return childComplexity * size
}

// createCardComplexity adds the price of the kanji to the usual one. More kanji than
// the maximum are priced at the maximum; the domain rejects them anyway.
func createCardComplexity(childComplexity int, input model.CreateCardInput) int {
	return 1 + childComplexity + KanjiInputCost*min(len(input.Kanji), carddomain.MaxWordKanji)
}

// listComplexity prices a list without pagination as its children times
// UnpaginatedListEstimate. Without it, `decks { cards }` costs the same for
// one card as for thousands, so aliases could repeat it hundreds of times.
func listComplexity(childComplexity int) int {
	return childComplexity * UnpaginatedListEstimate
}
