---
paths:
  - "apps/api/**/*.go"
---

# Go backend conventions

## Domain (`<context>/domain/`)

- Create entities through validating constructors (`NewUser`, `NewDeck`, `NewCard`, `NewReview`) that enforce invariants and generate the UUID.
- The constructors of the `review` and `card` contexts take `now` as a parameter, and their services read it from `ports.Clock` (production: `platform/clock.System`, UTC truncated to microseconds). Use this pattern in new code. The `time.Now()` calls in the `user` and `deck` domains are a known gap, not the convention.
- Prefix enum-like constants with their type when a bare name would clash or be ambiguous, for example `StateReview` next to the `Review` type.

## Application (`<context>/application/`)

- `commands/` holds use-case input DTOs (`CreateDeckCommand`, `AnswerCardCommand`). User IDs in commands come from the authenticated context.
- `ports/` holds the interfaces services need (repositories, hashing, tokens, clock, other contexts).
- Store and accept interfaces by value: `deckRepository ports.DeckRepository`, never `*ports.DeckRepository`. A concrete `*postgres.Repository` satisfies the interface.
- A service validates cheap input first, checks access before reading data, and leaves business rules to the domain.

## Infrastructure

- Every adapter has a compile-time assertion: `var _ ports.DeckRepository = (*Repository)(nil)`.
- Cross-context adapters (for example `card/infrastructure/deckaccess`, `review/infrastructure/cardaccess`) call the other context's service and translate its errors into the calling context's own port errors.
- A third-party library is imported only by its adapter, which maps every type explicitly (for example only `review/infrastructure/fsrs` imports go-fsrs).
- Convert between integer types with range checks; gosec (G115) flags unchecked conversions.

## Wiring

`cmd/server/main.go` loads `.env` → `platform/app` loads config, opens the pgx pool and builds the container → `platform/bootstrap` (imported as `bootstrap`) creates every adapter and service → `platform/server/router.go` builds the GraphQL server. Wire new services and adapters only in `platform/bootstrap`.

## Tooling

Prefer the standard library and current, idiomatic Go. Say when an API or tool is deprecated.
