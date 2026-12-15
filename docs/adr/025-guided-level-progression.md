# ADR-025: Levels unlock one by one

**Status:** Accepted · 2026-12-13 · Amended by [ADR-026](026-keep-trying-never-the-answer.md): "right" means right on the first try

## Context

Field data from her tablet (her answers are kept on the server only):

- In the first two days she started sessions and finished none. She always picked level 3 of a topic, the word problems, and left after one or two mistakes.
- Feedback that teaches the method ([devlog](../devlog/2026-12-11-m2-teaching-feedback.md)) got sessions finished: one a day for three days. But two of those three were guesses, with answers every 3 to 6 seconds and the same number typed again and again.
- **Finishing alone earned a star, so racing to the end paid.**

Every level was open. Without guidance, a 10-year-old picks what sounds most fun, and here that is the hardest level. Level 3 builds on levels 1 and 2, and she skipped them.

## Decision

- **Each topic starts at level 1 on each device.** The next level unlocks after a finished session on the level below with **at least 4 of 5 right**. "Quase" (not simplified) does not count as right.
- **The server is the source of truth.**
  - It computes the levels from the attempt log: one above the highest level passed.
  - `GET /v1/skills` sends `unlocked_level` per topic.
  - `POST /v1/sessions` refuses a locked level with 403 `locked`, and the message names the level to do first.
  - Test reviews are logged under their own label and unlock nothing.
- **The app:**
  - Shows a padlock and "Acerta 4 em 5 no nível N para abrir" on a locked level.
  - When a session opens the next level, shows "Desbloqueaste o nível N!" with an open padlock.
  - Reloads the topics quietly on return to the home screen.
- **Guessing is discouraged, not punished:**
  - A wrong answer within 4 seconds of the exercise appearing gets "Com calma! Lê o exercício com atenção, tu consegues."
  - Stars come from right answers only (0 right, 0 stars). Before, finishing alone earned a star.

## Alternatives considered

- **Recommend level 1 but keep everything open.** It is cheaper, but the data shows she goes for level 3 regardless.
- **Unlock by time spent or by sessions finished.** Rejected: rushing would unlock levels too, which is the behaviour to stop.
- **Lock on the device only.** Rejected: a reinstall would reset it, and the server already holds the log.

## Consequences

- **Existing devices start again at level 1 on every topic**, because nothing was passed under the new rule. On her tablet this is intended.
- **Testing level 3 on a test phone now means passing levels 1 and 2 first**, which is also an end-to-end test of the rule.
- **The pass mark (4 of 5) lives on the server.** The app keeps a copy only to celebrate; the server decides.
- **M3 moves progress to Postgres.** The rule stays the same.
