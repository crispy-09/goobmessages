package main

import (
	"context"
	"net/http"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"goobmessages/internal/model"
	"goobmessages/internal/storage"
)

// Backend is everything the window asks of the messaging side. The real App (app.go: libgm, the phone) and the
// development Mock (mock.go: made-up conversations, nothing leaves the computer) both implement it, and the window
// can't tell which one it has. Events go out through emit(): status, conversations, messages, avatar, typing,
// signin, open-conversation.
type Backend interface {
	// Lifecycle, called by the Messages service.
	Start(ctx context.Context)
	Stop()
	MediaHandler() http.Handler
	SetOnUnread(func(int))
	// SetAccountHooks is called once, before Start, with what the backend tells about the account (see AccountHooks).
	SetAccountHooks(AccountHooks)

	GetStatus() Status
	StartPairing()
	CancelPairing()
	Logout()
	UseHere() error

	Conversations() []model.Conversation
	SetViewing(cid string, focused bool)
	OpenConversation(cid string) ([]model.Message, error)
	LoadOlder(cid string) (bool, error)
	MarkRead(cid string)
	StartConversation(numbers []string) (string, error)
	SetTyping(cid string)
	SetArchived(cid string, archived bool) error
	DeleteConversation(cid string) error
	BlockConversation(cid string, report bool) error
	Contacts() ([]Contact, error)
	HideAlerts(cid string, hide bool)
	SetPinned(cid string, pinned bool) error
	GetPrefs() storage.Prefs
	SetPrefs(p storage.Prefs) error

	SendText(cid, text, replyTo string) error
	PickAndSendFiles(cid string) error
	SendFiles(cid string, paths []string) error
	SendFileData(cid, name, mime, b64 string) error
	React(cid, msgID, emoji string, remove bool) error
	DeleteMessage(cid, msgID string) error
	GetMedia(mediaID, keyB64, mime string) (string, error)
	SaveMedia(mediaID, keyB64, name string) error
	Avatar(key string) string
	// LinkPreview fetches a card for a link in message msgID of chat cid, if the link-preview setting allows it
	// for that message's sender (checked here in Go, not only in the page).
	LinkPreview(cid, msgID, raw string) (*LinkPreview, error)
	OpenLink(u string)
	Version() string
}

// AccountHooks are how the backend tells the Messages service about the account, for what is kept outside the
// backend (Send Later). Reset: the account is gone (signed out, unpaired from the phone) or a new pairing has
// just been made; nothing kept for the previous one may be sent to this one. Key: the message cache's key, which
// also encrypts the Send Later file (nil when it is deleted on unpairing; fresh when it was just made).
type AccountHooks struct {
	Reset func()
	Key   func(key []byte, fresh bool)
}

// Messages is the Wails service the page calls: every method goes to the chosen Backend.
type Messages struct {
	b     Backend
	sched *scheduler
	// the GoobLink hooks (gooblink.go): whether the switch is on, and the command's path
	gate    func() bool
	linkBin func() string

	// Which chat is being viewed, as the main window and the menu bar panel report it (see SetViewing).
	viewMu     sync.Mutex
	mainView   string
	mainFocus  bool
	panelView  string
	panelShown bool
}

func newMessages(b Backend, dir string) *Messages {
	m := &Messages{b: b, sched: newScheduler(b, dir)}
	b.SetAccountHooks(AccountHooks{Reset: m.sched.clear, Key: m.sched.setKey})
	return m
}

// Wails calls these only when the signatures match its ServiceStartup / ServiceShutdown interfaces exactly.
var (
	_ application.ServiceStartup  = (*Messages)(nil)
	_ application.ServiceShutdown = (*Messages)(nil)
)

func (m *Messages) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	m.b.Start(ctx)
	m.sched.start()
	return nil
}
func (m *Messages) ServiceShutdown() error { m.sched.close(); m.b.Stop(); return nil }

// Send Later (scheduler.go).
func (m *Messages) ScheduleText(cid, text, replyTo string, at int64) (Scheduled, error) {
	return m.sched.add(cid, text, replyTo, at)
}
func (m *Messages) Scheduled(cid string) []Scheduled              { return m.sched.list(cid) }
func (m *Messages) EditScheduled(id, text string, at int64) error { return m.sched.edit(id, text, at) }
func (m *Messages) CancelScheduled(id string) error               { return m.sched.cancel(id) }
func (m *Messages) SendScheduledNow(id string) error              { return m.sched.sendNow(id) }

func (m *Messages) GetStatus() Status                   { return m.b.GetStatus() }
func (m *Messages) StartPairing()                       { m.b.StartPairing() }
func (m *Messages) CancelPairing()                      { m.b.CancelPairing() }
func (m *Messages) Logout()                             { m.b.Logout() }
func (m *Messages) UseHere() error                      { return m.b.UseHere() }
func (m *Messages) Conversations() []model.Conversation { return m.b.Conversations() }

