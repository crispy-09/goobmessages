// The window's copy of what the backend knows. The backend is authoritative and pushes changes as events; this
// file mirrors them into one reactive object the components read.
import { api, on } from './api.js'
import { errorText } from './util.js'
import { toast as kitToast } from '@goobkit/ui'

export const ui = $state({
  status: { phase: 'loading', banner: '', error: '', unread: 0, inactive: false },
  conversations: [],
  messages: {}, // conversationId -> Message[] (the loaded part, oldest first)
  hasMore: {}, // conversationId -> bool
  loadState: {}, // conversationId -> 'loading' | 'error'
  loadError: {},
  selectedId: '',
  avatars: {}, // key -> data URL
  typing: {}, // conversationId -> expiry ms
  prefs: { notifications: true, previews: true, keepRunning: true, enterToSend: true, hiddenAlerts: {}, linkPreviews: 'contacts' },
  focused: document.hasFocus(),
  ready: false,
})

export function toast(e) {
  kitToast(errorText(e), { tone: 'error' })
}

let started = false
// The main window calls init(); the menu bar panel calls init({ panel: true }): it mirrors the same data but never
// tells the backend which chat is being viewed (that marks chats read and holds alerts back) and doesn't open chats
// for notification clicks (the main window does). The backend ignores viewing state from the panel as well.
export async function init({ panel = false } = {}) {
  if (started) return
  started = true
  on('status', (s) => (ui.status = s))
  on('conversations', (list) => (ui.conversations = list ?? []))
  on('messages', ({ conversationId, messages }) => (ui.messages[conversationId] = messages ?? []))
  on('avatar', ({ key, url }) => (ui.avatars[key] = url))
  on('typing', ({ conversationId, typing }) => {
    if (typing) ui.typing[conversationId] = Date.now() + 8000
    else delete ui.typing[conversationId]
  })
  if (!panel) on('open-conversation', (id) => select(id))
  // Typing indicators expire if the "stopped typing" event never arrives.
  setInterval(() => {
    const now = Date.now()
    for (const [id, until] of Object.entries(ui.typing)) if (until <= now) delete ui.typing[id]
  }, 2000)

  if (!panel) {
    window.addEventListener('focus', () => { ui.focused = true; syncViewing() })
    window.addEventListener('blur', () => { ui.focused = false; syncViewing() })
    document.addEventListener('visibilitychange', syncViewing)
  }

  try {
    ui.status = await api.status()
    ui.prefs = await api.getPrefs()
    ui.conversations = (await api.conversations()) ?? []
  } catch (e) {
    console.warn(e)
  }
  ui.ready = true
}

function syncViewing() {
  const focused = ui.focused && document.visibilityState === 'visible'
  api.setViewing(ui.selectedId, focused).catch(() => {})
}

export async function select(id) {
  ui.selectedId = id || ''
  syncViewing()
  if (id && !ui.messages[id] && ui.loadState[id] !== 'loading') await retryLoad(id)
  if (id) api.markRead(id).catch(() => {})
}

export async function retryLoad(id) {
  ui.loadState[id] = 'loading'
  try {
    const msgs = (await api.openConversation(id)) ?? []
    // The backend may already have pushed a newer list through the "messages" event.
    if (!ui.messages[id]?.length) ui.messages[id] = msgs
    ui.hasMore[id] = msgs.length > 0
    delete ui.loadState[id]
  } catch (e) {
    ui.loadState[id] = 'error'
    ui.loadError[id] = errorText(e, "Couldn't load this conversation.")
  }
}

export async function loadOlder(id) {
  if (ui.hasMore[id] === false) return false
  try {
    const more = await api.loadOlder(id)
    ui.hasMore[id] = more
    return more
  } catch (e) {
    toast(e)
    return false
  }
}

export async function savePrefs(p) {
  ui.prefs = p
  try {
    await api.setPrefs($state.snapshot(p))
  } catch (e) {
    toast(e)
  }
}

export function avatarFor(conv) {
  if (!conv) return { url: '', collage: [] }
  if (conv.hasGroupAvatar && ui.avatars['group:' + conv.id]) return { url: ui.avatars['group:' + conv.id], collage: [] }
  const urls = (conv.avatarIds ?? []).map((id) => ui.avatars[id]).filter(Boolean)
  if (!conv.isGroup) return { url: urls[0] ?? '', collage: [] }
  return { url: '', collage: urls.slice(0, 4) }
}
