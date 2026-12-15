# 2026-12-15 · Try again, with a clue

## Why

Two requests from home on the same day:

- After a mistake, she should be able to keep going until she gets it.
- She can add fractions but not subtract them. Could the app explain it?

The attempt log explained the second one. Her additions were right, common denominator included. In subtractions she subtracted the denominators as well. She was not missing the method, only the idea that subtraction starts the same way as addition.

## The change ([ADR-026](../adr/026-second-try-with-a-clue.md))

- **A first miss gives a clue and the keypad back.** No answer, no steps. The second miss shows both.
- **The clue names the mistake when it is a known one:** "Subtraíste também os denominadores. O denominador só diz o tamanho dos pedaços: esse não se subtrai."
- **The clue says what happens to both fractions:** "O 5/8 fica como está. Muda só o 1/4 para ter 8 em baixo, e depois subtrai só os numeradores." The first version only named the one to change, and "what do I do with the other one?" turned out to be the question she asks.
- **Subtractions are drawn.** First the two fractions as bars of the same length, then, with the solution, the parts taken away.
- **A multiple choice switches off the option already tried.**
- **Progress counts first tries.** The summary also shows the second ones: "Mais 2 à segunda tentativa. Não desististe!"

## Compatibility

Merging deploys the server before the tablet has the new app. The app therefore announces second tries by sending `attempt`. Without it, every existing API test passes unchanged. The one thing the old app gains is the explanation of a known mistake, in a field it already shows.

## Tests

- **Clues:** 90,000 generated exercises, none with a number that is not in the prompt.
- **Mistakes:** none of them is ever the right answer.
- **Bars:** recomputed from the prompt; the parts left equal the answer.
- **API:** the first miss never contains the answer; repeated and concurrent requests use up no try; second tries unlock nothing.
- **Log:** a log from before this change, continued by a second try and read back.
- **App:** the second try, its own clock for "Com calma!", losing the connection on either try, the tried option, the summary.

## Next

Watch the "ON 2ND TRY" column, and whether subtractions start coming out right.
