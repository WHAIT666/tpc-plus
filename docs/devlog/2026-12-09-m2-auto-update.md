# 2026-12-09 · M2 step 10: signed releases and the in-app update

## Why

The author moves abroad in January 2027 and will no longer be able to reach her tablet. Until now every new version meant downloading a debug APK from a CI run and installing it by hand. From this step on, tagging a version is enough, and the app offers the update itself ([ADR-023](../adr/023-sideloaded-apk-with-in-app-update.md)).

## What was built

- **Server.**
  - `internal/release` keeps the newest release (version code, name, HTTPS URL, SHA-256) in `release.json`.
  - It refuses a release that is invalid or older than the current one, writes atomically, and reloads when the file changes.
  - `admin release set|show` manages it.
  - `GET /v1/app/latest` serves it, or answers 404 while nothing has been published.
- **Signing.** A release key (RSA 4096, PKCS12, 30 years) is kept in `private/` and in two CI secrets, never in git. Debug builds keep the committed debug key.
- **The release workflow** runs on `vX.Y.Z` tags.
  - Tag → version code `X*10000 + Y*100 + Z`.
  - Only tags on `main`.
  - It runs the tests, then builds and signs the APK.
  - It refuses an APK carrying any other certificate.
  - It publishes the GitHub Release and re-downloads the APK to check the hash.
  - It calls `admin release set` over SSH. A run that fails halfway can be re-run.
- **The app (release builds only).**
  - It checks once paired and each time it comes back to the foreground.
  - When a newer version exists, a card on the home screen says *Há uma versão nova do TPC+!*.
  - **Atualizar** downloads over HTTPS, hashing while it writes, and deletes a mismatched file.
  - It then commits a `PackageInstaller` session. Android asks for confirmation, and the first time for the "install unknown apps" permission.
- **CI on every PR** now also builds the unsigned release, so the release configuration is checked before a tag needs it.

## Decisions worth noting

- **Secrets in a public repository.** GitHub Actions secrets are encrypted, masked in logs, and never given to workflows from forks. Nothing secret is tracked or in the history. The release certificate's fingerprint is public, because it is inside every APK.
- **Two checks on what gets installed.** The SHA-256 from our server stops a truncated or swapped download. Android's own rule (an update must carry the same signing key) stops anything not built by our CI.
- **Debug builds never update.** CI debug APKs keep their committed key for quick tests. Only release builds talk to `/v1/app/latest`.

## Verified on a real phone (2026-12-09)

1. **The switch from debug.** The debug build was uninstalled, because it has a different key. v0.6.0 was installed by hand from the GitHub Release and paired again with a new code. The old device entry was revoked.
2. **The first automatic update.** Tagging v0.6.1 ran the whole workflow in about 5 minutes. The server then announced version code 601.
3. **On the phone:**
   - The app showed the update card.
   - It downloaded and verified the APK.
   - Android asked once to allow installs from TPC+, then confirmed the update.
   - The app reopened on 0.6.1, still paired.

No cable and no manual download were needed.

## Still to do

- Her tablet gets the release only after the parents' written consent is on file ([M2 spec](../m2-spec.md)). It then needs the same one-time manual install.
