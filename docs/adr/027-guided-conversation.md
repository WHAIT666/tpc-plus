# ADR-027: Explanations as a conversation, without a language model

**Status:** Accepted · 2026-12-15 · Extends [ADR-026](026-keep-trying-never-the-answer.md)

## Context

After the second miss, the app showed everything but the last operation as written steps. Reading four steps is passive, and a child who is stuck on one of them cannot say which.

What teaches better is one small question at a time, answered by her. A language model can do that, and two were considered:

- **Gemini API.** Its [terms](https://aistudio.google.com/docs/terms) (checked 2026-12-15) forbid apps that people under 18 are likely to use, on the paid tier too, and allow only the paid tier for apps used in the European Economic Area.
- **Claude API.** It allows products for minors, with safeguards. It would tie the app to one person's subscription credits, and send a child's words to a third party.

A model can also give the answer away or get the maths wrong, and neither can be ruled out by a test.

## Decision

- **Generators write a conversation** (`Exercise.Talk`): two to seven small questions, each answered with a whole number. The answers lead to the answer of the exercise: the last one is it, or the last two are its numerator and denominator. Multiple choice has none.
- **The server checks each answer** (`POST /v1/sessions/{id}/steps`). A right one brings the next question. A wrong one brings another way to look at the same question.
- **It opens by itself on the second miss**, and she can ask for it after any other. "Já sei a resposta" goes back to the exercise at any time.
- **Her solved steps stay on screen**, so at the end she writes the answer from her own work.
- **It counts for nothing.** Only answers to the exercise itself are graded. Steps are logged, to see where she gets stuck.
- **Questions are kept as separate sentences.** Many exercises share them: about 1,900 different sentences cover every exercise the app can generate. That is few enough to record once with a natural voice, which the app could then play without depending on a service.

## How it is checked

For 10,000 seeds per level:

- Following the conversation ends in the right answer, fully simplified where the exercise asks for it.
- No explanation of a step brings in a number that is not in the question.

## Alternatives considered

- **A language model**, for the reasons above. She cannot ask her own questions; an adult next to her can answer those.
- **Check the steps in the app.** Rejected: every small answer, and so the answer of the exercise, would be in the reply to a miss.
- **Grade the steps.** Rejected: help that costs points is help she will avoid.

## Consequences

- Each new skill needs a conversation, and its answers must be whole numbers.
- Each step needs the network, like any answer.
- The log has a new event type, `step`. Reports ignore it for now.
