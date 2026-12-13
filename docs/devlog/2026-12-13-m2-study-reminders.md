# 2026-12-13 · Her friend reminds her before a test

## The request

"Relembrar que tem teste em breve, quando chegar a 1 semana do teste, se ainda não estudou, pelo menos 2 vezes por dia. 1 exercício não é estudo."

## What was built ([ADR-024 amendment](../adr/024-test-calendar-drives-practice.md))

- **Server:** `GET /v1/reminder` returns `remind: true` only when a test with exercises is 1 to 7 days away and the device has **no finished session today**. That count lives in the attempt log (`CompletedOn`) and uses her time zone. The test day itself gets no reminder.
- **App:**
  - At **17:30 and 19:30** an inexact Android alarm wakes a receiver that asks the server.
  - When the answer is yes, it posts a notification from her friend: "Faltam N dias para o teste de Matemática! Bambu está à tua espera. Vamos praticar um bocadinho?"
  - The alarm is set again after each check, after a reboot and after an app update.
  - Android 13+ asks once for permission to notify.
  - There are no Google services: only Android alarms.

## Tests

- **Server:**
  - no tests;
  - the test day;
  - a subject without exercises;
  - beyond 7 days;
  - one exercise does not count;
  - a finished session silences the reminder;
  - no calendar.
- **Attempt log:** a finished session is counted on her day, not the server's; yesterday at 23:30 does not count; one exercise does not count.
- **App:** the next slot (morning, between the two slots, after the last one), the notification text (tomorrow, N days, with and without a friend), the API path and the contract.

## Not verified yet

A real notification on her tablet. The first chance is the evening of a day with a maths test less than a week away.
