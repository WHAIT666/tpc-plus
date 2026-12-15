# ADR-026: A first miss gets a clue and a second try

**Status:** Accepted · 2026-12-15 · Amends [ADR-020](020-misconception-distractors.md) and [ADR-025](025-guided-level-progression.md)

## Context

A wrong answer showed the right one at once, with the worked steps, and the exercise was over. The child could read the method but not use it: the next exercise had other numbers. Her uncle asked for her to be able to keep trying after the suggestion.

The attempt log also showed a pattern in typed answers: in subtractions of fractions the denominators were subtracted too, as in 5/8 − 1/4 = 4/4, while additions were done correctly. Feedback could only say "wrong", because misconceptions were known for multiple choice only.

## Decision

- **One second try per exercise.** A first answer that is wrong or not simplified gets a clue, and she answers the same exercise again. After a second miss come the answer and the worked steps, as before.
- **The clue never gives the result away**, not even an intermediate one. Every generator writes its own (`Exercise.Clue`). A property test checks over 10,000 seeds per level that a clue has no "=" and no number that is missing from the prompt.
- **A known mistake is named.** Generators list the wrong answers that known misconceptions lead to (`Exercise.Mistakes`): adding or subtracting the denominators too, and answering with the multiplier in 3/4 = ?/20. The explanation comes before the general clue, or replaces it when it already says what to do next.
- **Subtraction is drawn.** The clue shows both fractions as bars of the same length, so parts of different sizes are visible. The solution shows the parts crossed out.
- **Only first answers count** towards the next level, and towards two or three stars. A multiple choice with two tries is right half the time by guessing. A second-try success is praised, shown in the summary, and earns at least one star.
- **The app opts in.** It sends `attempt` (1 or 2). Without it the server answers as before, so a tablet that has not updated keeps working.
- **The idempotency key is (session, position, attempt).** Repeating a request after losing the connection uses up no try.

## Alternatives considered

- **Try again after seeing the worked steps.** Rejected: the steps end with the answer, so the second try would be copying.
- **Unlimited tries.** Rejected: it rewards guessing, which ADR-025 set out to stop, and leaves a stuck child stuck.
- **Count second tries towards the next level.** Rejected for now: the level would open for a child who needed a clue every time.
- **Let the app decide and keep the second try to itself.** Rejected: the first response would have to carry the answer, and the log would not show whether clues work.

## Consequences

- The log gets a `try` field on second attempts. Lines without it are first answers, so old logs keep their meaning.
- `admin report` has a new column, "ON 2ND TRY": how many misses the clue turned into right answers.
- Each new skill needs a clue, and a list of known mistakes where there are any.
- The terminal CLI keeps one try.
