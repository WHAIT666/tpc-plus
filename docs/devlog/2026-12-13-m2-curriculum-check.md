# 2026-12-13 · Only what the 5th grade teaches

## Why

The app has to practise what she learns at school, not what a programmer thinks a 5th grader should know. So every level was checked against the official DGE documents ([curriculum alignment](../curriculum-alignment.md)) and against the index of her textbook (the photo stays private).

## What the check found

- The book follows the 5th-grade *Aprendizagens Essenciais* in the same order. The app covers sections 2–4 of the fractions chapter.
- **Adding and subtracting, level 3** used unrelated denominators (`2/3 − 1/4`). In the 5th grade, one denominator is always a multiple of the other; reducing to a common denominator is 6th-grade content.
- **Equivalent fractions, level 2** asked for the "fração irredutível". Simplifying is 5th grade, but the word belongs to the 6th.

## The change

- **Level 3** is now three terms over a chain of denominators, like `1 + 1/5 + 1/10`, an example from the AE itself.
  - A whole number may come first.
  - Every partial result is positive.
  - An unsimplified answer counts.
  - The worked steps rewrite everything over the largest denominator, then add the numerators.
- **Level 2** says "Simplifica 18/24 o mais que conseguires". When she stops too early, the feedback says "ainda dá para simplificar mais".
- **Retired references.** Both skills move to generator version 2, so a session open during the deploy starts again; her unlocked levels stay.

## Tests

- A new property test reads every level 3 prompt back and checks every rule over 10,000 seeds:
  - every pair of denominators has one that is a multiple of the other;
  - the denominators form one of the chains, and every chain appears;
  - fractions are proper and irreducible, and a whole number of 1 or 2 comes only first;
  - partial results are positive, and the answer matches an independent int64 oracle;
  - the unsimplified result is graded correct.
- The golden files are regenerated. Retired version 1 references are rejected.

## Next

- A letter to her class director is drafted, to ask for the yearly plan and each test's topics, so the app follows the class and not only the national minimum.
- Chapter 1 of the book (multiples and divisors, primes, powers) is the next maths skill.
