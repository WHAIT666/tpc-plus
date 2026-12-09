# ADR-023: Sideloaded APK with in-app update

**Status:** Accepted · 2026-11-20

## Context

The app has one user, on one tablet. After January 2027 the author cannot reach the tablet in person, so installing an update must not need a cable or a computer.

## Decision

- Release APKs are signed in CI from a version tag and published on **GitHub Releases**. The signing key is kept offline by the author and as a CI secret, never in the repository.
- On start, the app asks `GET /v1/app/latest`. When a newer version exists it offers an update, downloads the APK, checks its SHA-256 and hands it to the system installer.
- The parents allow "install unknown apps" for TPC+ once; after that each update is two taps.
- The full update path is tested on her tablet before January 2027.

## Implementation (M2 step 10, 2026-12-09)

- **Signing.** A 4096-bit RSA key in a PKCS12 keystore, valid for 30 years, with certificate SHA-256 `72:95:70:92:…:59:2E:81`.
  - CI gets the key from two secrets. Secrets in a public repository stay private: workflows from forks never receive them.
  - The workflow refuses an APK signed by any other certificate.
  - Debug builds keep the committed debug key and never update themselves (`BuildConfig.UPDATES_ENABLED`).
- **Versions.** The tag `vX.Y.Z` becomes version code `X*10000 + Y*100 + Z`, so tags order the same way Android compares versions.
- **Publishing.** `.github/workflows/release.yml` runs on tags.
  - It accepts only tags on `main`.
  - It runs the tests, builds and signs, and publishes the GitHub Release.
  - It re-downloads the APK to check the hash.
  - It calls `admin release set` over SSH. The server keeps the release in `release.json` and serves it without a restart.
- **The app.**
  - `UpdateViewModel` checks once the device is paired and again each time the app comes to the foreground. A failed check is silent.
  - `ApkDownloader` accepts only HTTPS, hashes while it writes, and deletes a mismatched file.
  - `PackageInstallerApkInstaller` commits a `PackageInstaller` session. Android shows its own confirmation, and the first time it also shows the "install unknown apps" switch. On Android 12+ (`UPDATE_PACKAGES_WITHOUT_USER_ACTION`), once TPC+ installed itself, later updates skip the confirmation.
  - The offer is a card on the home screen, never during a session.
- **The switch from debug.** The first release build needs a manual install. Android refuses to replace an app signed with a different key, so the debug build is uninstalled first and the device pairs again once.

## Alternatives considered

- **Google Play internal testing** — automatic updates, but a one-time fee, account verification and review delays for a single user. It is the fallback if sideloading becomes harder (Google is rolling out developer verification for sideloaded apps).
- **Update by cable** — impossible after the move.

## Consequences

The release APK is public, so it must contain no secrets: the device token comes from pairing ([ADR-021](021-early-eu-hosting-and-device-pairing.md)). The update check is one more endpoint, and the installer flow needs a permission and a test on the real tablet.
