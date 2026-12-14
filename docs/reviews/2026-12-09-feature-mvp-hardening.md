# Review, feature/mvp-hardening (commit 352b386, apps/api only), 2026-12-09

**Reviewed by**: Sonnet 5.5 (author on a different model)
**Scope**: 9 files, commit 352b386 vs its parent
**Verdict**: Approve with nits

## Summary
The slice fixes the panicking `health` query, classifies bcrypt's 72-byte limit as `BAD_USER_INPUT` through a port error translated in the adapter, caps card sides at 1000 runes in the domain, and adds server timeouts plus a 1 MiB body cap on `/query`. It follows the project's conventions (apperror kinds, `%w`, `errors.Is`, adapter translation, compile-time assertion). No blockers or majors. The remaining points are an unclassified oversized-body error, one test gap at the service/wiring level, and small brittleness issues.

## Minor
### 🟡 Oversized body returns HTTP 200 with an unclassified GraphQL error, `apps/api/internal/platform/server/router.go:51`
**Problem**: `http.MaxBytesHandler` only fails the read; gqlgen turns that into a 200 response with message "request body too large" and no `extensions.code`. The error presenter passes it through because it has no underlying error.
**Why it matters**: Clients cannot branch on it, and it is not in the documented error-code contract. It is the same family as the existing "Unclassified gqlgen errors" gap, which the author already noted.
**Suggested fix**: Add it to `docs/known-gaps.md` (or extend the existing entry). Optionally check `Content-Length` before the handler and return a real 413, or classify the `*http.MaxBytesError` in the presenter.

### 🟡 No test that the password-length error survives the service and resolver path, `apps/api/internal/user/application/services/user_service.go:54`
**Problem**: `Create` returns the hasher error unchanged, so the behavior works (verified by reading), but only the adapter is tested. The existing `TestCreateUser_ReturnsHashingError` uses a plain error and asserts nothing about kind. Nothing pins "73-byte password on register gives BAD_USER_INPUT".
**Why it matters**: If someone later wraps with `%v` or maps hasher errors in the service, the INTERNAL_SERVER_ERROR regression returns with every test green.
**Suggested fix**: Add a service test where the mock hasher returns `ports.ErrPasswordTooLong` and assert `errors.Is` plus `KindOf == Invalid`, or one router test registering a 73-byte password.

### 🟡 Compare's truncation claim is untested, `apps/api/internal/user/infrastructure/auth/bcrypt.go:35`
**Problem**: The comment states `Compare` is safe with passwords over 72 bytes (it truncates silently; I confirmed `CompareHashAndPassword` in x/crypto v0.59.0 has no length check). No test pins that `Compare` neither errors nor panics on a long input.
**Why it matters**: `login` calls `Compare` with arbitrary client input and the dummy-hash path; a library change to reject long input would change login errors and timing.
**Suggested fix**: Add a case: hash a 72-byte password and assert `Compare` with that password plus extra bytes does not return a hard error type other than a match or mismatch (document which one it is).

## Nits
- ⚪ `apps/api/internal/platform/server/router_hardening_test.go:~143`, the body-limit test asserts on the net/http message text "request body too large"; prefer asserting `"data":null` plus no logs, so a Go wording change does not break it.
- ⚪ `apps/api/internal/card/domain/card.go:53`, error messages hard-code "1000" separately from `MaxCardSideLength`; they can drift if the constant changes (could use `fmt.Sprintf`).
- ⚪ `apps/api/internal/platform/server/server.go:27`, `WriteTimeout` (30s) is a hard cap on the whole handler including DB time; fine now, worth revisiting if a long query or a file upload is added. The 10s `ReadTimeout` also covers the 1 MiB body for slow mobile clients; acceptable.
- ⚪ `apps/api/internal/user/infrastructure/auth/bcrypt.go:26`, the wrapped message ("user password is too long: bcrypt: ...") is safe because the presenter uses the apperror's own message, but this relies on that presenter behavior; worth knowing for interviews (never expose `err.Error()` of wrapped chains).

## Strengths
- Correct layering: the algorithm-specific limit lives in the bcrypt adapter, the service stays algorithm agnostic, and a compile-time assertion was added.
- Rune counting (not bytes) for card sides and bytes for bcrypt are both correct for Japanese text, with boundary tests (1000 kanji at 3000 bytes; 24 vs 25 kana) that prove it, and padding-trim ordering is tested.
- Health stays a pure liveness check with a documented rationale; body limit tests cover over, under and no-logging cases; errors asserted with `errors.Is`.

## Test coverage
Configured. New domain logic (card limits) and the adapter error translation are covered with boundary cases; the health query, body cap (over and under limit) are covered at router level. Gaps: service/resolver-level propagation of the password-too-long kind, `Compare` with long input, and the server timeouts themselves (config values, reasonable to leave untested).
