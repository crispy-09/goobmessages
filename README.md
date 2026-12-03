# GoobMessages

An SMS/RCS client for Google Messages (it speaks the Messages-for-web protocol), styled like a native messages app, on macOS, Windows and Linux.

**Status: working today as two apps in one repo**; nothing has moved here yet. It is the closest of the apps to the ecosystem's shape, which is why it comes last.

## What exists

`the legacy Goob Message checkout`:

- The **Mac app**: Swift and SwiftUI, with the protocol ported to Swift from mautrix `libgm` (`Sources/GMessagesMac/Protocol`, `Model`, `UI`). `AGENTS.md` documents it, including the protocol gotchas.
- **Goob Messages for Linux and Windows** in `desktop/`: Wails v2 (Go) importing `libgm` directly, with a Svelte 5 frontend. Its own `README.md`.
- GoobLink integration (call button, "take photo with phone", Send Later, Block) on branch `phone-integration`.

The repo's `origin` is public (AGPL-3.0, as a derivative of `libgm`); the integration branch is pushed only to the private remote.

## What changes

- **One app, three systems:** the Mac version moves onto the UI and Go core the Linux/Windows client already uses, so there is one codebase and protocol fixes arrive by bumping one dependency.
- **GoobKit:** the desktop frontend is GoobKit's starting material; once GoobKit exists, GoobMessages adopts it back.
- **Feature parity:** what only the Mac app has (the GoobLink integration, Send Later, Block, and whatever else differs) is brought to the shared version before the Swift app is retired.

## First milestone

1. List the differences between the Mac app and the desktop client, feature by feature.
2. Build the desktop client for macOS and use it beside the Swift app.
3. Close the gaps in the order the user misses them.
4. Adopt GoobKit's components.
5. Retire the Swift app only when the user says the shared one has replaced it.

## Open questions

- **Is the Swift Mac app really retired?** It is native, polished and has features the other lacks; "one look everywhere" says yes, but it is the user's call when.
- **GoobLink integration off the Mac** depends on GoobLink's local channel working there (see GoobLink's questions).
- **Name:** the Mac app is "Goob Message", the other "Goob Messages", the folder "GoobMessages". Pick one.
- **Licence and visibility:** AGPL-3.0 and a public repo today; the integration work is private until the user considers it ready.
- **Bundle id:** `com.example.GMessagesMac` is a placeholder that other apps check against; changing it touches GoobLink and LyricsBar.
