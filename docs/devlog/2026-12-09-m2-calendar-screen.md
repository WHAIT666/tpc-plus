# 2026-12-09 · Her first feature request: the whole test calendar

## What happened

The same day v0.7.1 reached her tablet, she asked to see the calendar with all of her tests. Until then the app showed only the tests in the next 7 days ([ADR-024](../adr/024-test-calendar-drives-practice.md)). The first feature request came from the real user on day one, so it went straight into the backlog and was built the same day.

## What was built

- **Server:** `GET /v1/tests` lists every test from today on.
  - It reuses the review rule, through `calendar.Ahead`.
  - The 7-day list now filters the same function, so both lists always agree.
  - It is tested for the whole term, past tests left out, and no calendar meaning an empty list.
- **App:**
  - A "Calendário de testes" button on the home screen.
  - A calendar screen grouped by month. Her friend presents it: "Os teus testes — Tens N testes marcados."
  - Each test has a date tile in the subject's colour (blue for maths, green for HGP), a countdown, and the review button in the last 3 days.
  - From the calendar she can start a review, and leaving the session brings her back to the calendar.
- **Tests:** grouping by month and dates, loading, offline retry, a revoked device, the countdown and month headers on screen, and review only in the last days. Screenshot: [calendar.png](../media/m2-look/calendar.png).
