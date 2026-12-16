# 2026-12-16 · Her own questions

## Why

Rules answer the question the app expects. They cannot answer the one she has.

## The change ([ADR-029](../adr/029-her-own-questions.md))

- **"Tenho uma dúvida"** opens a box next to the exercise. She types, or dictates with the keyboard's microphone, and gets at most three short sentences that end in a small question.
- **The server stands between her and the model.** It takes out personal data, checks the reply for the answer, and keeps the month under $5.
- **Off until an adult turns it on.** Without a key, a budget or an agreement, the button is not there.

## What I learned

The hard part is not calling the model. It is knowing whether "três" in a reply is the answer, a number from the exercise, or the article in "um número". The first filter let 420 of 3,000 simplifying exercises through, because 18/24 in the question has the same value as 3/4 in the answer. A test over every skill and level found it.

## Tests

- **The filter:** "a resposta é …" is caught for 3,000 exercises of every level, unless the answer is already in the exercise, and none of the app's own clues are held back.
- **The limit:** a hundred questions in a row stop before the month passes it.
- **A model that leaks twice, refuses, fails or stops half way.** None of these reaches her as it is.
- **Nothing in what is sent says who is asking.**
- **App:** asking, a reply that comes after she moved on, and a failure that keeps what she wrote.

Not tested here: how good the explanations are. That needs real replies, read by a person.
