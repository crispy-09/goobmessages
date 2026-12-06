// The window's keyboard shortcuts: one table, used both to handle the keys and to list them in the shortcuts sheet
// (Cmd+/). "Mod" is Cmd on the Mac and Ctrl elsewhere (GoobKit's formatShortcut draws it).

/** Shortcuts as shown in the sheet, in groups. `keys` are formatShortcut specs, or plain names. */
export const shortcutGroups = [
  {
    title: 'Conversations',
    items: [
      { keys: ['Mod+N'], label: 'New message' },
      { keys: ['Mod+F', 'Mod+K'], label: 'Search conversations' },
      { keys: ['Alt+↑', 'Alt+↓'], label: 'Previous or next conversation' },
      { keys: ['Alt+Shift+↓'], label: 'Next unread conversation' },
      { keys: ['Mod+E'], label: 'Archive or unarchive' },
      { keys: ['Mod+Shift+P'], label: 'Pin or unpin' },
      { keys: ['Mod+Shift+M'], label: 'Mute or unmute alerts' },
    ],
  },
  {
    title: 'In a conversation',
    items: [
      { keys: ['Mod+Shift+F'], label: 'Find in conversation' },
      { keys: ['Mod+Shift+U'], label: 'Attach files' },
      { keys: ['Enter'], label: 'Send (or Mod+Enter, see Settings)' },
      { keys: ['Shift+Enter'], label: 'New line' },
      { keys: ['Esc'], label: 'Cancel a reply, close find' },
    ],
  },
  {
    title: 'Window',
    items: [
      { keys: ['Mod+,'], label: 'Settings' },
      { keys: ['Mod+/'], label: 'Keyboard shortcuts' },
      { keys: ['Esc'], label: 'Close Settings or this sheet' },
      { keys: ['↑', '↓'], label: 'Move through the list' },
      { keys: ['Enter'], label: 'Open the conversation' },
    ],
  },
]

/**
 * The command for a key press with the platform's modifier, or null. Only Mod+key presses (and Alt+arrows) count,
 * so the system's and the fields' own shortcuts stay theirs.
 */
export function command(e, mac) {
  const k = e.key.length === 1 ? e.key.toLowerCase() : e.key
  if (e.altKey && !e.metaKey && !e.ctrlKey) {
    if (k === 'ArrowUp' && !e.shiftKey) return 'prev'
    if (k === 'ArrowDown') return e.shiftKey ? 'nextUnread' : 'next'
    return null
  }
  const mod = mac ? e.metaKey && !e.ctrlKey : e.ctrlKey && !e.metaKey
  if (!mod) return null
  if (e.shiftKey) return { f: 'find', u: 'attach', p: 'pin', m: 'mute' }[k] ?? null
  return { ',': 'settings', f: 'search', k: 'search', n: 'new', '/': 'shortcuts', '?': 'shortcuts', e: 'archive' }[k] ?? null
}
