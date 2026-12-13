# 2026-12-13 · Learn level 1 before the word problems

## The data

After the feedback started teaching the method, she finished a session on three different days, so step 11's "three sessions alone" was met on paper. But two of the three were guesses: answers every 3 to 6 seconds, the same number again and again. She still went straight to level 3. Her answers stay on the server; only the pattern is written here.

## The change ([ADR-025](../adr/025-guided-level-progression.md))

- **Each topic starts at level 1.** The next level opens after **4 of 5 right**.
  - The server computes it from the attempt log and sends it with the topics.
  - It refuses a locked level with a message saying which level to do first.
- **On the home screen**, a locked level is greyed out, with a padlock and "Acerta 4 em 5 no nível N para abrir". Passing a level ends the session with "Desbloqueaste o nível N!".
- **"Com calma!"** appears after a wrong answer given within 4 seconds of the exercise appearing. A quick right answer is fine.
- **Stars come from right answers only.** Before, finishing alone earned a star.

## Tests

- **Attempt log:** a new device, 3 of 5, an unfinished session, 4 of 5, other devices and topics, the cap at the last level, and reviews unlocking nothing.
- **API:** a locked level gets a 403 with the right message; 3 of 5 does not unlock, 5 of 5 does; other topics stay at level 1. The existing tests unlock levels through the log, because unlocking over HTTP hits the rate limit, as it should.
- **App:**
  - a fast wrong answer triggers the nudge, while a slow wrong one and a fast right one do not;
  - a locked level shows its reason and cannot start;
  - the summary celebrates only with 4 or more right;
  - the nudge appears on screen.

## Next

Watch for sessions finished with real effort, and for her first "Desbloqueaste o nível 2".
