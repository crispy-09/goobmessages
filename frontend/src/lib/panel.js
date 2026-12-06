// The menu bar panel's list and its quick-reply target, kept apart from the component so they can be tested.

/** The conversations the panel draws: not archived, matching the search, unread first, at most 40. */
export function panelList(conversations, query) {
  const q = query.trim().toLowerCase()
  const all = conversations.filter((c) => !c.archived)
  const hit = q ? all.filter((c) => c.name?.toLowerCase().includes(q) || c.preview?.toLowerCase().includes(q)) : all
  return [...hit.filter((c) => c.unread), ...hit.filter((c) => !c.unread)].slice(0, 40)
}

/**
 * The conversation a quick reply goes to: the one chosen, by id, wherever it now sits in the list (a send or an
 * incoming message reorders it) and even if it is no longer drawn. Null when it no longer exists.
 */
export function replyTarget(conversations, id) {
  return (id && conversations.find((c) => c.id === id)) || null
}

/** What Escape does in the panel (when no menu is open): from a chat, back to the list; from the list, close. */
export const escapeStep = (chatId) => (chatId ? 'back' : 'hide')

/** The chat the panel reports as viewed: the one it shows, while it still exists, else none (''). */
export const viewedChat = (conversations, chatId) => replyTarget(conversations, chatId)?.id ?? ''
