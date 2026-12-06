# Feedback for GoobKit

What the template and library lacked, and what GoobMessages built locally that belongs in the kit.

## Missing in the kit

- `Menu` has no header slot (the message menu needed a reactions row on top); it is a custom popover, `MessageMenu.svelte`.
- No variable-height virtual list. `DynamicList.svelte` (sticks to the bottom, keeps position when history is prepended, compensates for height changes above the viewport, `scrollToKey`) is general and should move in beside `VirtualList`.
- No `Avatar` (photo or initials on a colour picked from the palette tokens by name hash), `Spinner` or `Skeleton`.
- The shortcuts sheet (`ShortcutsSheet.svelte`, also in GoobMusic) should be one shared component with a shortcut table helper.
- The template's settings service lacks `OnChange`, `String` and `Float`; added in `settings.go`.
- A file-drop helper (Wails v3 needs `EnableFileDrop` and the `data-file-drop-target` attribute) and a keychain-backed secret store interface (`internal/keychain`, `storage.SessionStore`, copied from GoobMusic) would help every app.
- A mock-backend convention (env switch, own settings folder, memory session) is worth a line in the template.
- `AppWindow`'s drag overlay (z-index 2, 46px) swallows clicks on buttons in a content header; apps must lift their buttons above it. The kit should do it for `.gk-no-drag`.
- A `Menu` or `Dialog` backdrop style (dim and blur) should be in the kit; GoobMessages sets `.gk-dialog::backdrop` itself.

# Feedback for GoobLink (the hooks GoobMessages calls)

GoobMessages has call and phone-camera buttons behind its `gooblink` switch (off; Settings > General, optional path). They run GoobLink as a subprocess:

- `GoobLink --dial <number>`: start a call from the phone to the number (digits, `+` allowed). Exit 0 on success; give up after 30 s. Must never dial without the phone confirming per GoobLink's own settings.
- `GoobLink --photo`: ask the phone camera for one photo, write the JPEG path to stdout and exit 0 (2 minute limit), non-zero if cancelled. GoobMessages then offers the file as an attachment.

Neither exists yet in GoobLink's control CLI (`--ring`, `--status`, `--settings`, `notify`); the legacy protocol had `dial {number}` and `photo.request` / `photo.result`. GoobMessages tested its half with a fake binary only.
