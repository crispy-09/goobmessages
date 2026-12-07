# Security

## Reporting a problem

Please report security problems privately, through GitHub's private vulnerability reporting: on
https://github.com/crispy-09/goobmessages, open the **Security** tab and choose **Report a vulnerability**. Don't
open a public issue for them, and never include real messages, phone numbers, cookies or session data in a
report. GoobMessages is one person's hobby project: reports are read, but there is no promised response time.

## Scope

In scope: this repository's code and build scripts, which includes

- the session (your pairing with the phone): kept in the login keychain on macOS (service `dev.goob.messages`),
  in an owner-only file elsewhere; it must never reach logs or the window;
- the message cache and Send Later items, encrypted with a key kept in the keychain;
- what the window (web view) can make Go do: the settings it may store (an allow-list), which link previews Go
  fetches (only for links in messages it holds, only from public https hosts), which dropped files may be sent;
- the Google sign-in window and how cookies are taken from it.

Out of scope: problems in libgm / mautrix-gmessages (report them at https://github.com/mautrix/gmessages), in
Google Messages itself, in Wails, WebKit/WebView2 or other dependencies, and in GoobKit (report at
https://github.com/crispy-09/goobkit).

## Trust model

GoobMessages is a client of Google Messages for web: whoever holds the session can read and send your messages
through your phone, so the session is treated as a secret. The phone and Google's servers are trusted for message
content; links in messages are not, so previews are fetched only within the limits above and saved attachments
are written owner-only. The window is treated as less trusted than Go: everything it asks for is checked in Go.
The protocol is unofficial and reverse-engineered; Google may change it, and a change could break the app.
