# ADR-030: Replies to her questions can be listened to

**Status:** Accepted · 2026-12-16 · Complements [ADR-028](028-recorded-voice.md) and [ADR-029](029-her-own-questions.md)

## Context

The explanations have a recorded voice, because everything they say is known in advance (ADR-028). Replies to her own questions are new every time, and the Claude API returns only text. A child who is stuck on an exercise may not want to read three more sentences.

## Decision

- **The same voice.** The server sends the reply to ElevenLabs and gets it read by the voice of the recordings, with the same model (`eleven_v4`). The author listened to a real reply before choosing it. The cheaper model (`eleven_v4_turbo`, half the price) was not compared.
- **Off by default, with a key and a limit of its own:** $6 a month, separate from the questions. When the voice stops, she can still ask and read.
- **Paid only when wanted.** A reply is read the first time she taps "Ouvir", and the recording is kept, so listening again is free. After the first tap, the next replies of that session are read by themselves, as the explanations are.
- **Numbers go as words.** The server writes "4/12" as "quatro doze avos" and "2 fatias" as "duas fatias" before sending. One of the 741 recordings said "onze" where the sentence had a lone "1", and here nobody listens before she does. The text stays on the screen.
- **What is sent:** the text of the reply, after the filter of ADR-029. Not her question, her voice, a name or a device.
- **Only for her.** A recording is served only to the device that asked the question, and erased from the server with the words, after 30 days.
- **The app says so:** an AI answers, with an artificial voice.

## Cost

$0.08 per 1,000 characters ([pricing](https://elevenlabs.io/pricing/api), read 2026-12-16). The replies in the comparison of ADR-029 have 274 characters on average, so one reading costs about $0.02, and 10 a day about $7 a month. Numbers written as words make it slightly longer. The limit stops it at $6.

The cost is written down before each call, as in ADR-029. A call the service turns down is taken off again. One that fails on the way is not, because it may have been charged.

## What is no longer certain

- **Nobody checks a reading.** The 741 recordings were compared with their sentences; these are not.
- **It takes 6 to 7 seconds** the first time, in the two readings measured. The button shows that it is working, and says when it fails.

## Alternatives considered

- **The tablet's own voice.** Free, and rejected after v0.10.0: it sounds like a machine.
- **Only text, as in v0.13.0.** Still what she gets when this is off.
- **Azure voices in European Portuguese.** Cheaper, but another voice in the middle of the same conversation.
- **A model that speaks by itself.** The one that had helped her does not allow apps for under-18s (ADR-027).

## Consequences

- A second company processes text of the app while she uses it. Its policy allows apps for under-18s only with written approval. The author asked for it and reports that it was given; the reply is kept outside this repository.
- How long the service keeps the text is not something the server controls: the mode that keeps nothing is for enterprise customers only. Her parents are told.
- A second secret on the server. The key can be limited to text to speech and to a number of credits, and should be.
- The tablet keeps the recordings it played in the app's cache until Android or an adult clears it.
