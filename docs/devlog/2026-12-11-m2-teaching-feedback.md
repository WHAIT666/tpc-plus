# 2026-12-11 · A mistake teaches the method

## What the field data showed

Two days after the app reached her tablet, the practice report had a clear pattern:

- **Sessions started, none finished.** She went straight to the hardest level, the word problems, and left after one or two wrong answers.
- **The feedback did not explain.** It said "Ainda não. A resposta certa é 24." Once, the answer she typed for the next exercise was the previous exercise's answer, copied from that message: it gave the result but not the way to reach it.

Her answers stay on the server and are not quoted here. Only the pattern drives the change.

## What changed

- **Every generator writes its own worked solution** (`Exercise.Steps`), using the exercise's numbers and ending with the answer:

  | Skill | Steps |
  |---|---|
  | Fraction of a quantity | Divide by the denominator, multiply by the numerator, and subtract when the question asks what is left. Example: 40 ÷ 5 = 8 → 8 × 3 = 24. |
  | Add and subtract | Find a common denominator (the larger one, or the least common multiple), convert each fraction, combine the numerators, simplify. |
  | Equivalent fractions | The same factor on both terms. For simplifying, divide both terms by the common factor. |

- **Feedback sends the steps after a wrong or almost-right answer only.** A right answer stays short. Invalid input never gets them, so typing nonsense still cannot reveal the answer.
- **The app shows a "Como se faz" card** under the verdict, with numbered steps on white like a worked example. The friend's face stays encouraging. The terminal CLI prints the same steps.
- **The exercises themselves did not change.** The golden files differ only by the new `steps` field, checked by comparing old and new without it. No generator version bump was needed.

## How it is tested

- **All levels, 1,000 seeds each:** 2 to 5 steps, no formatting mistakes, no step longer than 110 characters, and the last step ends with the right answer. The check is for the whole number, so 124 cannot pass as 24.
- **One exact case:** the method written out in full for one fraction-of-a-quantity word problem.
- **Feedback:** steps after a wrong or not-simplified answer, none after a right answer or invalid input.
- **API:** a wrong answer carries the steps.
- **App:** the card shows the steps.

## Next

- Watch whether sessions now get finished.
- If she still starts at the hardest level, guide her to level 1 first: proposal B in the backlog.
