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
