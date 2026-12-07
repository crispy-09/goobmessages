# Notices & attribution

## Upstream work
GoobMessages talks to Google Messages through **[`libgm`](https://github.com/mautrix/gmessages)**, the Go package
of *mautrix-gmessages* (`go.mau.fi/mautrix-gmessages`, © Tulir Asokan and contributors, licensed
**AGPL-3.0-or-later**), used as a Go module dependency. libgm implements the pairing, request signing and
encryption, long polling and the protocol buffers of Google's Messages for web; GoobMessages builds on it.

GoobMessages is also derived from the author's earlier client, **Goob Message** (AGPL-3.0): its Wails v2 desktop
client is where the Go code for the protocol glue, media, message cache and link previews here comes from, and its
Swift app is a Swift port of libgm.

Because this is a derivative work of AGPL-3.0 code, **this repository is licensed under the GNU AGPL v3** (see
`LICENSE`). The upstream "special exceptions" in mautrix-gmessages' `LICENSE.exceptions` apply only to the parties
named there and do not extend to this project.

**What is covered.** Every file in this repository is under the AGPL v3, whatever its origin, so no file needs a
header of its own. That includes the Go files that started from Goob Message's desktop client (`app.go`,
`cachekey.go`, `helpers.go`, `linkpreviews.go`, `logfile.go`, `media.go`, `msgcache.go`, `notifier.go`,
`version.go`, the `signin*` files including the Linux C helper, and `internal/linkpreview`, `internal/model`,
`internal/msgcache`, `internal/storage`, `internal/urlsafe`) and the places that follow mautrix-gmessages' bridge
code rather than only calling libgm: the list of cookies the sign-in needs (`signin.go`), the fallback from an
attachment to its thumbnail and inline data (`internal/model/vm.go`) and sending replies only in RCS chats
(`app.go`). libgm itself is not copied here; it is a Go module dependency, fetched at build time.

Also used, among the dependencies listed in `go.mod` and `frontend/package.json`:
[`go.mau.fi/util`](https://github.com/mautrix/go-util) (MPL-2.0), [Wails](https://github.com/wailsapp/wails) (MIT)
and [Svelte](https://github.com/sveltejs/svelte) (MIT). Every direct dependency and its licence is listed in
`THIRD_PARTY.md`.

## What the licence asks of you

- **Using it yourself** (building it and running it on your own computers) asks nothing of you.
- **Giving a build to anyone else** (a binary, an app bundle, a package) means conveying it under the AGPL v3: the
  people who get it must also get, or be offered, the complete corresponding source for that exact build. That is
  this repository at the commit it was built from with your changes, GoobKit at its commit (MIT, needed to
  build), the build scripts, and the source of the Go modules and npm packages compiled into it (pinned by
  `go.sum` and `frontend/package-lock.json`; `go mod vendor` is a simple way to include the Go ones), with the
  AGPL v3 text. Offering it from a public place, such as a repository at that exact commit, kept available for
  as long as you offer the build, is the usual way. This project itself distributes no builds: install and update are from source.
- **Section 13 (use over a network)** applies to a modified version that users interact with remotely over a
  network. GoobMessages is a desktop app that its user runs on their own computer, so running it, modified or
  not, doesn't trigger it. It would apply if you changed it and let other people use it through a network
  service (for example a Wails server-mode build serving its window to others): you would then have to offer
  those users the source of your modified version.

## The API key
libgm carries the **public key embedded in Google's own Messages-for-web JavaScript client**. It identifies the web
client, is not a secret, and is not tied to any person or account. This repository holds no key of its own.

## Trademarks / affiliation
"Google Messages", "Android", "iMessage" and "Messages" are trademarks of their respective owners. This is an
unofficial, independent project, not affiliated with or endorsed by Google or Apple. It talks to Google Messages
through an unofficial, reverse-engineered protocol (libgm) that Google may change or restrict at any time, so it
may stop working, and using it may conflict with Google's terms of service. Use it only with your own account.
