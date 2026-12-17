# TPC+

[![backend](https://github.com/WHAIT666/tpc-plus/actions/workflows/backend.yml/badge.svg)](https://github.com/WHAIT666/tpc-plus/actions/workflows/backend.yml)
[![android](https://github.com/WHAIT666/tpc-plus/actions/workflows/android.yml/badge.svg)](https://github.com/WHAIT666/tpc-plus/actions/workflows/android.yml)
[![deploy](https://github.com/WHAIT666/tpc-plus/actions/workflows/deploy.yml/badge.svg)](https://github.com/WHAIT666/tpc-plus/actions/workflows/deploy.yml)

> Photograph a finished homework page. Get fresh practice on the same topic, at the right level, with instant feedback.

TPC+ ("TPC" is Portuguese for *trabalhos para casa*, homework) is an Android tablet app and a Go backend built for one real user: a 5th-grade student in Portugal who struggles with maths. When she finishes her homework, in any subject, she photographs the page. The app works out the subject and the topic and gives her new exercises she has not seen, checked before she ever sees them.

**Status:** M0 (discovery) done · **M1 (exact maths engine) done** · **M2 (usable app) live on her tablet**, field test in progress · see [What works today](#what-works-today-m2) and the [Roadmap](#roadmap)

---

## What works today (M2)

The app runs on her tablet, talks to an API in the EU and updates itself. Every screen below uses **demo data**.

| Choose a friend | Home | A question | After a mistake | Summary |
|---|---|---|---|---|
| ![](docs/media/m2-look/choose-friend.png) | ![](docs/media/m2-look/home.png) | ![](docs/media/m2-look/exercise.png) | ![](docs/media/m2-look/feedback-wrong.png) | ![](docs/media/m2-look/summary.png) |

- **A friend to study with.** She chooses one of four original characters, drawn in code with five moods, and names it. The friend greets her, asks each question, cheers right answers with confetti and encourages after mistakes ([devlog](docs/devlog/2026-12-09-m2-kid-friendly-look.md)).
- **Maths practice from the exact engine.** Sessions of 5 exercises are graded on the server, and answers never reach the tablet ([ADR-022](docs/adr/022-stateless-exercise-references.md)).
- **She keeps trying, and never gets the answer.** Every mistake brings another explanation: first a clue that names the mistake, then a conversation that solves it with her one small question at a time, then a similar exercise solved. These come from rules, with no language model ([ADR-027](docs/adr/027-guided-conversation.md)). Explanations have a recorded voice ([ADR-028](docs/adr/028-recorded-voice.md)), subtractions are drawn as bars, and there is a board to write on ([ADR-026](docs/adr/026-keep-trying-never-the-answer.md)).
- **She can ask her own questions.** An optional extra that an adult turns on: the Claude API answers, and the server removes personal data, holds back any reply with the answer, and keeps the month under a fixed limit ([ADR-029](docs/adr/029-her-own-questions.md)). Replies can be listened to when an adult turns the voice on, with a limit of its own ([ADR-030](docs/adr/030-spoken-replies.md)).
- **The rules are tested, not hoped for.** 150,000 generated exercises are checked so that no clue or guide contains the answer, and 15,000 so that every worked step ends in the right one.
- **Levels unlock one by one.** Each topic starts at level 1; 4 of 5 right on the first try open the next. A guess in a few seconds gets "Com calma!", and stars come only from right answers ([ADR-025](docs/adr/025-guided-level-progression.md)).
- **Her school tests drive practice.** Each test shows a countdown on the home screen, and a mini-test of 8 exercises is offered in the last 3 days. A calendar shows the whole term, and her friend reminds her twice a day in the week before a test if she has not practised ([ADR-024](docs/adr/024-test-calendar-drives-practice.md)).
- **Updates without a cable.** Git tags produce signed releases. The app downloads the new version, checks its SHA-256 and installs it ([ADR-023](docs/adr/023-sideloaded-apk-with-in-app-update.md)).
- **Driven by field data.** The calendar was her own request on day one. Teaching feedback, guided levels and the "Com calma!" nudge followed what the attempt log showed. Her data stays on the server and is never quoted here.

| A conversation, one small question at a time | Her own question | A board to write on |
|---|---|---|
| ![](docs/media/m2-guided-help/talk.png) | ![](docs/media/m2-guided-help/ask-tablet.png) | ![](docs/media/m2-guided-help/board-tablet.png) |

## The problem

- Homework comes back "done", but nobody knows whether she understood it. When she gets stuck, the class group chat sends her the answer.
- After homework there is no extra practice at her level on what she is learning right now.
- Generic practice apps don't follow her textbook or her class's pace, and a chatbot that makes up questions can't be trusted with a 10-year-old.

## How it works

```mermaid
flowchart LR
    P[Photo of the homework page] --> S[On-device scan + OCR<br/>ML Kit]
    S --> G{OCR quality gate}
    G -- retake --> P
    G -- ok --> C[Classify subject + topic<br/>Claude, fixed catalogue]
    C --> M{Practice mode}
    M -- Maths --> A[A · Exact generators<br/>computed answers]
    M -- page has content --> B[B · Grounded generation<br/>validated + verified]
    M -- otherwise --> K[C · Bank of<br/>human-approved questions]
    A --> R[Session of 5 short exercises<br/>instant feedback]
    B --> R
    K --> R
```

### Three practice modes

| Mode | Used for | Why it can be trusted |
|---|---|---|
| **A · Exact** | Maths | Exercises and answers are **computed** with exact rational arithmetic (`math/big.Rat`), never generated by a language model. Property tests check thousands of exercises against an independent implementation. |
| **B · Grounded** | Text subjects (History & Geography of Portugal first) | Questions are generated **only from the page**. Each one carries up to three evidence spans that are checked in code, and a separate verifier sees only those spans. Anything uncertain is blocked. |
| **C · Approved bank** | When the page has too little content | Questions a human has already reviewed and approved. The bank grows with use. |

## Engineering highlights

The features below are designed and documented, and get built milestone by milestone. A number goes in the Evidence table only once it has been measured.

- **No answer without proof.** What can be computed is computed. Everything else is grounded in the page and verified, and the remaining risk is measured and stated ([ADR-001](docs/adr/001-no-answer-without-proof.md)).
- **Statistical quality gate.** Human review with severity levels. A topic opens to the child only with at least 100 reviewed questions, 0 critical errors and a Wilson lower bound of at least 93% ([ADR-010](docs/adr/010-statistical-quality-criterion.md), [ADR-015](docs/adr/015-per-topic-review-mode.md)).
- **Privacy by design.** OCR runs on the tablet, images are never stored and only text leaves the device by default ([ADR-003](docs/adr/003-on-device-ocr-text-by-default.md)).
- **Threat-modelled API.** Per-family isolation with tests that prove it, rotating refresh tokens with reuse detection, child/parent/operator roles and transactional idempotency ([ADR-012](docs/adr/012-family-isolation-roles-idempotency.md)).
- **AI cost circuit breaker.** A daily quota derived from the monthly budget, with an atomic reservation before each call. When the budget runs out, mode B turns off and modes A and C keep working ([ADR-013](docs/adr/013-ai-cost-ceiling.md)).

## Evidence

| Metric | Value | How it is measured |
|---|---|---|
| Maths exercises verified by an independent implementation | **150,000**, 0 failures (5 skills × 3 levels × 10,000 seeds) | Property tests: an oracle in a separate test package recomputes every answer from the prompt with `int64` ([M1 devlog](docs/devlog/2026-11-20-m1-exact-engine.md)) |
| Answer parser robustness | **25.1 million** fuzzed inputs in 60 s, 0 crashes | `go test -fuzz=FuzzParse`; 10 s on every CI run |
| Topic classification accuracy (top-1 / top-3) | *M4 — not measured yet* | Labelled eval set of real homework photos |
| Mode B pass rate in human review (95% Wilson lower bound) | *M5 — not measured yet* | Stratified review per topic |
| p95 latency per session | *M6 — not measured yet* | Production metrics |
| Average AI cost per session | *M5 — not measured yet* | `ai_usage` table |
| Generated exercises whose worked steps end with the right answer | **15,000**, 0 failures (5 skills × 3 levels × 1,000 seeds) | `TestStepsEndWithTheAnswer` |
| Recorded sentences checked by speech recognition | All **782**; 12 were recorded again | Each clip transcribed and compared with its sentence ([first 741](docs/devlog/2026-12-15-m2-recorded-voice.md), [last 41](docs/devlog/2026-12-17-m2-mini-test.md)) |
| Replies to her questions that showed the answer | **0 of 20** (two models, 10 test questions each) | The server's filter, then every reply read through, on the live server ([ADR-029](docs/adr/029-her-own-questions.md#model-and-effort)) |
| Cost of one question | **$0.009** on average (Claude Opus 5.5, low effort, 10 questions) | `tutor.jsonl`, real token counts |
| Automated tests | **372** backend (Go, incl. subtests) · **141** Android (JVM + Robolectric UI) | `go test ./...` · `./gradlew testDebugUnitTest` |
| She completes 3 sessions alone on different days | **Met on 3 different days**; the quality of those sessions is still under watch ([devlog](docs/devlog/2026-12-13-m2-guided-levels.md)) | Attempt log, `admin report` |

## Tech stack

| Layer | Choice | Why |
|---|---|---|
| Android app | Kotlin, Jetpack Compose, Material 3, Retrofit, kotlinx.serialization, manual DI (Hilt and Room when M3 needs them) | Native Android: strong demand in the target job market, direct access to ML Kit |
| Vision | ML Kit Document Scanner + Text Recognition v2 | Runs on the device, so photos never leave the tablet |
| Backend | Go (`net/http`, `log/slog`), modular monolith | Simple to run and test; standard library first |
| Data | Now: an append-only JSONL attempt log and JSON stores ([ADR-021](docs/adr/021-early-eu-hosting-and-device-pairing.md)). From M3: PostgreSQL, `pgx`, `sqlc`, `goose` | Start small and replaceable; real SQL with type-checked queries when families arrive |
| AI | Now: Claude API (Opus 5.5, low effort) for her own questions, behind a filter and a monthly limit. From M4: structured outputs and prompt caching | Explains where rules cannot; later classification, grounded generation and verification, constrained by schemas |
| Quality | Property and golden tests, native fuzzing, golangci-lint, an OpenAPI contract checked on both sides, Robolectric screenshot tests | Bugs caught before a child sees them |
| Delivery | Docker, GitHub Actions, a VPS in Helsinki, Caddy; signed APKs on GitHub Releases with in-app update | Small, cheap and reproducible |

## Repository layout

```text
api/openapi.yaml      The API contract (OpenAPI 3.1): Go server types are generated from it, Kotlin models are checked against it
backend/
  cmd/api/            The HTTP API
  cmd/admin/          Pairing, test calendar, releases and the practice report, run on the server
  cmd/practice/       Terminal practice session
  internal/engine/exact/  Deterministic generators with worked steps; property and golden tests
  internal/grading/   Answer parser (fuzzed), exact grader, formatting
  internal/feedback/  What she reads after each answer
  internal/httpapi/   Handlers, auth, rate limits, levels and reminders
  internal/tutor/     Her own questions: prompt, answer filter, monthly limits, Claude client, reading aloud
  internal/voice/     The sentences the app can say, and their recordings
  internal/attemptlog/, calendar/, devices/, release/   Small file-backed stores (M2)
  testdata/golden/    Pinned generator output
android/app/          Kotlin + Compose app: friends, home, sessions, calendar, update, reminders
deploy/               Compose file, Caddyfile and the server runbook
docs/adr/             Architecture decision records
docs/devlog/          What was built, what broke, what was learned
docs/media/           Screenshots (rendered in CI with demo data), GIFs and videos
```

## Getting started

The backend needs only Go (the version in [`backend/go.mod`](backend/go.mod)), no other dependencies.

```bash
cd backend
go test ./...                                   # 372 tests, incl. 150,000 property-checked exercises
go run ./cmd/practice -level 3 -n 5             # a practice session in the terminal
go run ./cmd/practice -skill mat.fracoes_somar_subtrair -level 2 -seed 42   # replay a session exactly
```

![A practice session in the terminal: options, feedback that names the misconception, a hint after invalid input, and the score](docs/media/m1_cli-session_2026-11-20.gif)

Skills: `mat.fracoes_equivalentes`, `mat.comparar_fracoes`, `mat.fracoes_somar_subtrair`, `mat.fracao_de_quantidade`, `mat.arredondar`, each with levels 1–3. A wrong answer prints the worked steps.

The Android app builds with the Gradle wrapper (JDK 21):

```bash
cd android
./gradlew testDebugUnitTest assembleDebug       # unit and UI tests; screenshots land in app/build/screenshots
```

## Roadmap

| Milestone | Scope | Status |
|---|---|---|
| M0 · Discovery | Interviews, school report, consent, topic choice | 🟡 Mostly done |
| M1 · Exact engine | Maths generators, grader, parser, property tests, fuzzing, CLI | ✅ Done |
| M2 · Usable app | Kotlin app, manual topic choice, 5-exercise session, test calendar, a friend to study with, in-app update | 🟡 Field test with her ([spec](docs/m2-spec.md)) |
| M3 · Data and security | Postgres, families, tokens, idempotency, progress | ⚪ |
| M4 · Scan and classify | ML Kit, OCR gate, classification eval | ⚪ |
| M5 · HGP (modes B + C) | Grounded generation, verifier, review, budget | ⚪ |
| M6 · Production | EU deploy, CI/CD, backups, observability, demo mode | ⚪ |
| M7 · Adaptive and expansion | BKT vs simple rule, more subjects | ⚪ |

What is built, what is missing and when each milestone counts as done: [docs/milestones.md](docs/milestones.md).

## Privacy

The user is a minor. Her parents gave written consent before any of her data was used. She is identified only by a nickname. Photos are processed on the tablet and not stored. The real homework photos in the evaluation set stay private and are never committed. When she asks a question of her own, the exercise and her words go to the Claude API, processed in the United States, without her name, device or school. They are kept on our server for 30 days so that an adult can read them. If the voice is on, the text of a reply she listens to goes to ElevenLabs. All screenshots and videos in this repository use demo mode with made-up data.

## Documentation

- [Architecture](docs/architecture.md)
- [Decision records](docs/adr/)
- [Milestones](docs/milestones.md)
- [M1 specification](docs/m1-spec.md)
- [M2 specification](docs/m2-spec.md)
- [Discovery summary](docs/m0-discovery.md)
- [Curriculum alignment (5th grade, Portugal)](docs/curriculum-alignment.md)
- [Devlog](docs/devlog/)

---

Built by André Santos.
