# Contributing

GoobMessages is one person's hobby project. Issues and pull requests are welcome, but there is no promise of
review time or that a change will be taken; for anything large, open an issue first to ask.

## Building and testing

GoobKit has to sit next to this folder as `../GoobKit` (https://github.com/crispy-09/goobkit). Then see
*Building for development* in `README.md`: in short, `go test -tags goobdev ./...`, `npm test` in `frontend/`,
and `wails3 build DEV=true` run with `GOOBMESSAGES_BACKEND=mock`.

## What matters

- **Test with the mock backend.** Never put real messages, phone numbers, contact names, cookies or session data
  in issues, commits, logs or screenshots. Screenshots show mock data only.
- Never log a URL or request that carries a login, and never log message bodies.
- What the window asks Go to do is checked in Go; keep it that way.
- Every new feature gets its own switch in Settings; nothing debug-only stays in the UI.
- The window follows GoobKit's tokens and frame and works in WebKitGTK as well as on macOS.
- Update `README.md` in place when behaviour changes, and say in the pull request what you tested, on which
  system, and whether against the mock or a real account.

## Licence

GoobMessages is licensed under the GNU AGPL v3 (`LICENSE`; provenance in `NOTICE.md`). Contributions are accepted
under the same licence: by opening a pull request you agree that your contribution is licensed under AGPL-3.0.
If you bring in code from elsewhere, say where it comes from and under which licence, so `NOTICE.md` stays right.
