# 2026-12-09 · M2: the app talks to a real server

M2 steps 1–8 of [m2-spec.md](../m2-spec.md) are merged. Step 9 (look and feel) is in progress.

## What was built

- **Android app** (Kotlin, Compose, AGP 9.5, Kotlin 2.5): pairing with a single-use code, a home screen with the topics and levels, practice sessions of 5 with the app's own maths keypad or option buttons, feedback in Portuguese with the misconception behind a wrong option, a summary, and countdown cards for upcoming school tests with a review session in the last 3 days.
- **API contract** ([openapi.yaml](../../api/openapi.yaml)): Go types and server interface are generated from it, and CI fails if they drift; the Kotlin models are checked field by field by a unit test ([ADR-017](../adr/017-openapi-contract.md)).
- **Backend API**: sessions are regenerated from stateless exercise references, so answers never leave the server ([ADR-022](../adr/022-stateless-exercise-references.md)); an append-only attempt log where the first graded answer per position is final; device pairing with hashed tokens, a 4 KB body limit and rate limits ([ADR-021](../adr/021-early-eu-hosting-and-device-pairing.md)); the test calendar rule ([ADR-024](../adr/024-test-calendar-drives-practice.md)).
- **Production**: one small EU server, Docker Compose, Caddy with automatic HTTPS, an image built and smoke-tested in CI, and a deploy over SSH on every merge to main.

## What broke, and what was learned

- **CI could not run on a private repository** because of a billing problem; the repository went public, where Actions are free.
- **Maven Central rate-limited CI once** (HTTP 429); a re-run fixed it.
- **Compose 1.13 needs compileSdk 37.1+**; AGP 9 sets the minor SDK with `compileSdk { version = release(37) { minorApiLevel = 2 } }`.
- **Every CI debug build had a new signing key**, so each install meant uninstalling and pairing again. A fixed debug key is now committed; release builds will use a secret key ([ADR-023](../adr/023-sideloaded-apk-with-in-app-update.md)).
- **Robolectric's default screen is about 320×470 dp**: the keypad was below the fold and UI tests could not click it. Tests now render at tablet size and scroll to each control.
- **From the first session on a phone:** the feedback card repeated the verdict, and in dark mode "Certo!" sat on a wine-coloured card that reads as an error. Feedback now uses explicit green, amber and coral.
- **HGP tests have no exercises until M5**: they show as reminders, without a review button.
- **The UI is still too dark and plain for a child.** Step 9 is being redone around a bright, playful look.

## Decisions

- [ADR-014](../adr/014-native-kotlin-compose.md) amended: manual dependency injection instead of Hilt for now.
- [ADR-024](../adr/024-test-calendar-drives-practice.md): tests are shown from 7 days before, a review is offered 3 to 1 days before, never on the test day; days are counted in Europe/Lisbon.
- Test dates are school data: only subject and date are stored, on the server only, never in the repository.

## Next

- Step 10 first: signed release builds and an in-app update, so new versions reach the phone and the tablet without downloading APKs by hand.
- Step 9: a bright, child-friendly look, checked with her once.
- Step 11: her tablet, three sessions alone on different days.
