# Third-party software

GoobMessages is licensed under the GNU AGPL v3 (`LICENSE`); where its code comes from is in `NOTICE.md`. It is
built from the direct dependencies below. Each licence is as declared by the package itself (its licence file in
the Go module cache or `node_modules`, or the `license` field of its `package.json` where it ships no licence
file). Versions are the ones pinned in `go.mod` / `go.sum` and `frontend/package-lock.json`; indirect
dependencies are listed there and carry their own licences.

## Go modules (direct)

| Module | Version | Licence |
| --- | --- | --- |
| go.mau.fi/mautrix-gmessages (its `pkg/libgm`) | v0.2611.0 | AGPL-3.0-or-later (`LICENSE`; the exceptions in its `LICENSE.exceptions` name other parties and don't apply here) |
| go.mau.fi/util | v0.11.1 | MPL-2.0 |
| github.com/wailsapp/wails/v3 | v3.1.0 | MIT |
| github.com/wailsapp/go-webview2 | v1.0.22 | MIT |
| github.com/godbus/dbus/v5 | v5.2.2 | BSD-2-Clause |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause |
| github.com/rs/zerolog | v1.35.1 | MIT |
| github.com/zalando/go-keyring | v0.2.8 | MIT |
| golang.org/x/net | v0.62.0 | BSD-3-Clause |
| golang.org/x/sys | v0.50.0 | BSD-3-Clause |
| google.golang.org/protobuf | v1.36.12 | BSD-3-Clause |
| goobkit/theme (from `../GoobKit/go/theme`) | local | MIT (GoobKit's `LICENSE`) |

GoobKit's theme module in turn uses golang.org/x/sys (BSD-3-Clause), github.com/godbus/dbus/v5 (BSD-2-Clause) and
github.com/fsnotify/fsnotify (BSD-3-Clause).

## npm packages (frontend, direct)

| Package | Version | Licence | Used |
| --- | --- | --- | --- |
| @goobkit/ui (from `../GoobKit/ui`) | 0.1.0 | MIT | in the app |
| @lucide/svelte | 1.88.0 | ISC (some icons derived from Feather, MIT; see its `LICENSE`) | in the app |
| @wailsio/runtime | 3.1.0 | MIT (declared in `package.json`; no licence file in the package) | in the app |
| svelte | 5.60.2 | MIT | in the app |
| vite | 8.4.1 | MIT | build only |
| @sveltejs/vite-plugin-svelte | 7.3.3 | MIT | build only |

MIT, BSD, ISC and MPL-2.0 code can be combined with AGPL-3.0 code; the built program as a whole is under the AGPL.

## Other system components

The window is drawn by the system's web view (WKWebView on macOS, WebKitGTK on Linux, WebView2 on Windows), which
is part of the system or installed separately, not bundled. On macOS, HEIC pictures are converted with the
system's `sips`.
