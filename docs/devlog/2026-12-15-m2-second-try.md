# 2026-12-15 · Until she gets it

## Why

Three requests from the author:

- After a mistake, she should be able to keep going.
- Subtracting fractions needs a better explanation than adding them.
- Explain by voice, step by step, and never give the answer.

The attempt log pointed at one pattern: subtracting the denominators as well as the numerators. What is missing then is not the method, only the idea that subtraction starts the same way as addition.

## The change ([ADR-026](../adr/026-keep-trying-never-the-answer.md))

- **The exercise stays until she solves it or skips it.** The answer is never shown.
- **Each miss explains in another way:** first the mistake and how to start, then everything but the last operation, then a similar exercise solved, a new one each time.
- **The clue names the mistake when it is a known one:** "Subtraíste também os denominadores. O denominador só diz o tamanho dos pedaços: esse não se subtrai."
- **The clue says what happens to both fractions:** "O 5/8 fica como está. Muda só o 1/4 para ter 8 em baixo, e depois subtrai só os numeradores." The first version only named the one to change and left the other unexplained.
- **Subtractions are drawn** as bars.
- **"Ouvir a explicação"** reads it aloud with the tablet's own voice.
- **"Quadro"** opens a board to work things out on.

| 1st miss | 2nd miss | 3rd miss on |
|---|---|---|
| ![The clue names the mistake and draws both fractions](../media/m2-keep-trying/clue-subtraction.png) | ![The guide leaves only the last operation](../media/m2-keep-trying/clue-guide.png) | ![A similar exercise, solved](../media/m2-keep-trying/clue-example.png) |

The first version showed the answer after the second miss. It never left the branch.

## Compatibility

Merging deploys the server before the tablet has the new app. The app therefore announces that she can keep trying by sending `attempt`. Without it, every existing API test passes unchanged. The one thing the old app gains is the explanation of a known mistake, in a field it already shows.

## Tests

- **Never the answer:** clues, guides and examples are checked over 10,000 seeds per level, and the API over eight misses in a row, each with a different explanation.
- **Mistakes:** none of them is ever the right answer.
- **API:** repeated and concurrent requests use up no try; later tries unlock nothing.
- **Log:** a log from before this change, continued by later tries and read back.
- **App:** many tries, skipping, losing the connection, the tried options, reading aloud, the board, and maths turned into words.

## Next

- Watch the "LATER" column, and whether subtractions start coming out right.
- Decide, with her parents, whether she can ask her own questions to a language model.
