# ADR-028: A recorded voice, not a synthesiser on the tablet

**Status:** Accepted · 2026-12-15 · Replaces the read-aloud part of [ADR-026](026-keep-trying-never-the-answer.md)

## Context

Explanations were read by the tablet's own text-to-speech engine. It sounds like a machine, and a tired child does not listen to it. A natural synthetic voice needs a service, which costs money per use, can be cancelled, and would be called while she practises.

Nothing here is free text: every explanation comes from rules (ADR-026, [ADR-027](027-guided-conversation.md)). So everything the app can say is known in advance.

## Decision

- **Every sentence is recorded once**, with one natural voice, and the files are kept on our server. Nothing calls a voice service while she practises.
- **What is said is simpler than what is shown.** `internal/voice` turns each written sentence into a spoken one. Numbers are said where there are few combinations ("Quanto é 3 vezes 7?"). Elsewhere the sentence is general, because the numbers are on the screen. This brings about 1,900 written questions, plus clues and help, down to **741 spoken sentences** (782 since v0.15.0, with two more topics).
- **The list is in the repository** (`sentences.txt`), and a test fails when the app can say something that is not on it.
- **The recordings are not in the repository.** The code is open, the voice is licensed. They live in the server's data directory. `admin voice missing` says what a server lacks, and the API logs it at start.
- **All or nothing.** A reply names its recordings only when every sentence of it has one. Otherwise there is no button to listen.
- **The tablet keeps each recording** after the first time. A recording is named after the words it says, so a changed sentence cannot play an old one.
- **Silent until asked.** After she presses "Ouvir" once, each new explanation in that session is read too, as in a conversation.

## Alternatives considered

- **The tablet's engine.** Rejected: how it sounds was the problem.
- **A voice service called on demand.** Rejected: cost, a dependency, and requests tied to when a child practises.
- **Cut sentences into pieces and join the numbers in.** Rejected: it sounds like a train station.

## Consequences

- A new skill, or a reworded hint, needs its sentences recorded before it can be heard. The test says which.
- Solved examples are not read: they are full of numbers. The conversation covers the same ground.
- The voice's terms must allow an app for a child. That is checked, in writing, before recording.
