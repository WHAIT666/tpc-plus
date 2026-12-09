# 2026-12-09 · M2 step 9: a friend to study with

## Why

After testing v0.4.0 on a phone, the verdict was blunt: the app was "dark e sem sal", dark and bland. TPC+ is for a girl in 5th grade, and the M2 goal is three sessions she does on her own. That only happens if she wants to open the app.

A first pass made it bright and colourful. It used a system emoji owl, emoji pictures and rounded cards. Reviewed against reference apps for children, it was "better, but not elite". Those apps share three things: **a character with a personality** and a pose for every moment, **a rounded typeface of their own**, and **depth**: soft gradients, frosted cards and buttons that look pressable. The references were examples to learn from, not to copy.

## Decisions (with the author)

| Question | Choice |
|---|---|
| Visual direction | **Mixed.** A soft pastel base (gradient, frosted cards), with bold outlined pieces for the characters and everything she touches. |
| Character | **She chooses a friend** and names it. |
| Typeface | **Nunito** (SIL OFL, bundled, licence in `android/licenses/`). |

## What was built

- **Four original friends drawn in code:** a fox, a panda, an axolotl and a penguin.
  - **One rig:** the species changes the ears, colour and markings; the mood changes the eyes, mouth and arms.
  - **Five moods:** happy (waves), thinking (hand on chin, a thought bubble), cheering (arms up, sparkles), encouraging (raised fist) and sleepy (offline).
  - **Swappable art:** screens ask only for (friend, mood), so an illustrator's art can replace the drawing later.
  - **Review before building:** the style was approved on a character sheet first.
- **"Escolhe um amigo":**
  - After pairing she picks a friend, reads its personality and names it.
  - Three suggested names mean she never needs the keyboard.
  - Devices already paired see the chooser once. Tapping the friend on the home screen changes it.
  - **The choice and the name stay on the tablet**: never sent to the server, never logged.
- **The friend everywhere:**
  - On the home screen it waves and greets her in a speech bubble; when offline it falls asleep.
  - In a session it asks the question, cheers a right answer (with confetti) and encourages a wrong one.
  - In the summary it celebrates under up to three stars.
- **The mixed style:**
  - A lavender, cream and mint gradient, with frosted white cards.
  - Chunky buttons with an outline, a soft gloss and a hard shadow, which sink when pressed.
  - Outlined keypad keys and choice options in four colours.
  - Pictures **drawn in code** instead of emoji, so they look the same on every tablet: a pie with a slice out, plus/minus tiles, a broken chocolate bar, stars, a present, and a calendar page with the days left.
- **Always light**, whatever the tablet's dark mode. One screenshot is rendered in night mode to prove it.

## How it was checked without an Android SDK

The author's PC has no Android SDK, so the design was reviewed through images rendered in CI:

- **`ScreenshotTest`** renders every screen on the JVM with demo data (Robolectric native graphics).
- **`FriendSheetTest`** renders the character sheet.
- **CI** uploads both, and each change was checked on the images before reaching a phone.

Images: [docs/media/m2-look](../media/m2-look/).

## Still to do

- See it on a real phone and tablet. It reaches devices as v0.7.0 through the in-app update.
- Show it to her once, as step 9's done criterion says, and write down which friend she picks and what she says.