// SetViewing records which chat a window shows; the backend gets one chat (what is marked read and which alerts are
// held back). Wails passes the calling window in ctx; a call from Go has none and counts as the main window.
//
// The main window reports its open chat and whether it has focus. The menu bar panel (window "panel") reports the
// chat it shows, or "" for its list; that counts only while the panel is on screen, which Go itself tracks from the
// panel's show and hide events (setPanelShown), not the page. So a chat is viewed, and marked read, only while it
// is drawn in the focused main window or in the panel that is open. Hiding the panel forgets its chat, and opening
// the panel alone views nothing. While the panel shows a chat it wins (it is in front and has the keyboard); when it
// goes back to its list or closes, the main window's chat counts again. Calls from any other window are ignored.
func (m *Messages) SetViewing(ctx context.Context, cid string, focused bool) {
	m.viewMu.Lock()
	defer m.viewMu.Unlock()
	switch name := callerWindow(ctx); name {
	case "", mainWindowName:
		m.mainView, m.mainFocus = cid, focused
	case panelWindowName:
		if !m.panelShown {
			return // a call that arrives after the panel closed
		}
		m.panelView = cid
	default:
		return
	}
	m.applyViewingLocked()
}

// setPanelShown is told when the menu bar panel is shown or hidden (tray.go). Not part of the page's API.
func (m *Messages) setPanelShown(shown bool) {
	m.viewMu.Lock()
	defer m.viewMu.Unlock()
	if m.panelShown == shown {
		return
	}
	m.panelShown = shown
	m.panelView = "" // a panel that opens starts at its list
	m.applyViewingLocked()
}

func (m *Messages) applyViewingLocked() {
	if m.panelShown && m.panelView != "" {
		m.b.SetViewing(m.panelView, true)
		return
	}
	m.b.SetViewing(m.mainView, m.mainFocus)
}

func callerWindow(ctx context.Context) string {
	if w, ok := ctx.Value(application.WindowKey).(application.Window); ok && w != nil {
		return w.Name()
	}
	return ""
}
func (m *Messages) OpenConversation(cid string) ([]model.Message, error) {
	return m.b.OpenConversation(cid)
}
func (m *Messages) LoadOlder(cid string) (bool, error) { return m.b.LoadOlder(cid) }
func (m *Messages) MarkRead(cid string)                { m.b.MarkRead(cid) }
func (m *Messages) StartConversation(numbers []string) (string, error) {
	return m.b.StartConversation(numbers)
}
func (m *Messages) SetTyping(cid string) { m.b.SetTyping(cid) }
func (m *Messages) SetArchived(cid string, archived bool) error {
	return m.b.SetArchived(cid, archived)
}

// Deleting or blocking a conversation also cancels its Send Later messages: they could no longer be seen anywhere.
func (m *Messages) DeleteConversation(cid string) error {
	if err := m.b.DeleteConversation(cid); err != nil {
		return err
	}
	m.sched.cancelConversation(cid)
	return nil
}
func (m *Messages) BlockConversation(cid string, report bool) error {
	if err := m.b.BlockConversation(cid, report); err != nil {
		return err
	}
	m.sched.cancelConversation(cid)
	return nil
}
func (m *Messages) Contacts() ([]Contact, error)               { return m.b.Contacts() }
func (m *Messages) HideAlerts(cid string, hide bool)           { m.b.HideAlerts(cid, hide) }
func (m *Messages) SetPinned(cid string, pinned bool) error    { return m.b.SetPinned(cid, pinned) }
func (m *Messages) GetPrefs() storage.Prefs                    { return m.b.GetPrefs() }
func (m *Messages) SetPrefs(p storage.Prefs) error             { return m.b.SetPrefs(p) }
func (m *Messages) SendText(cid, text, replyTo string) error   { return m.b.SendText(cid, text, replyTo) }
func (m *Messages) PickAndSendFiles(cid string) error          { return m.b.PickAndSendFiles(cid) }
func (m *Messages) SendFiles(cid string, paths []string) error { return m.b.SendFiles(cid, paths) }
func (m *Messages) SendFileData(cid, name, mime, b64 string) error {
	return m.b.SendFileData(cid, name, mime, b64)
}
func (m *Messages) React(cid, msgID, emoji string, remove bool) error {
	return m.b.React(cid, msgID, emoji, remove)
}
func (m *Messages) DeleteMessage(cid, msgID string) error { return m.b.DeleteMessage(cid, msgID) }
func (m *Messages) GetMedia(mediaID, keyB64, mime string) (string, error) {
	return m.b.GetMedia(mediaID, keyB64, mime)
}
func (m *Messages) SaveMedia(mediaID, keyB64, name string) error {
	return m.b.SaveMedia(mediaID, keyB64, name)
}
func (m *Messages) Avatar(key string) string { return m.b.Avatar(key) }
func (m *Messages) LinkPreview(cid, msgID, raw string) (*LinkPreview, error) {
	return m.b.LinkPreview(cid, msgID, raw)
}
func (m *Messages) OpenLink(u string) { m.b.OpenLink(u) }
func (m *Messages) Version() string   { return m.b.Version() }
