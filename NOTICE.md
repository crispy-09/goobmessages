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

Also used, among the dependencies listed in `go.mod` and `frontend/package.json`:
[`go.mau.fi/util`](https://github.com/mautrix/go-util) (MPL-2.0), [Wails](https://github.com/wailsapp/wails) (MIT)
and [Svelte](https://github.com/sveltejs/svelte) (MIT).

## The API key
libgm carries the **public key embedded in Google's own Messages-for-web JavaScript client**. It identifies the web
client, is not a secret, and is not tied to any person or account. This repository holds no key of its own.

## Trademarks / affiliation
"Google Messages", "Android", "iMessage" and "Messages" are trademarks of their respective owners. This is an
unofficial, independent project, not affiliated with or endorsed by Google or Apple. It talks to Google Messages
through an unofficial, reverse-engineered protocol (libgm) that Google may change or restrict at any time, so it
may stop working, and using it may conflict with Google's terms of service. Use it only with your own account.
