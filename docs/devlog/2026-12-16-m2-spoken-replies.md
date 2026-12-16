# 2026-12-16 · Replies she can listen to

## Why

The explanations speak, and the replies to her own questions did not. The help that started all this was a spoken one.

## The change ([ADR-030](../adr/030-spoken-replies.md))

- **"Ouvir" under each reply**, with the voice she already knows. The server asks for the reading only when she taps it, and keeps it.
- **No new endpoint.** A reply has a clip, like any explanation, and the app plays it with the same code. The server makes it the first time.
- **Its own limit**, so a talkative day cannot use up the questions.

## What I learned

"Read this text" hides a translation. "1/10 = ?/30" has to become "um décimo é igual a quantos trinta avos", and "2" is "dois" or "duas" depending on what is being counted. A voice service guesses, usually well. One wrong number in an explanation of fractions is enough to lose her, so the server does not leave it to the guess.

## Tests

- **Numbers:** prompts, clues and worked steps of 9,000 exercises leave no digit or symbol for the voice to guess.
- **The limit:** replies that all looked affordable when they were written still stop at the month's limit.
- **Who can listen:** another device, another clip or a path gets nothing.
- **Failures:** a call that is turned down costs nothing, one that is lost keeps its cost, and both can be tried again.
- **Erasing:** the recording goes with the words.
- **App:** a button only where there is a recording, waiting, and a failure that says so.

## The first real readings

Two questions from a test device, on the live server:

| | Measured |
|---|---|
| Reply on the screen | 3.0 s and 4.3 s |
| First reading, from tap to audio | 5.8 s and 6.9 s |
| The same reading again | 0.4 s |
| Words that differ from the text, by speech recognition | 0 |
| Estimated cost of both, at the list price | $0.05 |

"3/5 − 1/5" was read "três quintos menos um quinto".

Six seconds is a wait she will notice. If it bothers her, the next things to try are the faster model and playing the audio while it arrives.

Released in v0.14.0, with the voice on. Not checked yet: the button on a real device, and whether she uses it.
