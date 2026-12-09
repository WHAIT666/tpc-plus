# ADR-014: Native Kotlin + Jetpack Compose

**Status:** Accepted · 2026-11-20

## Context

The client runs on one Android tablet (Xiaomi Redmi Pad 2 Pro). The author's goal includes market signal.

## Decision

A native Android app in Kotlin with Jetpack Compose, UDF (ViewModel + StateFlow), Hilt, Room, Retrofit, ML Kit.

## Alternatives considered

- **Expo / React Native** — reuses React skills, but native Android has a larger job pool in the target market and direct ML Kit access.

## Consequences

A new language to learn. M1 is backend-only, so Kotlin arrives in M2 on a working engine.

## Amendment · 2026-12-09

Hilt is deferred. In M2 the app has a handful of screens and two long-lived objects (the API client and the token store), so they are built by hand in one `AppContainer` and passed to ViewModels through `viewModel { … }` initializers. This avoids an annotation processor and a plugin that must keep up with AGP 9 for no real gain yet. Hilt comes in when the object graph grows (M3: Room, repositories, sync); moving is mechanical because nothing reaches for the container except the root composable.

The client models are hand-written and checked field by field against `api/openapi.yaml` by a unit test, the fallback [ADR-017](017-openapi-contract.md) allows.
