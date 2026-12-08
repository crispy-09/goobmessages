# GoobMessages

GoobMessages is a desktop client for Google Messages (SMS and RCS) on macOS, Windows and Linux: it pairs with the Google Messages app on your Android phone the way messages.google.com does, and shows your chats in a native-feeling window (Go behind a [Wails v3](https://v3.wails.io) shell, Svelte UI). The phone stays the source of truth. It is one person's project, part of a small suite of apps (GoobKit, GoobMusic, GoobLink), not a finished product.

**Unofficial.** GoobMessages talks to Google Messages through an **unofficial, reverse-engineered protocol**, using mautrix-gmessages' `libgm`. It is **not affiliated with or endorsed by Google**. Google can change that protocol at any time, so the app **may stop working**, and using it **may conflict with Google's terms of service**. Use it only with your own account. Licence AGPL-3.0; provenance in `NOTICE.md`. Reporting a security problem: `SECURITY.md`.

## Status

**Where it was tested:** macOS (packaged and signed, run against the built-in mock backend); Linux (Arch, Hyprland) built and only the pairing screen opened, with the mock. The real path (Google sign-in, pairing, sending and receiving) has not been verified in this codebase; **Windows has never been run** (it cross-compiles). Details under *What was checked*.

## Install

To install it with the other Goob apps in one go (it asks which apps you want, gets the build tools it needs, and cleans up after itself), run `curl -fsSL https://raw.githubusercontent.com/crispy-09/goobkit/master/scripts/setup.sh | sh`.

**The short way: one command that builds and installs, and updates when you run it again.**

```sh
curl -fsSL https://raw.githubusercontent.com/crispy-09/goobmessages/master/scripts/get.sh | sh
```

It keeps the source in `~/.local/share/goob/src` (GoobMessages and GoobKit side by side), builds, and installs as `scripts/install.sh` does. Run again, it fetches what is new and rebuilds only if something changed; options go after `sh -s --` (for example `| sh -s -- --system`) and are remembered. From a checkout, `scripts/get.sh` does the same with that checkout. It still needs the build tools listed below, and tells you which are missing.

The same steps by hand: There are **no binary releases and no automatic or in-app updater**: builds aren't notarised. You install and update from source with the scripts in `scripts/`, which build a production copy on your machine (a release build: it always runs the real backend, never the mock).

GoobMessages needs **GoobKit next to it, in a folder named exactly `GoobKit`** (the case matters on Linux):

```
git clone https://github.com/crispy-09/goobkit.git GoobKit
git clone https://github.com/crispy-09/goobmessages.git GoobMessages
cd GoobMessages
scripts/install.sh            # --help for the options
```

If `../GoobKit` is missing, `install.sh` offers to clone it (`--yes` doesn't ask). It first checks what the build needs and says exactly what is missing and how to get it: Go 1.26+, Node.js 20.19+ or 22.12+ with npm and the Wails CLI v3.1.0 (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`; on Linux with `-tags gtk3`); on macOS the Xcode command line tools; on Linux a C compiler, pkg-config and the GTK 3 and WebKitGTK 4.1 development packages (Debian/Ubuntu: `build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`; Arch: `gcc pkgconf gtk3 webkit2gtk-4.1`; Fedora: `gcc pkgconf-pkg-config gtk3-devel webkit2gtk4.1-devel`). Nothing is installed with sudo.

- **macOS**: `wails3 package`, then the app goes to `~/Applications/GoobMessages.app` (`--system`: `/Applications`; `--prefix <folder>`: that folder). It is **signed ad hoc** unless `GOOBMESSAGES_SIGN_ID` names a code-signing identity of yours, in which case `scripts/sign-macos.sh` signs it (see *Build*) and says which trust mode it has. No Apple developer account? A code-signing certificate you make yourself works too, and then shares the suite theme with the other Goob apps signed with that same certificate (in `~/Library/Application Support/Goob/config/`): see GoobBar's README, "No Apple developer account? Make your own signing certificate". An ad hoc build's identity changes with every build, so after each rebuild or update macOS asks again whether GoobMessages may read its session and cache key in the keychain (choose Always Allow), and it keeps the suite theme in `~/Library/Application Support/Goob/config/` rather than the App Group folder that team-signed Goob apps share. Built on your Mac, it opens there without a Gatekeeper prompt; don't copy it to another Mac.
- **Linux** (untested: the script's Linux path has not been run): `wails3 build EXTRA_TAGS=gtk3,webkit2_41`, then the program goes to `~/.local/opt/goob/goobmessages`, a launcher to `~/.local/share/applications/goobmessages.desktop` and the icon to `~/.local/share/icons/hicolor/512x512/apps/goobmessages.png` (`--prefix <dir>` instead of `~/.local`). The session is kept in an owner-only file there; the cache key in the Secret Service keyring.
- **Windows** (untested; nobody has run GoobMessages on Windows): no script. By hand: install Go, Node.js and the Wails CLI as above; put GoobKit and GoobMessages side by side; run `npm ci` in `GoobKit` and in `GoobMessages\frontend`; then `wails3 build` in `GoobMessages` makes `bin\goobmessages.exe`. The window needs the WebView2 runtime (part of current Windows).

`install.sh` refuses to replace a copy that is running (quit it first; it never stops it for you) and remembers its options in `.install-options` for updates.

## Update

```
scripts/update.sh
```

It runs `git pull --ff-only` here and in `../GoobKit` (refusing, with the reason, when either has local changes or has diverged from its remote), then `install.sh` again with the options of the last install. Quit GoobMessages first, and open it again afterwards. If the last install was signed with `GOOBMESSAGES_SIGN_ID`, set it again for the update.

## Uninstall

```
scripts/install.sh --uninstall          # with the same --prefix / --system, or the remembered ones
```

It removes only what it installed (the app; on Linux the program, launcher and icon) and lists what it keeps: settings and Send Later items (`~/Library/Application Support/GoobMessages/`, or `~/.config/GoobMessages/` on Linux, where the session file lives too), the message cache (`~/Library/Caches/GoobMessages/`, `~/.cache/GoobMessages/`), the session and cache key in the keychain (items named `dev.goob.messages`) and the suite theme shared with the other Goob apps. To end the pairing too, use *Unpair* in Settings > Account before uninstalling (it also deletes the saved session and the cached messages), or remove the computer on the phone. Turn off *Open at login* (Settings > General) first, or remove the login item afterwards.

## Building for development

You need the same tools as for *Install*, and GoobKit as a sibling folder (`../GoobKit`, which provides the UI package):

```
# GoobKit and GoobMessages side by side in one folder
(cd GoobKit && npm ci)
cd GoobMessages
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0    # on Linux: go install -tags gtk3 ...
(cd frontend && npm ci)
go test -tags goobdev ./...
wails3 build DEV=true                                          # Linux with WebKitGTK 4.1: add EXTRA_TAGS=gtk3,webkit2_41
GOOBMESSAGES_BACKEND=mock GOOBMESSAGES_NO_NOTIFY=1 bin/goobmessages   # made-up chats, no account, nothing sent anywhere
```

Without `GOOBMESSAGES_BACKEND=mock` (or with a release build, `wails3 build`/`wails3 package`), it shows the pairing screen for your own account. Develop and test with the mock, never a real account. More under *Build* and *Testing without an account*; the rules for contributors are in `CONTRIBUTING.md` and `AGENTS.md`.

## Licence

GoobMessages is licensed under the **GNU AGPL v3** (`LICENSE`), because it builds on mautrix-gmessages' libgm (AGPL-3.0-or-later) and on the author's earlier AGPL client; `NOTICE.md` says what comes from where and what the licence asks of anyone who passes a build on (the complete source for that build). Contributions are accepted under the same licence. Dependencies and their licences: `THIRD_PARTY.md`. GoobKit, which it builds with, is MIT.

## About

SMS/RCS client for Google Messages on macOS, Windows and Linux: Go (libgm, `go.mau.fi/mautrix-gmessages`) behind a [Wails v3](https://v3.wails.io) shell, Svelte 5 UI built on GoobKit. It pairs with the phone's Google Messages the way messages.google.com does; the phone stays the source of truth.

Origin: the Wails v2 desktop client of the author's earlier app, Goob Message (AGPL-3.0, see `LICENSE` and `NOTICE.md`). Go code for the protocol, media, cache and link previews is carried over; the shell, UI, sign-in on macOS, session storage and the mock backend are new.

![thread](docs/screenshots/thread-group.png)

## What exists

- The framed window (GoobKit's `AppWindow`): one frame background holds the conversation list (the sidebar, its edge dragged to resize) with no lines; the open conversation (header, messages, composer), the pairing screen and Settings sit in the rounded, outlined card beside it. A narrow window (under 720 px) shows the list across the whole window, or the conversation (or Settings) in the card with Back in a top bar beside the traffic lights. Settings lists its panes on the card's left, the groups on the frame's colour. Everything follows the suite theme, so with the colour from the desktop picture the frame, card and outline take its tint in light and dark. Message info, participants, photos and files are dialogs, not a side panel.
- App shell from the GoobKit template: single instance, hidden-inset title bar, remembered window size, launch at login, tray icon (a menu bar panel on macOS listing recent and unread chats; a chat clicked there opens in the panel, with its messages, a compact composer and an expand button to the main window; drawn as GoobKit's panel: one surface on the frame's colour with the card's thin outline along its 12 pt corners, no card inside and no line under its header, the messages fading out as they scroll up to it), suite theme and Appearance pane, Dock badge and tray count.
- Conversation list (virtualised, tested with 5,000 rows): search, All / Unread / Archived, pinned, mute (hide alerts), archive, delete (confirmed), unread dots.
- Thread (variable-height virtual list): bubbles grouped by sender and time, day separators, sender names and avatars in groups, replies, reactions, delete, copy, link cards, images, video, audio, files, big emoji, delivery status line, failed-send state with retry, typing indicator, find in conversation, load older history while keeping position.
- Composer: Enter or Cmd/Ctrl+Enter to send, drafts per chat, reply bar, attach button, paste and drop files.
- New message (contacts), pairing screen (Google sign-in, then the emoji check), shortcuts sheet (Cmd+/), Settings (Account, Messages, Notifications, Appearance, General), each feature with its own switch.
- Notifications with Reply and Mark as read (per-system service), per-chat Hide Alerts, previews switch.
- Session on macOS in the login keychain (service `dev.goob.messages`, behind `storage.SessionStore`); Windows and Linux keep an owner-only file. The message-cache key is in the keychain too.
- Mock backend (see Testing).

### Feature table

Have / partly / missing, against the Swift app (S) and the old Wails v2 client (W).

| Feature | S | W | Now |
| --- | --- | --- | --- |
| Inbox, archive, unread, pinned | yes | yes | have |
| Group chats, group icon or collage | yes | partly | have |
| New conversation from contacts | yes | yes | have |
| Search chats | yes | yes | have |
| Find in conversation | yes | no | have |
| Send/receive SMS and RCS | yes | yes | have (real path unverified) |
| Replies, reactions, delete, copy | yes | partly | have |
| Typing, Delivered / Read | yes | partly | have |
| Big emoji, link previews | yes | yes | have |
| Drafts per chat | yes | no | have |
| Photos, video, files: view, save | yes | yes | have |
| Attach: paste, drop, button | yes | partly | have |
| HEIC to JPEG on attach | yes | no | have on macOS (`sips`; unit-tested, not run on a phone photo) |
| Voice messages | yes | no | play: have (mock audio); record: missing |
| Notifications with reply / mark read | yes | partly | have (delivery unverified) |
| One notification per chat, sleep summary | yes | no | have, carried from the port (unverified: needs real sleep and wake) |
| Hide alerts per chat | yes | yes | have |
| Send Later | yes | no | have (mock only; sent only while the app runs and is connected; stale items ask first) |
| Block / report spam | yes | no | have (mock only; the real RPC has never run) |
| Message info, jump to date, photos and files per chat | yes | no | have |
| GoobLink call and phone camera | yes | no | my half built behind the `gooblink` switch (off); GoobLink lacks `--dial` and `--photo` (see `docs/feedback.md`) |
| Quick reply in the menu bar panel | no | no | have (macOS) |
| Chat in the menu bar panel | no | no | have (macOS) |
| Narrow window (list or conversation, with Back) | no | no | have |
| Run in background, menu bar icon, open at login | yes | partly | have |
| Dock badge | yes | no | have |
| Reconnect after sleep or network change | yes | partly | have (clock-gap wake hook plus libgm; unverified) |
| Shortcuts and a shortcuts sheet | yes | no | have |
| Keychain session | no | no | have |

## Build

```
cd frontend && npm install && cd ..
wails3 package                       # macOS: bin/goobmessages.app (unsigned)
GOOBMESSAGES_SIGN_ID="<identity>" scripts/sign-macos.sh   # signs as dev.goob.messages
GOOS=windows CGO_ENABLED=0 go build -tags production .    # Windows cross-build
```

Builds are native only: Wails' stock Docker cross-compile images, AppImage script and Puppertino task are not in this repo (they download unpinned code); `task update:build-assets` removes the Docker and AppImage files again if Wails' generator brings them back, and the tasks have to be taken out of the Taskfiles by hand then.

Linux: `go build -tags gtk3,production` on a Linux machine with GTK3 and WebKitGTK 4.0, or `-tags gtk3,webkit2_41,production` with WebKitGTK 4.1 (the Google sign-in window uses them). Distributions that ship only 4.1 (Arch: `pacman -S go nodejs npm gcc pkgconf gtk3 webkit2gtk-4.1`) need `webkit2_41`; without it the build stops at `pkg-config … webkit2gtk-4.0`. With the Wails CLI (installed there with `go install -tags gtk3 …`, see GoobKit's template README): `wails3 build EXTRA_TAGS=gtk3,webkit2_41`, and `DEV=true` for a development build that can run the mock. `npm test` in `frontend/` and `go test . ./internal/...` run the unit tests. The bindings in `frontend/bindings` are generated by `wails3 generate bindings` and are not committed.

## Testing without an account

`GOOBMESSAGES_BACKEND=mock` (or `"backend": "mock"` in the settings file) swaps in `mock.go` behind the same `Backend` interface. Only a development build (`go build` without the `production` tag, `wails3 dev`) or one built with the `mock` tag on purpose (`wails3 task package EXTRA_TAGS=mock`) does this; a release build (`wails3 package`) ignores both and always runs the real backend. It uses its own settings folder and a memory session, never touches the real session or cache, and sends nothing anywhere. Data: about 5,000 conversations, a group with 12 members and a very long message, media (generated images, audio, PDF), reactions (one a custom photomoji reaction, in the echo chat), replies, RTL (Arabic, Hebrew) and CJK text, emoji-only messages, failed sends (send the text `/fail`), typing and read receipts, short-code senders that cannot be replied to, an echo chat that answers with a typing indicator, and a pairing simulation. `GOOBMESSAGES_MOCK=login|banner|inactive` starts in another state; `GOOBMESSAGES_MOCK_CONVS=<n>` sets the list size; `GOOBMESSAGES_MOCK_OPEN=<conversation id>` opens the main window at that chat (`c-echo`, `c-crew`, `c-mum`, ...), `=settings:<pane>` at a Settings pane (`account`, `messages`, `notifications`, `appearance`, `general`); `GOOBMESSAGES_MOCK_PANEL=<conversation id>` opens the menu bar panel (macOS) at that chat the way a click on the icon does (an id that isn't a chat leaves it at its list); adding `GOOBMESSAGES_MOCK_PANEL_TYPE=<text>` first makes Finder the active app, then types that text and Return into the panel through AppKit's own event queue and logs whether the app is active and which window has the keyboard (`mockprobe_darwin.go`; it can't stand in for the window server's routing of real key presses). Screenshots in `docs/screenshots` show mock data only.

## What was checked

On macOS, against the mock, the packaged app, dark theme: the list at 5,000 rows, threads (group, media, RTL, CJK), sending and the status line, the shortcuts sheet, settings, new message, light theme with several accents, the menu bar panel with quick reply, a chat open in the panel (opened with `GOOBMESSAGES_MOCK_PANEL`; it was marked read, others were not), typing and sending in the panel's chat with another app active before the panel opened (a development build in a bundle of its own, `GOOBMESSAGES_MOCK_PANEL_TYPE`: without activating the app the panel lost the keyboard and closed about a second after it opened; with it the panel stayed key, the text went in, Return sent it and the echo chat answered), a custom reaction chip in the window and the panel, the pairing screen, a failed send, a 620 px wide window, Send Later (menu, pending bubble, stale ask, automatic send, Send now). Notifications were skipped in tests (`GOOBMESSAGES_NO_NOTIFY=1`). `go vet ./...`, `go test -race ./...` (65 tests, main and internal packages), `go test -tags production -run Release .` (a release build never runs the mock) and `npm test` (26 tests) pass; the Send Later fixes (sending state, Send now once, block/delete and sign-out clearing, encrypted file, stale on start, App Nap) the panel's viewing rule and quick-reply fixes, and the panel chat's viewed-by-id and Escape steps are covered by those tests (the back and expand buttons, Escape itself and the panel list's quick reply only by reading the code) and by reading the code, not by clicking through the app; the Windows cross-build compiles ("built, not run"). The app was signed with the author's Apple Development identity (`GOOBMESSAGES_SIGN_ID`) and the signature verifies. The framed look was checked in screenshots of a development build with the mock (taken by window id, nothing clicked, colour from the desktop picture), light and dark: a one-to-one chat with reactions and a link card, a group with a reply, media, a 680 px window showing the conversation, the list and Settings, Settings (General, Notifications, Appearance), the pairing screen, and the menu bar panel's list and chat. The sidebar's drag handle, the narrow window's Back button, the find bar, dialogs and menus were not looked at in the new look.

On Linux (Arch, Hyprland 0.57 on Wayland, GTK 3.24, WebKitGTK 4.1 2.54; a development build with `-tags gtk3,webkit2_41`, run on a headless output on a private D-Bus bus with a stand-in tray host and desktop portal): `npm test` (26) passes; the release build (`gtk3,webkit2_41,production`) compiles; the mock with `GOOBMESSAGES_MOCK=login` opened the pairing screen ("Connect to your phone", Sign in with Google), checked in a screenshot, dark from the desktop's dark style and coloured from the portal's accent; nothing was clicked there and nothing was paired. Its only network connections were on loopback. The tray item registered as "GoobMessages", closing the window hid it, and the tray menu's Quit quit. Nothing else of the mock was opened on Linux.

Not verified, because it needs a real account and phone: Google sign-in and the emoji pairing, the libgm connection and sending or receiving, the keychain round trip of a real session, notification delivery and the Reply action (the system asks for permission), real media download, link previews from the network, the real message cache, any Windows run, most of a Linux run (below), the Dock badge (not readable by script; the callback code runs), file drop, the real block RPC and any real sleep and wake.

## Quirks

- **The dock badge is set off the main thread, after the app has started.** Wails' dock service waits for the main thread, so calling it there ends the program; the real backend used to do that at launch (the mock never did, so mock runs didn't show it).

- **What the page can make Go do is checked in Go.** The window can store only its own settings (below). Link cards: Go fetches one only for a link that is in the text of a message it holds, and only when the link-preview setting (Settings > Messages: off, contacts, everyone) allows that message's sender; contacts (the default) means you and saved contacts. Fetches go only to public https hosts: the host and every address it resolves to are checked against the IANA special-purpose registries (private, loopback, link-local, CGNAT, documentation, benchmarking, multicast and reserved IPv4; for IPv6 only global unicast outside 2001::/23 (Teredo, ORCHID and the other IETF assignments), 2001:db8::/32 and 3fff::/20, with mapped, `64:ff9b::/96` NAT64 and 6to4 addresses judged by the IPv4 address they carry, and the local-use NAT64 prefix `64:ff9b:1::/48` refused). Files dropped on the window are remembered by Go for two minutes and the page can send only those, each once (the attach button's file dialog never hands paths to the page). New chats accept only phone numbers (or addresses with an @), at most 150. Saved attachments are written owner-only (0600).
- Unsigned builds work, but the keychain asks again after each rebuild; sign with a stable identity.
- The Linux sign-in needs the `gtk3` build tag with Wails v3, and `webkit2_41` where only WebKitGTK 4.1 is installed.
- **Linux tray:** the item is named after the app (`SetLabel` on Linux; Wails would call it "Wails"); with no tray host on the desktop, closing the window quits instead of hiding. Wails 3.1.0 can't hide a tray icon on Linux, so the *Show in the tray* switch doesn't remove the icon; it only decides whether closing the window hides or quits. The unread count is in the tooltip only, as on Windows.
- `wails3 package` writes a `build/darwin/Assets.car` that differs each run; it is ignored.
- Send Later items are kept in `scheduled.json` beside the settings, encrypted with the message cache key from the keyring (the mock uses a fixed key of its own). Until the keyring has given the key, or when there is no keyring, they are kept in memory only and lost on quit. They are sent only while the app runs and is connected; one more than 10 minutes late, one that came due during a sleep or while the app was closed, or one interrupted mid-send asks first. Blocking or deleting a chat cancels its items; signing out, unpairing and a new pairing delete them all. A file that can't be read is kept as `scheduled.json.bad`. With the window hidden, macOS may put the app in App Nap, which coalesces and delays its timers: a message can then go out some seconds (rarely longer) after its time, and if the delay passes 10 minutes it asks instead. A delayed check is not taken for a sleep (sleep is told by the wall clock running ahead of the monotonic clock); on Windows the monotonic clock runs on through sleep, so there only the 10-minute rule catches a sleep.
- Settings live in two places by rule: `Prefs` (backend) hold what the Go side uses, the Settings service holds window-only options and the Go-side feature switches.
- The window can store only its own settings (an allow-list in `settings.go`); `backend` and the window size are set by Go or by hand. The GoobLink command path must be empty or a file named `GoobLink` (or `GoobLink.exe`).
- **Read state from the menu bar panel.** The backend marks a chat read (and holds its alerts back) while it is viewed. The main window reports its open chat and whether it has focus; the panel reports the chat it shows, or none for its list. The panel's report counts only while the panel is on screen, which Go tracks from the panel's own show and hide events, not from the page: opening the panel, or its list, marks nothing; a chat shown in the open panel is marked read (and so are messages arriving while it stays shown); closing the panel or going back to the list stops that, and the panel always reopens at its list. While the panel shows a chat it takes precedence over the main window's. Clicking a picture in the panel, or the expand button, opens the chat in the main window. The panel's composer is text only (a file picker or a menu would close the panel); drafts are kept per chat id for as long as the panel's page lives. "Open chats in the panel" (Settings > General) turns the panel chat off: a click then opens the main window as before.
- **Dock icon (macOS).** General › *Show in the Dock* (on by default): off, GoobMessages lives in the menu bar and is in the Dock only while its window is open; without the menu bar icon the Dock icon stays.
- **Typing in the menu bar panel needs the app active.** The panel is a non-activating NSPanel; made key while another app was active, it took clicks but not the keyboard (macOS gave the activation back to the other app and key presses went there), so nothing could be typed in its search field, quick reply or chat. A click on the menu bar icon therefore makes GoobMessages the active app (`showPanel` in `tray.go`): the menu bar shows its menus while the panel is open, and an open main window may come forward behind it (not checked). Clicking into another app closes the panel as before.
- **Custom reactions show as a sticker mark, not their picture.** Google Messages sends a sticker, photomoji or Emotify reaction as type CUSTOM (or EMOTIFY) whose text is an id (a UUID) plus `customEmoji` with picture URIs. Those URIs are not attachment ids, so the media path (download by id and key) can't fetch them, and they are not fetched any other way; all custom reactions on a message join one neutral chip with a sticker icon and the count. Any reaction text that isn't an emoji is treated the same, so an id is never drawn. Chips have a fixed height and a capped width. (CUSTOM is also the type of any emoji outside Google's fixed set; those stay emoji.)
- Notification permission is requested asynchronously; the app starts without waiting for the answer.

## Ideas

- Voice message recording; a real GoobLink call and phone camera once GoobLink has the commands.
- Notification grouping by chat in the system centre; a Windows run, and the rest of a Linux run (the conversation list and threads with the mock, notifications, the sign-in window).
