# AGENTS.md — /desktop

Read the root `AGENTS.md` first. This folder is for the native **macOS** app, if the app has one. It is empty in the template on purpose: project files would go stale before anyone uses them. These are the conventions to build it with, taken from Penny-Pincher's `mac/` (read its `mac/AGENTS.md` for the full version and working code to copy).

<!-- TODO(new-app): delete this folder if the app has no Mac app; otherwise
     replace "Planned" below with the real target, minimum macOS and screens. -->

## Stack

- SwiftUI, **Swift 6** language mode (complete strict concurrency checking), async/await, Observation (`@Observable`).
- **Minimum macOS:** the current major version (Penny-Pincher: 26). Use current APIs directly; add `#available` only for newer ones.
- **Project: Tuist.** `Project.swift` defines the app and test targets, packages, build settings, Info.plist keys and entitlements. `tuist generate` creates the Xcode project; the generated `.xcodeproj`/`.xcworkspace` and `Derived/` are git-ignored. Pin the Tuist version in `.mise.toml`. Never edit the generated project; change `Project.swift` and regenerate.
- **API client: `swift-openapi-generator`'s build plugin**, run on every build from a symlink to `/api/openapi.yaml`. Nothing generated is committed, so the app can't drift from the spec. Wrap the generated `Client` in one `APIClient` with an auth middleware (bearer token) and an error middleware (4xx/5xx → `APIError` with the server's `code`). View models depend on small protocols, never on generated types.
- **Config:** `Config/App.xcconfig` (committed defaults, server `http://localhost:8080`) includes the git-ignored `Config/Local.xcconfig` (your server URL and `DEVELOPMENT_TEAM`); commit a `Config/Local.example.xcconfig`. Values reach the app through Info.plist keys and are checked at launch: the server must be `https`, except `localhost`. In xcconfig, `//` starts a comment, so URLs are written `https:/$()/host`.

## Rules

- Same units as the API: integers for money and quantities, `YYYY-MM-DD` for dates. Never `Double` for money.
- **Secrets:** the session token lives only in the Keychain, read and written in one file. Never keep a password after the call that used it. Never log user data, passwords or tokens.
- **Online-only** unless root §7 says otherwise: no local copy of user data; show an error and block edits when offline. UI preferences may use `@AppStorage`.

## Architecture

```
Sources/App/          the @main app, AppContainer (builds services and long-lived view models), menu commands
Sources/Services/     API, Auth, Session, … one folder each
Sources/Models/       types shared across screens and services
Sources/Shared/       helpers and components used by several screens
Sources/Screens/<Screen>/{Model,ViewModel,View/{Components,Extensions,Previews}}
```

- View models are `@MainActor @Observable` classes holding state, derived text and actions, injected through `init`, and unit-tested.
- Screen views are layout only; their actions live in a `View+Extension.swift` that forwards to the view model. One `View` struct per file.
- Every user-facing string is in `Localizable.xcstrings` with semantic keys.
- Every screen has `#Preview`s for each meaningful state, using preview-only fakes, all inside `#if DEBUG`.
- Tests use **Swift Testing** (`@Suite`, `@Test`, `#expect`); UI tests use XCUITest.

## Running it (once it exists)

```
cd desktop
mise install                                           # the pinned Tuist
cp Config/Local.example.xcconfig Config/Local.xcconfig # then fill it in
tuist generate                                         # creates and opens the workspace
```

Run the API locally with `scripts/web.sh` (or `make -C backend run`) and leave the server URL at `http://localhost:8080`.

## Quality

- Unit-test view models and formatting helpers. Check light and dark appearance and Full Keyboard Access; every control has an accessibility label.
- `tuist generate`, then `xcodebuild test` (or `tuist test`) before finishing.
