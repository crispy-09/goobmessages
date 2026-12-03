# GoobMessages

An SMS/RCS client for Google Messages (it speaks the Messages-for-web protocol), styled like a native messages app, on macOS, Windows and Linux.

**Status: working today as two apps in one repo**; nothing has moved here yet. The Swift Mac app is retired, and the Linux/Windows client is already the ecosystem's shape, which is why this comes last.

## What exists

`the legacy Goob Message checkout`:

- The **Mac app**: Swift and SwiftUI, with the protocol ported to Swift from mautrix `libgm` (`Sources/GMessagesMac/Protocol`, `Model`, `UI`). `AGENTS.md` documents it, including the protocol gotchas.
- **Goob Messages for Linux and Windows** in `desktop/`: Wails v2 (Go) importing `libgm` directly, with a Svelte 5 frontend. Its own `README.md`.
- GoobLink integration (call button, "take photo with phone", Send Later, Block) on branch `phone-integration`.

The repo's `origin` is public (AGPL-3.0, as a derivative of `libgm`); the integration branch is pushed only to the private remote.

## What changes

- **The Swift Mac app is retired.** No further work goes into it (the user may pick it up again one day if they want a native app). It stays installed and working until the shared client replaces it.
- **One app, three systems:** GoobMessages is the Wails client in `desktop/`, built for macOS as well as Linux and Windows, so there is one codebase and protocol fixes arrive by bumping one dependency.
- **GoobKit:** the desktop frontend is GoobKit's starting material; once GoobKit exists, GoobMessages adopts it back.
- **What only the Swift app had** (the GoobLink integration: call button and "take photo with phone"; Send Later; Block) is not automatically carried over. Each is a choice for the user when GoobMessages' turn comes.

## First milestone

1. Build the desktop client for macOS and run it beside the Swift app.
2. List what the user misses from the Swift app, and add those in that order.
3. Adopt GoobKit's components.
4. Replace `/Applications/Goob Message.app` with the shared client when the user says so.

## Open questions

- **Which Swift-only features come across** (see above), and whether the GoobLink integration does: it depends on GoobLink's local channel working with a non-Swift app (see GoobLink's questions).
- **Name:** the Mac app is "Goob Message", the other "Goob Messages", the folder "GoobMessages". Pick one.
- **Licence and visibility:** AGPL-3.0 and a public repo today.
- **Bundle id:** `com.example.GMessagesMac` is a placeholder that other apps check against; the shared client needs one of its own.
- **Where the code lives:** `desktop/` inside the existing repo, or moved into this folder's repository.
