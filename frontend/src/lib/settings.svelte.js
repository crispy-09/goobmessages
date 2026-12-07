// The window's own settings as one reactive object, shared by the main window and the menu bar panel. Values live
// in Go (settings.go: a JSON file in the user's config folder); every change is broadcast, so both windows stay in
// step. Defaults live here: a key only reaches the file once the user changes it. (Settings that belong to the
// messaging itself, such as notifications and Enter to send, are the backend's "prefs": see state.svelte.js.)
import { Events } from '@wailsio/runtime'
import { Settings } from '../../bindings/goobmessages/index.js'

export const defaults = {
  tray: true, // show the menu bar / tray icon
  dock: true, // macOS: the Dock icon; off = menu bar only, in the Dock while the window is open
  panelReply: true, // a quick-reply box in the menu bar panel
  panelChat: true, // a chat clicked in the menu bar panel opens in the panel (off: in the main window)
  trayCount: true, // the unread count beside the menu bar icon
  dockBadge: true, // the unread count on the Dock / taskbar icon
  sidebarWidth: 320,
  showSenderNames: true, // names above a group's messages
  showGroupPhotos: true, // a sender's picture beside the last message of a run, in groups
  showReceipts: true, // Sending, Delivered, Read under your newest message
  bigEmoji: true, // messages of only emoji drawn large
  spellcheck: true, // underline misspelled words in the box you type in
  compactList: false, // one line per conversation instead of two
  sendLater: true, // hold or right-click Send to schedule a message
  jumpToDate: true, // "Jump to date" in the conversation menu
  mediaGallery: true, // "Photos and files" in the conversation menu
  messageInfo: true, // "Info" in the message menu
  blocking: true, // "Block" in the conversation menu
  convertHeic: true, // HEIC pictures go as JPEG (macOS)
  sleepSummary: true, // one summary notification for what arrived while the Mac was away
  gooblink: false, // call and phone-camera buttons through the GoobLink app
  gooblinkPath: '', // where the GoobLink command is ('' = look on the PATH)
}

export const settings = $state({ ...defaults })

// Names this window in the changes it sends, so it can ignore their echo.
const me = crypto.randomUUID()

export async function loadSettings() {
  Object.assign(settings, defaults, await Settings.All())
  Events.On('settings:changed', (e) => {
    const { key, value, from } = e.data ?? {}
    if (from !== me && key in defaults) settings[key] = value
  })
}

// Changes go to Go one after another: each binding call runs on its own goroutine there, so two quick changes
// sent together could be stored in the wrong order.
let queue = Promise.resolve()
export function setSetting(key, value) {
  settings[key] = value
  const done = queue.then(() => Settings.Set(key, value, me))
  queue = done.catch(() => {})
  return done
}

export const launchAtLogin = {
  get: () => Settings.LaunchAtLogin(),
  set: (on) => Settings.SetLaunchAtLogin(on),
}
