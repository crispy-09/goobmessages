// The window's side of the Messages service (backend.go): every call goes to Go, which answers from the phone (the
// real backend) or from made-up data (the development backend); the page can't tell which.
import { Messages } from '../../bindings/goobmessages/index.js'
import { Events } from '@wailsio/runtime'

export const api = {
  status: () => Messages.GetStatus(),
  startPairing: () => Messages.StartPairing(),
  cancelPairing: () => Messages.CancelPairing(),
  logout: () => Messages.Logout(),
  useHere: () => Messages.UseHere(),
  conversations: () => Messages.Conversations(),
  openConversation: (id) => Messages.OpenConversation(id),
  loadOlder: (id) => Messages.LoadOlder(id),
  setViewing: (id, focused) => Messages.SetViewing(id, focused),
  markRead: (id) => Messages.MarkRead(id),
  sendText: (id, text, replyTo) => Messages.SendText(id, text, replyTo || ''),
  pickAndSendFiles: (id) => Messages.PickAndSendFiles(id),
  sendFiles: (id, paths) => Messages.SendFiles(id, paths),
  sendFileData: (id, name, mime, b64) => Messages.SendFileData(id, name, mime, b64),
  react: (cid, mid, emoji, remove) => Messages.React(cid, mid, emoji, !!remove),
  deleteMessage: (cid, mid) => Messages.DeleteMessage(cid, mid),
  getMedia: (id, key, mime) => Messages.GetMedia(id, key, mime),
  saveMedia: (id, key, name) => Messages.SaveMedia(id, key, name),
  linkPreview: (cid, mid, url) => Messages.LinkPreview(cid, mid, url),
  openLink: (url) => Messages.OpenLink(url),
  avatar: (key) => Messages.Avatar(key),
  setTyping: (id) => Messages.SetTyping(id),
  startConversation: (numbers) => Messages.StartConversation(numbers),
  hideAlerts: (id, hide) => Messages.HideAlerts(id, hide),
  setPinned: (id, pinned) => Messages.SetPinned(id, !!pinned),
  setArchived: (id, archived) => Messages.SetArchived(id, !!archived),
  deleteConversation: (id) => Messages.DeleteConversation(id),
  contacts: () => Messages.Contacts(),
  getPrefs: () => Messages.GetPrefs(),
  setPrefs: (p) => Messages.SetPrefs(p),
  version: () => Messages.Version(),
  scheduleText: (id, text, replyTo, at) => Messages.ScheduleText(id, text, replyTo || '', at),
  scheduled: (id) => Messages.Scheduled(id || ''),
  editScheduled: (id, text, at) => Messages.EditScheduled(id, text, at),
  cancelScheduled: (id) => Messages.CancelScheduled(id),
  sendScheduledNow: (id) => Messages.SendScheduledNow(id),
  blockConversation: (id, report) => Messages.BlockConversation(id, !!report),
  phoneCall: (number) => Messages.PhoneCall(number),
  phoneCamera: (id) => Messages.PhoneCamera(id),
}

// Subscribes to a backend event; the callback gets the payload. Returns the unsubscribe function.
export function on(event, cb) {
  return Events.On(event, (e) => cb(e.data))
}
