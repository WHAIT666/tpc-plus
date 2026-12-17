# ADR-024: The test calendar drives practice priority

**Status:** Accepted · 2026-12-09

## Context

Her grades are decided by school tests, and the success criterion agreed in M0 is the next maths evaluation ([m0-discovery.md](../m0-discovery.md)). Practice is worth most in the days before a test on the same topics, and the teacher asks for more regular study. Schools in Portugal publish a calendar of tests per term, so the dates are known weeks ahead.

## Decision

A **test** is a subject, a date and, when known, the topics it covers (catalogue IDs, [ADR-004](004-fixed-catalogue-of-topics.md)). An adult enters it; the app never guesses dates.

**The rule** (simple and explainable, in the spirit of [ADR-011](011-simple-rule-before-bkt.md)):

| Days before the test | What the app does |
|---|---|
| 7 to 1 | The home screen shows a countdown card ("Teste de Matemática daqui a 5 dias") and lists the test's topics first, marked "Para o teste" |
| 3 to 1 | A "Revisão para o teste" session mixes the test's topics and levels |
| After the test | Back to normal; the card disappears |

She still chooses what to practise; the rule only orders and suggests.

**In M2** (maths only): tests live in a small JSON file on the server, entered with `cmd/admin tests add|list|remove`; `GET /v1/tests/upcoming` feeds the home screen.

**In M3:** parents add and edit tests in the parent role, and the rule feeds spaced review: review intervals shrink as a test approaches.

**In M5:** the same rule covers History & Geography as soon as that subject has practice.

## Alternatives considered

- **Sync with the school platform** — no public API, and it would mean holding the parents' school credentials.
- **A general calendar integration (Google Calendar)** — OAuth and a second source of truth for a handful of dates per term.
- **Let her enter the tests** — she is 10; dates entered by an adult are more reliable, and she still sees them.
- **Force test topics in the last days** — pressure where we want habit; suggesting is enough, and the log will show whether it works.

## Consequences

The attempt log can show whether practice rises before tests (evidence of a habit, not proof of better grades). Test dates and subjects are her school data: stored on the server only, never in the repository, with no school name. One more endpoint and one more admin command in M2; the parent role takes over in M3.

## Amendment (2026-12-09): a calendar screen with the whole term

On the day the app reached her tablet, she asked to see **all** her tests, not only the next 7 days.

- `GET /v1/tests` lists every test from today on, with the same countdown and review rule. `calendar.Rule` now filters the same `calendar.Ahead` list down to the 7-day window, so the two lists cannot drift apart.
- The home screen keeps the 7-day window for its cards and for ordering topics. A "Calendário de testes" button opens the whole term, grouped by month. Each test shows a date tile in its subject's colour, a countdown, and the review in the last 3 days.
- Nothing new is stored. The dates stay on the server, as before.

## Amendment (2026-12-13): reminders before a test

The author asked: when a test is near and she has not studied that day, remind her, at least twice a day.

- **The server decides.** `GET /v1/reminder` says remind only when all of these hold:
  - a test **with exercises** is **1 to 7 days** away (never on the test day);
  - she has **not finished a session today**, in her time zone. One exercise is not studying.
- **The tablet asks twice a day**, at 17:30 and at 19:30, through an inexact Android alarm. The alarm is set again after every check, after a restart and after an update. When the answer is yes, it posts a notification in her friend's voice: "Faltam 3 dias para o teste de Matemática! Bambu está à tua espera." Tapping it opens the app.
- **No Google services** (no push messaging). Nothing about her leaves the server; the tablet only gets the yes or no and the test to mention. Android 13+ asks once for permission to notify.

## Amendment (2026-12-17): the review is a mini-test

- **Eight exercises instead of five**, one topic after another at mixed levels. Levels that are still locked for practice can appear: the test will not wait for them.
- **Give a test its topics** (`admin tests add -topics …`) when they are known. Without them the review takes every maths topic.
- A session counts as finished when every one of its own exercises is graded, not after a fixed five.
