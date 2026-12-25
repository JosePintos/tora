# Review, feature/sign-in-polish, 2026-12-25

**Reviewed by**: Claude Sonnet (author on Claude Opus, as reported by the owner)
**Scope**: 16 files, uncommitted changes on the branch against c7ab49b (same as origin/main)
**Verdict**: Approve with nits

## Summary
This change gives the sign in and sign up screen the Paper style, adds a "New accounts are closed" view, and rewrites the error messages. The work is solid and well tested. The codes and messages the screen relies on match the API. I found no blocker or major. The two minor points are about screen readers and password managers.

## Minor

### 🟡 The expired session notice may not be read aloud, `apps/web/src/screens/AuthScreen.tsx:101`
**Problem**: The `role="status"` paragraph is added to the page together with its text. `apps/web/AGENTS.md` says to keep a live region on the page from the start and change only its text. When a session expires, `routes.tsx` also moves focus to the `h1`, so you hear "Sign in" and maybe nothing about why. Most of this is older than your change. The old screen mounted the notice the same way.
**Why it matters**: Your "Done when" asks for a clear expired session message. A screen reader user may miss it. I did not test this with a real screen reader.
**Suggested fix**: Point the `h1` or the username field at the notice with `aria-describedby`, or keep an empty status element mounted and fill it after mount. Then check with a screen reader. Interview topic: how live regions work.

### 🟡 A password manager may offer to save an account that was never created, `apps/web/src/screens/AuthScreen.tsx:91`
**Problem**: When registration is closed, the form with a filled `new-password` field leaves the page right after a request. Some browsers read that as a successful sign up and offer to save the password. Separately, `open()` keeps the typed password, so "Go to sign in" shows the new password in the sign in field.
**Why it matters**: You could end up with a saved login that does not work. The kept password is certain from the code. The save prompt is a browser guess that I could not confirm.
**Suggested fix**: Try it once in Chrome and on your phone. Consider clearing the password when you enter or leave the closed view. Clearing it may not stop the prompt, so check again after the change.

## Nits
- ⚪ `apps/web/src/api/graphql.ts:69`, "The server answered with HTTP 200." can reach this screen (for example a Wi-Fi login page) and means little to a normal user. This is older than your change.
- ⚪ `apps/web/src/screens/AuthScreen.tsx:178`, API text passes through as it is, so you show "User password is too short." The hint helps, but the wording still sounds internal.
- ⚪ `docs/specs/_root/0004-browser-test/index.md:31`, the spec still lists sign up and phone sizes as out of scope, while `apps/web/e2e/study.e2e.ts` now covers both.
- ⚪ `docs/scope/_root/scope.md:31`, the diff also closes feature 12 and accepts spec 0005. You may want that in its own commit.

## Strengths
- The closed view shows only for `FORBIDDEN` on `register` itself. The API checks the switch before anything else, so the message "yours wasn't created" is true.
- If the account is created but sign in fails, you say so and retry only `login`. A test checks the exact operations sent.
- The submit guard with `aria-disabled` keeps focus and still blocks a second send. A test covers it.
- `UNAUTHENTICATED` keeps one message for both fields, so usernames stay hidden.
- The new browser test checks width, touch size, font size and axe in light and dark.

## Test coverage
- I ran `npx vitest run` in `apps/web`: 18 files and 355 tests passed.
- I ran `npx eslint .` and `npx tsc -b`: no output, so no errors reported.
- I did not run `pnpm e2e` or `pnpm build`. The new phone test is reviewed by reading only.
- Unit tests cover wrong password, rate limit, gateway 429, unreachable server, internal error, closed registration, taken username, bad input, the failed sign in after sign up, focus and `autocomplete`. The expired notice text is covered in `routes.test.tsx` and other screen tests.
- No automated test can prove that a real password manager works. Your "Done when" asks for that, and the scope marks the feature done. Check it by hand if you have not.
