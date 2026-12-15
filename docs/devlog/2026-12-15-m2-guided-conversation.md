# 2026-12-15 · One small question at a time

## Why

The written guide after the second miss was a list to read. A conversation makes her do each step, and shows which one she is stuck on.

## The change ([ADR-027](../adr/027-guided-conversation.md))

For 5/8 − 1/4, after two misses:

1. "Vamos mudar só o 1/4, para ter 8 em baixo. Por que número multiplicas o 4 para dar 8?"
2. "Agora faz o mesmo em cima. Quanto é 1 × 2?"
3. "Agora os pedaços são todos do mesmo tamanho. Tens 5 pedaços e tiras 2. Com quantos ficas?"
4. "Esse número vai para cima. E em baixo, que número fica?"

A wrong answer gets another way to look at that step only. Her answers stay on screen, and at the end she writes the result from them.

There is no language model. The questions come from the same generators as the exercises, so the maths is always right and costs nothing to run.

## Tests

- **Every conversation leads to the right answer**, for 80,000 generated exercises.
- **No explanation brings in a new number**, so none can contain the answer.
- **API:** a full conversation with two misses on every question, and what it refuses.
- **App:** opening, leaving and finishing it, and losing the connection in the middle.

## Next

The tablet's own voice sounds like a machine. The conversations use about 1,900 different sentences, few enough to record once with a natural voice.
