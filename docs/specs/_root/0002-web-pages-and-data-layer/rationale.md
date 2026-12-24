# 0002. Rationale: web pages with links and a shared data layer

The build spec is in [index.md](index.md). This file records why.

## Context

The web client chooses its screen with a `View` value in React state. Nothing in the address says where you are, so a reload always returns to the deck list, the back button leaves the app, and no page can be bookmarked. An expired session loses your place too.

Each screen also repeats the same fetching code: a `Load` union, a `cancelled` flag, a reload counter and an `onUnauthenticated` prop. Nothing is shared, so returning to a page always starts from "Loading". The header counts stay right only because `App` passes a version number around. The API types are copied by hand and can drift from the schema.

These forces shape the choice:

- **Seven more web features are planned.** Features 10 to 15 add pages, forms and changes that affect the counts. The repeated code would grow with each one.
- **Answers are not safe to repeat.** `answerCard` sends no version, so a repeat can record a second review.
- **One origin behind CloudFront.** Page addresses must return the app, while `/query` errors must stay visible.
- **The token is in `localStorage`.** All tabs share it, and the security policy allows only the site's own scripts.
- **One developer, who is also learning.** Tools should be common in the industry and small enough to understand fully.

Both features share one spec because they rewrite the same files. Done apart, each screen's props and tests would change twice.

## Options considered

### Option 1: React Router with TanStack Query and generated types

React Router in data mode handles pages only. TanStack Query handles data through the existing `graphql()` function. GraphQL Code Generator writes types that are committed and checked in CI.

**Pros**:
- Widely known tools, each with one clear job.
- Keeps `graphql()`, its error codes and the way tests fake the network.

**Cons**:
- Three tools to learn, and cache rules written by hand for each mutation.
- Some of TanStack Query's defaults are wrong for this app and must be changed.

### Option 2: TanStack Router with TanStack Query

The same data layer, with a router whose addresses and search values are fully typed.

**Pros**:
- A wrong link doesn't compile. Typed search values would suit the card search in feature 14.

**Cons**:
- More setup and concepts than three pages need.
- Less common in existing codebases and job listings.

### Option 3: A GraphQL client with its own cache (Apollo Client or urql)

A client that stores each object by ID and updates every query that shows it.

**Pros**:
- An edited card updates everywhere by itself.

**Cons**:
- Replaces the tested `graphql()` function and its error handling.
- Counts, lists after an add or a delete, and the study queue still need rules written by hand, and those are most of this app's changes.
- The scope already chose TanStack Query.

### Option 4: Fix in place, with no new library

Write a small router on the browser's History API and a shared fetching hook.

**Pros**:
- No dependencies, and a good way to learn how both work.

**Cons**:
- Refresh, retry, late replies and sharing between components are where hand written caches go wrong.
- Every later feature would extend private code instead of documented tools.

## Rationale

Option 1 gives each problem one common tool and leaves the parts that already work alone. TanStack Query was decided in the scope, and it fits: the pages need shared lists that refresh, not a store of linked objects. React Router wins over TanStack Router because three simple addresses don't earn the extra setup. If addresses with many search values appear later, that is the time to look again.

Smaller calls, with the runner up for each:

- **No route loaders.** They would be a second fetching system with its own errors and refresh rules. Runner up: loaders that fill the cache before the page opens, which is faster but not needed yet.
- **Sign in shown in place.** The address already says where to return, so there is nothing to store or check. Runner up: a `/sign-in` page with a return address, which must be protected against open redirects.
- **Expiry handled in `graphql()`.** Only that function knows which token a request carried. Runner up: one error handler on the cache, which can't tell a wrong password or a late reply from an expired session.
- **A new cache per session.** Clearing a shared one leaves a gap: a save that finishes late would write the old account's data into the new account's list. Runner up: `queryClient.clear()`.
- **`networkMode: 'always'`.** This was tested: with the default, a save made offline waits as "paused" instead of failing. The browser's idea of "offline" is also unreliable. Runner up: the default, with a message about waiting saves.
- **Write the reply, then refresh.** Your change shows after one round trip, and the refresh corrects anything missed. Runner up: optimistic updates, which feel faster but need undo code.
- **Counts replaced on error, lists kept.** An old list is still useful. An old count is a wrong answer to "how much is left?".
- **Generated types from queries.** Types for the schema alone would still leave each result typed by hand. Runner up: gql.tada, which needs less generated code but depends on an editor plugin.
- **A CloudFront Function.** Custom error pages are simpler but apply to the whole site and would turn `/query` errors into HTML. Runner up: Lambda@Edge, which costs more and does more than this needs.
- **A dot decides what is a file.** Every built file has an extension and no normal page address does. Deck addresses always return the app, because a copied link can end in a full stop. Runner up: a list of page addresses in Terraform, which must be updated with each new page.
- **The deploy check runs before the web upload.** It stops a release whose links wouldn't work. The price is that the CloudFront change must be applied first.
