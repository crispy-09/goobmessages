# AGENTS.md: GoobMessages

A briefing for coding agents (and humans) working in this repository. `README.md` says what exists, how it was
checked and its quirks; `NOTICE.md` says where the code comes from. Read both before changing anything.

## What this is

GoobMessages is a desktop client for Google Messages (SMS and RCS) on macOS, Windows and Linux. It pairs with the
Google Messages app on an Android phone the way messages.google.com does; the phone stays the source of truth.
Go behind a Wails v3 shell, Svelte 5 UI on GoobKit. It talks to Google through **libgm** from mautrix-gmessages,
an unofficial, reverse-engineered protocol. It is one person's hobby project, part of a small suite of "Goob"
apps that share one look. Licence: **AGPL-3.0** (`LICENSE`, `NOTICE.md`); keep both files and keep `NOTICE.md`
accurate when code is brought in from elsewhere.

## GoobKit sits next to this folder

GoobKit (https://github.com/crispy-09/goobkit) must be checked out as `../GoobKit`, named exactly that (the case
matters on Linux): `go.mod` has a `replace` line to `../GoobKit/go/theme` and `frontend/package.json` points at
`../../GoobKit/ui`. Components, tokens and the window frame come from there. If GoobKit lacks something, add it
there (or note it in `docs/feedback.md`); don't build a stand-in here.

## Folder map

- `backend.go`: the `Backend` interface. `app.go` is the real backend (libgm), `mock.go` / `mockdata.go` /
  `mocksend.go` the fake one; `Messages` forwards to whichever was chosen. `mockgate_*.go` keep the mock out of
  release builds.
- `main.go` (wiring, feature gates), `settings.go` (the allow-list of what the window may store), `signin*.go`
  (the Google sign-in window per system), `session_*.go`, `media.go`, `msgcache.go`, `linkpreviews.go`,
  `scheduler.go` (Send Later), `notifier.go`, `tray.go`, `dock_*.go`, `heic*.go`, `gooblink.go`, `logfile.go`.
- `internal/storage` (session storage behind `storage.SessionStore`: the macOS keychain, an owner-only file
  elsewhere), `internal/keychain`, `internal/msgcache`, `internal/model` (view models, reactions),
  `internal/linkpreview`, `internal/urlsafe` (which addresses link previews may fetch).
- `frontend/src`: the window (`App.svelte`, `Panel.svelte` for the macOS menu bar panel, `panes/`,
  `components/`, `lib/` with its unit tests).
- `build/`: Wails assets and Taskfiles. `scripts/`: `install.sh`, `update.sh`, `sign-macos.sh`. `docs/`:
  `feedback.md`, `migration.md`, screenshots (mock data only).

## Build and test

Needs Go 1.26+, Node 20.19+ or 22.12+ with npm, the Wails CLI v3.1.0 and `../GoobKit`; on Linux GTK 3 and
WebKitGTK 4.1 development packages.

```
(cd ../GoobKit && npm ci)
(cd frontend && npm ci)
go test -tags goobdev ./...                      # also: (cd frontend && npm test)
go test -tags production -run Release .          # a release build never runs the mock
wails3 build DEV=true                            # Linux: add EXTRA_TAGS=gtk3,webkit2_41
GOOBMESSAGES_BACKEND=mock GOOBMESSAGES_NO_NOTIFY=1 bin/goobmessages
```

The mock backend runs the whole UI with about 5,000 made-up chats and no account; it uses its own settings
folder and a memory session and sends nothing anywhere. `GOOBMESSAGES_MOCK=login|banner|inactive`,
`GOOBMESSAGES_MOCK_CONVS=<n>`, `GOOBMESSAGES_MOCK_OPEN=<chat id>` and the others are listed in the README under
*Testing without an account*. Only a development build (or one built with the `mock` tag on purpose) honours
them. `GOOBMESSAGES_NO_NOTIFY=1` skips the notification permission prompt.

## Rules

- **Test only with the mock backend.** There is no test account. Never pair, read, display or log a real
  account's messages, contacts or session; never send a message, start a call, block or delete in real chats;
  never commit cookies, tokens or message content. Protocol code that can't be tested with the mock is reported
  as untested.
- **Never log a URL or request that carries a login**, and never log tokens, cookies or message bodies (the log
  file says so too).
- **What the page can make Go do is checked in Go**: the settings allow-list, link previews only for links in
  held messages and only to public https hosts (`internal/urlsafe`), dropped files only once each. Keep those
  checks when adding calls.
- **Settings rule**: backend `Prefs` for what Go consumes; the `Settings` service for window-only options and
  Go-side feature switches (read through gates set in `main.go`).
- **Every feature gets its own switch**, in the Settings pane it belongs to. Nothing that wouldn't ship (debug
  text, test hooks) stays in the UI.
- **Wails services**: `ServiceStartup(ctx, application.ServiceOptions) error` must match exactly or it is never
  called; the assertions in `backend.go` guard this.
- **Nothing of anyone's data in the repo**: no names, numbers, addresses, message content. Screenshots show mock
  data only. Commits use a noreply address.

## Window design (settled; don't reopen without the maintainer)

- One look on every system: no Liquid Glass, no separate native macOS look, no `backdrop-filter`, nothing that
  only works in WebKit on macOS (it must work in WebKitGTK and WebView2).
- **Frame and card**: one frame background holds the conversation list with no lines; the open conversation, the
  pairing screen and Settings sit in the rounded, outlined card beside it. This is GoobKit's framed `AppWindow`
  and its tokens: no local frame CSS or `:global` overrides of kit components.
- Message info, participants, photos and files are dialogs, not a side panel. A narrow window shows the list or
  the conversation, with Back.
- **Tokens only**: no hard-coded colours (the suite theme sets them; the accent comes from the desktop picture by
  default, so it must work in light and dark). Icons are one colour; the accent marks only what is selected or
  active.

## Signing (macOS)

`scripts/sign-macos.sh` signs a `wails3 package` build with the identity in `GOOBMESSAGES_SIGN_ID`. The Team ID
is read from the identity at signing time and never written into the repo. Don't add identities, Team IDs or
provisioning details to the repo.

## Documents and reporting

- **Edit documents in place.** The README says how things are now; no "later changes" paragraphs. Quirks and limits
  get written down where they belong.
- **Report honestly**: say what was tested, on which system and against what (mock or real), and what wasn't.
  Don't call something working that has only compiled. The real Google path and Windows are unverified.
