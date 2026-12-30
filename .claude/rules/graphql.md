---
paths:
  - "apps/api/internal/interfaces/graphql/**"
  - "apps/api/internal/platform/server/**"
  - "apps/api/gqlgen.yml"
---

# GraphQL conventions

Everything GraphQL lives in `apps/api/internal/interfaces/graphql/`: `schema/` (source), `resolvers/`, `mapper/`, `auth/`, `errorpresenter/`, `loaders/`, `guard/`, and the generated `model/` and `generated/`.

## Schema and resolvers

- All `.graphqls` files form one schema. `type Query` is declared only in `health.graphqls` and `type Mutation` only in `user.graphqls`; other files use `extend type Query` / `extend type Mutation`.
- Resolvers use the follow-schema layout: `foo.graphqls` maps to `resolvers/foo.resolvers.go`. After `go tool gqlgen generate`, inspect the diff of resolver files.
- Resolvers stay thin: parse input, build a command, call a service, map the result with `mapper`. No business rules.
- Convert `ID` arguments with `mapper.ParseID`, which returns `BAD_USER_INPUT` "invalid id" for anything that isn't a UUID.
- Protected resolvers start with:

  ```go
  userID, ok := auth.UserIDFromContext(ctx)
  if !ok {
      return nil, auth.ErrUnauthenticated
  }
  ```

## Server hardening (`newGraphQLServer` in `platform/server/router.go`)

- Configure the server explicitly. Don't use the deprecated `handler.NewDefaultServer`.
- POST transport only: no GET, WebSocket, multipart or automatic persisted queries until a feature needs one.
- `extension.FixedComplexityLimit(ComplexityLimit)` rejects expensive operations. When a list field gets pagination arguments, price it with `pagedComplexity` (page size × children) in `newGraphQLServer`. Price every list without pagination with `listComplexity` (`UnpaginatedListEstimate` × children); an unpriced list costs the same as one item. `login` and `register` have a fixed price (`CredentialsCost`), so aliases can't pack many into one request. `createCard` pays `KanjiInputCost` for each kanji. `cardStories`, `saveWordStory` and `saveKanjiStory` pay a fixed `StoriesCost` on top of their fields, because each one runs several queries. `kanjiPage` and `myKanji` pay a fixed `KanjiCost`, because both read all of the user's cards.
- Introspection is on only when `APP_ENV=development`. Otherwise `guard.NoIntrospection` rejects `__schema` and `__type` with `GRAPHQL_VALIDATION_FAILED`. `__typename` is always allowed.
- There is no depth limit because the schema has no cycles. Add one if a cycle is introduced (for example `Card.deck`).
- `router_hardening_test.go` covers each rule; extend it when a rule changes.

## DataLoaders (`loaders/`, `vikstrous/dataloadgen`)

- A field resolved once per parent object (for example `Deck.cards`) must load through a DataLoader, never call a service directly (N+1 queries).
- `loaders.Middleware` creates loaders per authenticated request, after `AuthMiddleware`. Never share loaders between requests: their cache would leak one user's data to another.
- A batch function returns exactly one value per key, in key order; a missing result is an empty value, not an error. Use `dataloadgen.NewLoader`, not `NewMappedLoader`.
- Batch functions call a batch method on the application service (for example `CardService.ListByDecks`), which checks ownership for the whole batch. Business rules stay in services.
- A loader-backed field needs `resolver: true` for its model in `gqlgen.yml`.
- Keep a test that counts repository calls (`TestRouter_DeckCardsAreBatched`) for every batched field.
