# AGENTS.md — /mobile

Read the root `AGENTS.md` first. This folder is for the native **iOS** app, if the app has one. It is empty in the template on purpose. Neither existing app has shipped an iOS client yet; build one with the same conventions as the macOS app (`desktop/AGENTS.md`, and Penny-Pincher's `mac/AGENTS.md`), plus the phone-specific rules below.

Until then, the web app is the phone app: test it on a real phone with `scripts/web.sh --lan` (`docs/lan-testing.md`).

<!-- TODO(new-app): delete this folder if the app has no iOS app; otherwise fill
     in the target, minimum iOS, and the screens (and which are phone-first). -->

## Stack

- SwiftUI, **Swift 6** language mode, async/await, Observation. Minimum iOS: the current major version.
- **Project: Tuist** (`Project.swift`, Tuist pinned in `.mise.toml`); the generated Xcode project and `Derived/` are git-ignored.
- **API client: `swift-openapi-generator`'s build plugin** on a symlink to `/api/openapi.yaml`, wrapped in one `APIClient` with auth and error middleware. Parsing that both clients need (shorthand, imports) stays in the API, so iOS and web share one implementation.
- **Config:** `Config/App.xcconfig` (committed) includes the git-ignored `Config/Local.xcconfig` with the server URL and `DEVELOPMENT_TEAM`. The server must be `https`.

## Phone rules

- Touch targets at least 44 pt; one-handed use for the main flow; numeric keyboards for numbers.
- Never lose user input to a failed request: keep it on screen with an error and a Retry.
- Support Dynamic Type and VoiceOver on every screen; check light and dark.
- The session token lives only in the Keychain. Never log user data, passwords or tokens.

## Testing against a local server

A simulator reaches the Mac's API at `http://localhost:8080` (run `scripts/web.sh` or `make -C backend run`). A **real device** needs HTTPS: run `scripts/web.sh --lan`, trust Caddy's local root certificate on the device (`docs/lan-testing.md`), and set the server URL in `Config/Local.xcconfig` to `https:/$()/<your-mac>.local:8443`.

## Architecture and quality

Same as `desktop/AGENTS.md`: Services / Models / Shared / Screens, `@MainActor @Observable` view models, layout-only views, one view per file, string catalogs, `#Preview` per state, Swift Testing.
