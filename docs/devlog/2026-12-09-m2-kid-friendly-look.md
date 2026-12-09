# 2026-12-09 · M2 step 9: a look made for a 10-year-old

## Why

After testing v0.4.0 on a phone, the verdict was blunt: the app was "dark e sem sal", dark and bland. TPC+ is for a girl in 5th grade, and the M2 goal is three sessions she does on her own. That only happens if she wants to open the app. M0 already said the app must not look like a worksheet.

## What changed

- **Always light.** The app ignores the tablet's dark mode. The background is cream, text is a deep plum instead of black, and the status bar icons are always dark. A screenshot test renders the home screen with the system in dark mode to prove it stays the same.
- **Home.**
  - A grape-to-bubblegum banner with Mocho the owl and "Vamos praticar um bocadinho?".
  - Every topic has its own colour and picture: pizza for equivalent fractions, an abacus for adding and subtracting, chocolate for a fraction of a quantity.
  - Levels are big, round, coloured buttons with a number and a play sign.
  - An upcoming test gets a sunshine card with a coral "Revisão para o teste" button.
  - The update offer looks like a present.
- **Sessions.**
  - The question sits on a white card.
  - The keypad is colourful: lilac digits, a sky-blue fraction key, a coral delete key and a big green OK.
  - Each choice option has its own colour, like a quiz game.
  - Feedback comes with a picture (🎉, 💡 or 💪) and a coloured border.
  - **Confetti** falls on every right answer.
  - The summary shows the owl, up to three stars popping in one by one, and confetti for a good score.
- **Pairing.** The owl greets her above a white card holding the code field.

## How it was checked without an Android SDK

The author's PC has no Android SDK, so `ScreenshotTest` renders every screen on the JVM with demo data (Robolectric native graphics), and CI uploads the PNGs. Every design change was reviewed on those images before reaching a phone. Some animations are frozen mid-flight for the pictures, for example the confetti.

Images: [docs/media/m2-look](../media/m2-look/).

## Still to do

- See it on a real phone and tablet. It reaches devices as v0.7.0 through the in-app update.
- Show it to her once, as step 9's done criterion says, and write down what she says.
