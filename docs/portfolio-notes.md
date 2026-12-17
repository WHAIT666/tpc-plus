# Portfolio notes

A running log of CV and portfolio material. **Rule:** a bullet moves to "Ready" only when every number in it has been measured and can be shown in this repository.

## Ready

- Built an exact maths engine in Go for a 5th-grade practice app: 3 fraction skills × 3 levels, with exact rational arithmetic (`math/big.Rat`), deterministic seeded generation and golden tests.
- Verified 150,000 generated exercises against an independent `int64` oracle with property tests (0 failures), and confirmed the tests catch bugs with deliberate mutations.
- Hardened the answer parser for a child's keypad with table tests and native Go fuzzing: 25.1 million inputs in 60 s, 0 crashes; fuzzing runs on every CI build with `go vet`, golangci-lint and the race detector.
- Designed multiple-choice wrong answers from named misconceptions, so feedback explains the child's mistake instead of just saying "wrong".

- Shipped an Android app (Kotlin, Jetpack Compose) and a Go API to a real 10-year-old user. Releases are signed from Git tags and published by CI; the app downloads each new version, verifies its SHA-256 and installs it without a cable. The API deploys to an EU VPS on every merge.
- Iterated from field data within days: reading the attempt log showed abandoned sessions, then guessing. I shipped worked-step feedback for every exercise (checked over 9,000 generated exercises), guided level progression enforced by the server, and a nudge against guessing.
- Built a contract-first API: one OpenAPI 3.1 file generates the Go server types and checks the Kotlin models, so a renamed field fails in CI instead of on the tablet.
- Reviewed every UI change without an Android SDK, using screenshot tests rendered in CI (Robolectric native graphics) with demo data.
- 372 backend tests (Go, incl. subtests) and 141 Android tests (JVM and Robolectric UI) run on every push.
- Added an LLM tutor for a child behind deterministic guardrails: personal data removed before the call, every reply checked for the answer in digits and words, and a hard monthly budget reserved before each call. 0 of 20 adversarial and ordinary test questions showed the answer; $0.009 per question.
- Chose the model by measuring two on the same questions (quality, latency, cost) instead of by default.
- Replaced a synthetic voice with 782 pre-recorded sentences. A test fails the build if the app can say something that is not on the list, and speech recognition checked every clip (12 recorded again).

## Drafts — fill the [ ] with real numbers, do not use before they are true

- Built an Android app (Kotlin, Jetpack Compose) and a Go backend that turn a photo of any 5th-grade homework page into new practice on the same subject and topic, designed with and for a real student.
- Three practice modes: exact generators with rational arithmetic for maths, grounded LLM generation with deterministic validation and a minimal-context verifier, and a bank of human-approved questions.
- Question quality gated by human review: [N] questions reviewed, 0 critical errors, [X]% pass rate (95% Wilson lower bound [Y]%).
- Subject and topic classification with LLM structured outputs: [X]% top-1 topic accuracy on a [N]-item labelled eval set; p95 latency [T] s; [C] per session.
- Threat-modelled API: per-family isolation proven by authorisation tests, rotating refresh tokens, idempotent answers and an AI cost circuit breaker; deployed with Docker and GitHub Actions in an EU region.

## Interview stories (STAR)

- **The first user asked for a feature on day one.** The day the app reached her tablet, she asked to see every test, not just the next week. A new endpoint, a calendar screen and the release were live the same afternoon ([devlog](devlog/2026-12-09-m2-calendar-screen.md)).
- **Data beat my design.** I gave her free choice of levels and a star for finishing. The attempt log showed her jumping to the hardest level and racing through answers to reach the confetti. Levels now unlock with 4 of 5 right, stars come only from right answers, and a wrong answer gets the method, not just the result ([ADR-025](adr/025-guided-level-progression.md)).
- **"It looked fine in CI".** Screenshot tests rendered a variable font correctly, but her phone ignored variation settings and drew every title at the thinnest weight. Static weights cut from the same OFL font fixed it. The lesson: test on the real device, not only on the renderer.

- **Two new topics the day before the test.** Her class worksheet had comparing fractions and rounding, and the app did not. Both were live the same evening, with 60,000 exercises checked against an independent implementation. Topics, levels and grading live on the server, so the app on her tablet needed no update ([devlog](devlog/2026-12-17-m2-mini-test.md)).
- **The model was the easy part.** The filter that stops a tutor from giving the answer looked done until a test over every skill and level showed that 420 of 3,000 simplifying exercises got through: 18/24 in the question has the same value as 3/4 in the answer ([devlog](devlog/2026-12-16-m2-her-own-questions.md)).
- **Saying no to the obvious provider.** Gemini had already helped her by voice, but its API terms forbid apps for under-18s. I used rules for the conversation, recordings for the voice, and a provider whose terms allow minors for the free questions ([ADR-027](adr/027-guided-conversation.md), [ADR-029](adr/029-her-own-questions.md)).
- **The standard library was too permissive.** `big.Rat.SetString` accepts `-3/4`, `1e5`, `0x10` and reads `010/3` as 8/3. A grader built on it would mark nonsense correct. Wrote strict validation first and fuzzed it (25.1M inputs, 0 crashes) ([ADR-019](adr/019-strict-answer-input.md)).
- **Tests that prove they can fail.** Property tests check 90,000 exercises against an oracle that reads the prompt back with `int64` maths; each one was shown to fail on a deliberate bug. They also caught a real edge case: two misconceptions giving the same value (2/4 and 3/6 for 1/4) ([ADR-020](adr/020-misconception-distractors.md)).
- **Discovery changed the plan.** The interview and the school report moved the first text subject from Natural Sciences to History & Geography, and showed that the real competitor is the class group chat ([m0-discovery.md](m0-discovery.md)).

## Media to capture

- [x] M1: terminal GIF of a practice session ([`docs/media/m1_cli-session_2026-11-20.gif`](media/m1_cli-session_2026-11-20.gif))
- [x] M2: screenshots of every screen, rendered in CI with demo data ([`docs/media/m2-look`](media/m2-look/))
- [ ] M2: screen recording of a full session on the tablet, in demo mode
- [ ] M5: screenshot of the review queue with Wilson statistics
- [ ] M6: 60-second product video
