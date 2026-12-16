# ADR-029: Her own questions go to a language model

**Status:** Accepted · 2026-12-16 · Complements [ADR-027](027-guided-conversation.md), applies [ADR-013](013-ai-cost-ceiling.md)

## Context

Explanations come from rules ([ADR-026](026-keep-trying-never-the-answer.md), ADR-027). They are always right and never give the answer away, but they answer the question the app thinks she has. "What do I do with the other fraction?" has no place to go.

ADR-027 left a language model out because it would have depended on one person's subscription. A prepaid API account with a limit removes that objection: it costs a few dollars a month, and when it stops, only this feature stops.

## Decision

- **An extra, off by default.** A "Tenho uma dúvida" button next to the exercise, shown only when the server says it would answer (`can_ask`). Everything else works the same without it.
- **On only with her parents' agreement.** An adult turns it on with `admin tutor on`.
- **The Claude API**, because its terms allow products for minors, with safeguards. The model is a setting.
- **What is sent:** the exercise, its worked steps, her wrong answers to it, her question, and the last four questions about the same exercise. No name, no device, no school, no history. E-mail addresses, links and phone numbers she writes are removed first.
- **The answer is never shown.** The model is told not to give it, and the server checks every reply, in digits and in words. A reply with the answer is asked for again once. If it happens again, she gets the exercise's own clue.
- **A hard limit** of $5 a month by default, 40 questions a day per device. Before each call the worst it can cost is written to the log, and settled with the real cost after. A call that fails keeps its worst cost.
- **It says what it is.** Next to the box: an AI answers, it can be wrong, and she should not write her name, school or address.
- **If she writes that she is hurt or afraid**, the model is told to leave the exercise, send her to an adult she trusts and mention SOS Criança (116 111). When the model declines to answer, she is sent to an adult.
- **Adults can read it.** `admin tutor questions` shows what she asked and what she was told. The words are erased after 30 days, and only the cost is kept.

## What is no longer certain

This is the one part of the app that tests cannot prove right:

- The filter cannot see an answer that is also a number of the exercise ("1/2 de 4"), or one that is described without being said.
- The model can explain something badly.

That is why it is an extra, why it says so, and why the rule-based help stays first.

## Alternatives considered

- **Gemini API.** Its terms forbid apps that under-18s are likely to use (ADR-027).
- **A model on the family's own computer.** No cost and nothing leaves the house, but it needs the computer on, and small models are weaker in European Portuguese.
- **A second model to check the first.** Twice the wait and the cost, for a check that code does exactly.
- **Falling back to another model when one refuses.** Rejected: a question a model will not answer is one for an adult.

## Consequences

- A new dependency, the official Go SDK, and a secret on the server: the API key, in a file only the service can read.
- The first text she writes freely is now stored, for 30 days, on our server, and processed by a company outside the family. The API workspace is in the United States, so the questions leave the European Union. Her parents are told both.
- Replies are text only. They are always new, so the recorded voice ([ADR-028](028-recorded-voice.md)) cannot read them.
