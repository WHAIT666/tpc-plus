# 2026-12-15 · A voice worth listening to

## Why

The tablet's own voice was the first thing to be rejected after v0.10.0. A good synthetic voice is easy to find, but a service that speaks on demand costs money on every use and stops the day the subscription does.

## The change ([ADR-028](../adr/028-recorded-voice.md))

The explanations come from rules, so the app can list everything it will ever say. Each sentence is recorded once and kept.

- **From 1,900 to 741 sentences.** "Quanto é 90 − 60?" is shown, and "Quanto sobra?" is said.
- **A test guards the list.** A question with a new sentence fails the build until it is on the list to record.
- **No recording, no button.** The old voice is gone.

## What I learned

Check the terms before choosing. Two services with excellent voices do not allow apps for under-18s: one not at all, the other only with written approval.

## Tests

- 10,000 exercises per level: everything they can say is on the list.
- The API names recordings only when all of them exist, and a clip name can never reach another file.
- The app downloads each recording once and plays it offline afterwards.

## Recording them (2026-12-16)

- **Ten long recordings, cut into 741 files.** Recording sentence by sentence would have meant 741 requests.
- **A second program listened to every file.** Speech recognition on the author's computer wrote down what each clip says, and a script compared it with the sentence it should say. 729 matched. One clip said "onze" where the sentence says "1", and 11 were doubtful. All 12 were recorded again, with the numbers written as words.
- **After that, 2 of the 12 were still heard with a different last vowel**, which is how European Portuguese sounds. They were kept.
- **All 741 are on the server**, and `admin voice missing` says 0. Released in v0.12.0.

Nobody has listened to all 741, and the voice has not been checked on a real device yet.
