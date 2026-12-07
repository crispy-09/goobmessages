package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"go.mau.fi/mautrix-gmessages/pkg/libgm/gmproto"

	"goobmessages/internal/model"
	"goobmessages/internal/storage"
)

// Mock is the development backend: made-up conversations of every kind, answered and updated in memory, so the
// whole window can be tried without a phone, an account or a network. Nothing is read from or written to the real
// app's data (its own settings folder, no session, no message cache), and nothing is ever sent anywhere: "sending"
// only changes this list. Chosen with GOOBMESSAGES_BACKEND=mock (or "backend": "mock" in the settings file of the
// "GoobMessages mock" folder); GOOBMESSAGES_MOCK=login starts at the sign-in screen, =banner shows the offline
// banner, =inactive the "open in another place" state, and GOOBMESSAGES_MOCK_CONVS=<n> sets the list size (5000).
type Mock struct {
	mu       sync.Mutex
	ctx      context.Context
	mode     string
	status   Status
	prefs    storage.Prefs
	order    []string
	convs    map[string]*mconv
	viewing  string
	focused  bool
	notif    *Notifier
	onUnread func(int)
	hooks    AccountHooks
	pairing  int // bumped to cancel a running pairing simulation
	seq      int
}

type mperson struct {
	id, name string
	photo    bool
	color    string
}

type mconv struct {
	c        model.Conversation
	kind     string // chat, echo, group, code, emoji, failed, media, rtl, cjk, tiny
	people   []mperson
	lastText string
	lastMine bool
	msgs     []model.Message // oldest first; made when the chat is first opened
	made     bool
	loaded   int // how many of the newest messages the page has been given
	total    int
	seed     uint64
}

func hash64(s string) uint64 { h := fnv.New64a(); h.Write([]byte(s)); return h.Sum64() }
func rngFor(s string) *rand.Rand {
	v := hash64(s)
	return rand.New(rand.NewPCG(v, v^0x9e3779b97f4a7c15))
}

func NewMock(notifySvc *notifications.NotificationService) *Mock {
	m := &Mock{convs: map[string]*mconv{}, prefs: storage.DefaultPrefs(), mode: os.Getenv("GOOBMESSAGES_MOCK")}
	m.status = Status{Phase: PhaseReady}
	switch m.mode {
	case "login":
		m.status.Phase = PhaseLogin
	case "banner":
		m.status.Banner = "Your phone isn't connected. Check that it has a network connection."
	case "inactive":
		m.status.Inactive = true
		m.status.Banner = "Messages is open in another place."
	}
	m.notif = NewNotifier(notifySvc, func() (bool, bool, map[string]bool) {
		m.mu.Lock()
		defer m.mu.Unlock()
		h := map[string]bool{}
		for k, v := range m.prefs.HiddenAlerts {
			h[k] = v
		}
		return m.prefs.Notifications, m.prefs.Previews, h
	})
	if m.status.Phase == PhaseReady {
		m.build()
	}
	return m
}

func (m *Mock) Start(ctx context.Context) {
	m.ctx = ctx
	m.notif.Start(ctx)
	m.notif.OnResponse(m.onNotification)
	go func() { time.Sleep(300 * time.Millisecond); m.emitStatus() }()
	// GOOBMESSAGES_MOCK_OPEN=<conversation id>: the main window opens at that chat (for screenshots and checks);
	// =settings or settings:<pane> (account, messages, notifications, appearance, general) opens Settings instead.
	if cid := os.Getenv("GOOBMESSAGES_MOCK_OPEN"); cid != "" {
		go func() {
			time.Sleep(2 * time.Second)
			if cid == "settings" || strings.HasPrefix(cid, "settings:") {
				emit("navigate", cid)
				return
			}
			emit("open-conversation", cid)
		}()
	}
	if m.hooks.Key != nil {
		m.hooks.Key(mockKey(), false)
	}
}

// mockKey stands in for the keyring's message cache key: fixed, so the mock's Send Later file survives a restart.
// It protects nothing (the mock has only made-up data); it exercises the same encrypted file as the real backend.
func mockKey() []byte {
	k := sha256.Sum256([]byte("GoobMessages mock backend key"))
	return k[:]
}
func (m *Mock) Stop()                          {}
func (m *Mock) MediaHandler() http.Handler     { return mockMediaHandler() }
func (m *Mock) SetOnUnread(fn func(int))       { m.onUnread = fn }
func (m *Mock) SetAccountHooks(h AccountHooks) { m.hooks = h }

func (m *Mock) accountReset() {
	if m.hooks.Reset != nil {
		m.hooks.Reset()
	}
}
func (m *Mock) Version() string { return appVersion }

func (m *Mock) onNotification(res notifications.NotificationResult) {
	if res.Error != nil {
		return
	}
	r := res.Response
	cid, _ := r.UserInfo["conversationId"].(string)
	switch r.ActionIdentifier {
	case notifActionReply:
		if cid != "" && strings.TrimSpace(r.UserText) != "" {
			_ = m.SendText(cid, r.UserText, "")
		}
	case notifActionMarkRead:
		m.MarkRead(cid)
	default:
		showMainWindow()
		if cid != "" {
			emit("open-conversation", cid)
		}
	}
}

// ---------------------------------------------------------------- the made-up world

func (m *Mock) build() {
	n := 5000
	if v, err := strconv.Atoi(os.Getenv("GOOBMESSAGES_MOCK_CONVS")); err == nil && v >= 30 {
		n = v
	}
	now := time.Now()
	ago := func(d time.Duration) int64 { return now.Add(-d).UnixMilli() }
	person := func(i int, name string, photo bool) mperson {
		return mperson{id: fmt.Sprintf("p-%d", i), name: name, photo: photo, color: mockColors[i%len(mockColors)]}
	}
	add := func(id, name, kind, last string, mine bool, ts int64, unread bool, people ...mperson) *mconv {
		c := &mconv{kind: kind, people: people, lastText: last, lastMine: mine, seed: hash64(id)}
		c.c = model.Conversation{ID: id, Name: name, Preview: last, Timestamp: ts, Unread: unread, IsGroup: len(people) > 1,
			Color: people[0].color, MyID: "me", IsRCS: kind != "code" && hash64(id)%4 != 0}
		for _, p := range people {
			c.c.AvatarIDs = append(c.c.AvatarIDs, "a-"+p.id)
			c.c.Participants = append(c.c.Participants, p.name)
			if kind != "code" {
				c.c.ContactIDs = append(c.c.ContactIDs, p.id)
			}
		}
		if c.c.IsGroup {
			c.c.HasGroupAvatar = hash64(id)%3 == 0
		}
		m.convs[id] = c
		m.order = append(m.order, id)
		return c
	}
	pid := 0
	next := func(name string, photo bool) mperson { pid++; return person(pid, name, photo) }

	maya := next("Maya Okafor", true)
	add("c-echo", "Maya Okafor", "echo", "Try sending me something. I answer.", false, ago(2*time.Minute), true, maya)
	m.convs["c-echo"].c.Pinned = true
	crew := []mperson{next("Theo Lindqvist", true), next("Priya Banerjee", true), next("Jonas Moreau", false), next("Lena Haddad", true), next("Omar Novak", false)}
	add("c-crew", "Weekend crew", "group", "Priya: I can bring snacks", false, ago(40*time.Minute), true, crew...)
	m.convs["c-crew"].c.Pinned = true
	add("c-mum", "Mum", "media", "Photo", false, ago(3*time.Hour), false, next("Mum", true))
	m.convs["c-mum"].c.Pinned = true
	add("c-jp", "田中 さくら", "cjk", "明日の10時に駅で待ってるね", false, ago(5*time.Hour), true, next("田中 さくら", true))
	add("c-ar", "محمد العلي", "rtl", "هل ما زلنا على موعدنا غدا؟", false, ago(7*time.Hour), false, next("محمد العلي", false))
	add("c-he", "דנה כהן", "rtl", "נתראה מחר בשמונה", true, ago(9*time.Hour), false, next("דנה כהן", true))
	add("c-emoji", "Ines & Kofi", "emoji", "🎉🎉", true, ago(26*time.Hour), false, next("Ines Castillo", true))
	add("c-fail", "Anya Petrov", "failed", "Can you send me the address again?", true, ago(28*time.Hour), false, next("Anya Petrov", false))
	big := make([]mperson, 0, 12)
	for i := 0; i < 12; i++ {
		big = append(big, next(mockFirst[(i*3)%len(mockFirst)]+" "+mockLast[(i*5)%len(mockLast)], i%3 != 0))
	}
	add("c-big", "Book club", "group", "Elsa Takahashi: Chapter nine was the best one so far", false, ago(30*time.Hour), false, big...)
	add("c-bank", "Example Bank", "code", mockCodes[0], false, ago(50*time.Hour), true, mperson{id: "p-bank", name: "Example Bank", color: "#5f6368"})
	m.convs["c-bank"].c.ReadOnly = true
	add("c-parcel", "227898", "code", mockCodes[1], false, ago(75*time.Hour), false, mperson{id: "p-parcel", name: "227898", color: "#5f6368"})
	m.convs["c-parcel"].c.ReadOnly = true
	add("c-tiny", "Sven Larsen", "tiny", "Ok", true, ago(100*time.Hour), false, next("Sven Larsen", true))
	add("c-new", "+1 555-0142", "tiny", "Hi, is this still available?", false, ago(120*time.Hour), true, mperson{id: "p-new", name: "+1 555-0142", color: "#868e96"})
	add("c-arch1", "Old landlord", "chat", "Keys are in the mailbox", false, ago(24*24*time.Hour), false, next("Rosa Quinn", false))
	m.convs["c-arch1"].c.Archived = true
	add("c-arch2", "Gym", "code", mockCodes[2], false, ago(40*24*time.Hour), false, mperson{id: "p-gym", name: "Gym", color: "#5f6368"})
	m.convs["c-arch2"].c.Archived = true

	r := rngFor("list")
	span := float64(3 * 365 * 24 * time.Hour)
	for i := 0; len(m.order) < n; i++ {
		id := fmt.Sprintf("c-%05d", i)
		t := ago(time.Duration(float64(130*time.Hour) + r.Float64()*r.Float64()*span))
		var name string
		kind := "chat"
		var people []mperson
		switch k := r.IntN(20); {
		case k == 0:
			name = mockGroupNames[r.IntN(len(mockGroupNames))] + " " + strconv.Itoa(i%97)
			kind = "group"
			for j := 0; j < 2+r.IntN(5); j++ {
				people = append(people, next(mockFirst[r.IntN(len(mockFirst))]+" "+mockLast[r.IntN(len(mockLast))], r.IntN(3) > 0))
			}
		case k == 1:
			name = mockOther[r.IntN(len(mockOther))]
			people = []mperson{next(name, r.IntN(2) == 0)}
		case k == 2:
			name = fmt.Sprintf("+1 555-01%02d", r.IntN(100))
			people = []mperson{{id: fmt.Sprintf("p-n%d", i), name: name, color: "#868e96"}}
		default:
			name = mockFirst[r.IntN(len(mockFirst))] + " " + mockLast[r.IntN(len(mockLast))]
			people = []mperson{next(name, r.IntN(5) > 1)}
		}
		last := mockShort[r.IntN(len(mockShort))]
		if kind == "group" {
			last = people[0].name[:strings.IndexByte(people[0].name, ' ')] + ": " + last
		}
		c := add(id, name, kind, last, kind != "group" && r.IntN(3) == 0, t, r.IntN(25) == 0, people...)
		if r.IntN(60) == 0 {
			c.c.Archived = true
		}
	}
}

func (m *Mock) person(c *mconv, id string) (mperson, bool) {
	for _, p := range c.people {
		if p.id == id {
			return p, true
		}
	}
	return mperson{}, false
}

// make builds the history of one chat when it is first opened, newest message first so it matches the list row.
func (m *Mock) make(c *mconv) {
	if c.made {
		return
	}
	c.made = true
	r := rngFor(c.c.ID)
	total := 12 + r.IntN(180)
	switch c.kind {
	case "echo":
		total = 1600
	case "crew", "group":
		total = 60 + r.IntN(400)
	case "tiny", "code":
		total = 3 + r.IntN(5)
	case "emoji", "failed", "media":
		total = 40 + r.IntN(60)
	}
	if c.c.ID == "c-big" {
		total = 900
	}
	c.total = total
	t := c.c.Timestamp
	msgs := make([]model.Message, 0, total)
	sender := func() (mperson, bool) {
		if c.kind == "code" {
			return c.people[0], false
		}
		if r.IntN(100) < 45 {
			return mperson{}, true
		}
		return c.people[r.IntN(len(c.people))], false
	}
	pickText := func() string {
		switch c.kind {
		case "cjk":
			return mockCJK[r.IntN(len(mockCJK))]
		case "rtl":
			if c.c.ID == "c-he" {
				return mockHebrew[r.IntN(len(mockHebrew))]
			}
			if r.IntN(6) == 0 {
				return mockMixed[r.IntN(len(mockMixed))]
			}
			return mockRTL[r.IntN(len(mockRTL))]
		case "code":
			return mockCodes[r.IntN(len(mockCodes))]
		case "emoji":
			return mockEmojiOnly[r.IntN(len(mockEmojiOnly))]
		}
		switch x := r.IntN(100); {
		case x < 4:
			return mockEmojiOnly[r.IntN(len(mockEmojiOnly))]
		case x < 8:
			return mockLong[r.IntN(len(mockLong))]
		case x < 11:
			return "Have a look: " + mockLinks[r.IntN(len(mockLinks))]
		case x < 13:
			return mockMixed[r.IntN(len(mockMixed))]
		case x < 14:
			return mockCJK[r.IntN(len(mockCJK))]
		case x < 15:
			return mockRTL[r.IntN(len(mockRTL))]
		}
		return mockShort[r.IntN(len(mockShort))]
	}
	for i := 0; i < total; i++ {
		p, mine := sender()
		if i > 0 && r.IntN(100) < 55 { // runs from one sender
			prev := msgs[len(msgs)-1]
			mine = prev.FromMe
			if !mine {
				p, _ = m.person(c, prev.ParticipantID)
			}
		}
		msg := model.Message{ID: fmt.Sprintf("m-%s-%d", c.c.ID, total-i), ConversationID: c.c.ID, Timestamp: t, FromMe: mine,
			Text: pickText(), Media: []model.Media{}, Reactions: []model.Reaction{}}
		if mine {
			msg.ParticipantID = "me"
			msg.State = model.StateRead
		} else {
			msg.ParticipantID = p.id
			msg.SenderName = p.name
			msg.SenderIsContact = c.kind != "code"
		}
		if i == 0 { // the row in the list
			msg.Text, msg.FromMe = c.lastText, c.lastMine
			if c.c.IsGroup && !c.lastMine {
				if _, rest, ok := strings.Cut(c.lastText, ": "); ok {
					msg.Text = rest
				}
			}
			if msg.FromMe {
				msg.ParticipantID, msg.SenderName, msg.State = "me", "", model.StateRead
			}
			if c.c.Preview == "Photo" {
				msg.Text = ""
			}
		}
		switch x := r.IntN(100); {
		case c.kind == "code" || i == 0 && c.c.Preview != "Photo":
		case x < 6 || c.kind == "media" && x < 25:
			w, h := []int64{640, 480, 360, 800}[r.IntN(4)], []int64{480, 640, 360, 450}[r.IntN(4)]
			id := fmt.Sprintf("img-%d-%dx%d", r.Uint32(), w, h)
			msg.Media = []model.Media{{ID: id, Mime: "image/jpeg", Name: "IMG_" + strconv.Itoa(1000+r.IntN(8000)) + ".jpg", Width: w, Height: h, Size: 140000 + int64(r.IntN(900000))}}
			if r.IntN(2) == 0 {
				msg.Text = ""
			}
		case x < 8 && c.kind != "tiny":
			msg.Media = []model.Media{{ID: fmt.Sprintf("aud-%d", r.Uint32()), Mime: "audio/mp4", Name: "Voice message.m4a", Size: 48000}}
			msg.Text = ""
		case x < 9:
			msg.Media = []model.Media{{ID: fmt.Sprintf("pdf-%d", r.Uint32()), Mime: "application/pdf", Name: "Tickets-" + strconv.Itoa(r.IntN(900)) + ".pdf", Size: 220000}}
			msg.Text = ""
		case x < 10:
			w, h := int64(640), int64(360)
			msg.Media = []model.Media{{ID: fmt.Sprintf("vid-%d", r.Uint32()), ThumbID: fmt.Sprintf("img-%d-%dx%d", r.Uint32(), w, h), Mime: "video/mp4", Name: "VID_" + strconv.Itoa(r.IntN(900)) + ".mp4", Width: w, Height: h, Size: 5200000}}
			msg.Text = ""
		}
		if c.c.ID == "c-mum" && i < 4 {
			w, h := int64(640), int64(480)
			msg.Media = []model.Media{{ID: fmt.Sprintf("img-%d-%dx%d", 7+i, w, h), Mime: "image/jpeg", Name: "IMG.jpg", Width: w, Height: h}}
			if i == 0 {
				msg.Text = ""
			}
		}
		if c.kind != "code" && r.IntN(100) < 6 && i > 0 {
			counts := []model.Reaction{{Emoji: mockReactionEmoji[r.IntN(len(mockReactionEmoji))], Count: 1 + r.IntN(3), ByMe: r.IntN(3) == 0}}
			if r.IntN(3) == 0 {
				counts = append(counts, model.Reaction{Emoji: "😂", Count: 1})
			}
			msg.Reactions = counts
		}
		if c.kind != "code" && r.IntN(100) < 4 && i < total-3 {
			msg.ReplyToID = fmt.Sprintf("m-%s-%d", c.c.ID, total-i-1-r.IntN(3))
		}
		if r.IntN(300) == 0 {
			msg.Text, msg.Media, msg.Tombstone = "", nil, true
		}
		if msg.Text == "" && len(msg.Media) == 0 && !msg.Tombstone {
			msg.Text = mockShort[r.IntN(len(mockShort))]
		}
		msgs = append(msgs, msg)
		// the gap to the older message: mostly minutes, sometimes hours, now and then days
		switch x := r.IntN(100); {
		case x < 70:
			t -= int64(20+r.IntN(400)) * 1000
		case x < 93:
			t -= int64(20+r.IntN(300)) * 60 * 1000
		default:
			t -= int64(10+r.IntN(70)) * 3600 * 1000
		}
	}
	// oldest first
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	// kind-specific newest messages
	n := len(msgs)
	switch c.kind {
	case "failed":
		for i := n - 2; i < n; i++ {
			msgs[i].FromMe, msgs[i].ParticipantID, msgs[i].SenderName, msgs[i].State = true, "me", "", model.StateFailed
		}
		msgs[n-1].Text = c.lastText
	case "echo":
		last := &msgs[n-1]
		last.Text, last.FromMe, last.ParticipantID, last.SenderName, last.State = c.lastText, false, c.people[0].id, c.people[0].name, ""
		last.Media, last.Reactions, last.Tombstone, last.ReplyToID = nil, nil, false, ""
		msgs[n-2].FromMe, msgs[n-2].ParticipantID, msgs[n-2].State, msgs[n-2].Text, msgs[n-2].Media = true, "me", model.StateRead, "Hi!", nil
		// a heart and a custom reaction (a photomoji: an id and a picture URI instead of an emoji), converted the way
		// the phone's reactions are
		const photomoji = "00000000-0000-4000-8000-00000000c0de"
		msgs[n-2].Reactions = model.ConvertReactions([]*gmproto.ReactionEntry{
			{Data: gmproto.MakeReactionData("❤️"), ParticipantIDs: []string{c.people[0].id}},
			{Data: &gmproto.ReactionData{Unicode: photomoji, Type: gmproto.EmojiType_CUSTOM, CustomEmoji: &gmproto.CustomEmojiData{Uuid: photomoji}},
				ParticipantIDs: []string{c.people[0].id}},
		}, "me")
	}
	// receipts: only the newest message of mine shows one, and the ones before it are "read"
	if k := lastMine(msgs); k >= 0 && msgs[k].State != model.StateFailed {
		switch c.c.ID {
		case "c-crew":
			msgs[k].State = model.StateDelivered
		case "c-tiny":
			msgs[k].State = model.StateSent
		}
	}
	if c.c.ID == "c-big" { // one very long message
		msgs[n-6].Text = strings.Repeat(mockLong[0]+" ", 9)
	}
	if c.kind == "tiny" && c.c.ID == "c-tiny" {
		msgs[n-1].Text = "Ok"
	}
	c.msgs = msgs
}

func lastMine(msgs []model.Message) int {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].FromMe {
			return i
		}
	}
	return -1
}

// ---------------------------------------------------------------- status and lists

func (m *Mock) unreadLocked() int {
	n := 0
	for _, c := range m.convs {
		if c.c.Unread && !c.c.Archived {
			n++
		}
	}
	return n
}

func (m *Mock) GetStatus() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.status
	s.Unread = m.unreadLocked()
	return s
}

func (m *Mock) emitStatus() {
	s := m.GetStatus()
	emit("status", s)
	title := appName
	if s.Unread > 0 {
		title = fmt.Sprintf("%s (%d)", appName, s.Unread)
	}
	setWindowTitle(title)
	if m.onUnread != nil {
		m.onUnread(s.Unread)
	}
}

func (m *Mock) listLocked() []model.Conversation {
	out := make([]model.Conversation, 0, len(m.convs))
	for _, c := range m.convs {
		cv := c.c
		if !cv.IsGroup && !cv.ReadOnly {
			cv.CallNumber = "+1555" + strconv.Itoa(int(c.seed%9000000)+1000000)
		}
		out = append(out, cv)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Pinned != out[j].Pinned {
			return out[i].Pinned
		}
		if out[i].Timestamp != out[j].Timestamp {
			return out[i].Timestamp > out[j].Timestamp
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (m *Mock) Conversations() []model.Conversation {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.listLocked()
}

func (m *Mock) emitConversations() {
	m.mu.Lock()
	l := m.listLocked()
	m.mu.Unlock()
	emit("conversations", l)
	m.emitStatus()
}

func (m *Mock) pageLocked(c *mconv) []model.Message {
	if c.loaded > len(c.msgs) {
		c.loaded = len(c.msgs)
	}
	return append([]model.Message(nil), c.msgs[len(c.msgs)-c.loaded:]...)
}

func (m *Mock) emitMessages(cid string) {
	m.mu.Lock()
	c := m.convs[cid]
	if c == nil || !c.made {
		m.mu.Unlock()
		return
	}
	page := m.pageLocked(c)
	m.mu.Unlock()
	emit("messages", map[string]any{"conversationId": cid, "messages": page})
}

func (m *Mock) OpenConversation(cid string) ([]model.Message, error) {
	m.mu.Lock()
	c := m.convs[cid]
	if c == nil {
		m.mu.Unlock()
		return nil, errors.New("no such conversation")
	}
	m.make(c)
	if c.loaded == 0 {
		c.loaded = 40
	}
	page := m.pageLocked(c)
	m.mu.Unlock()
	time.Sleep(120 * time.Millisecond) // a phone isn't instant either: lets the loading state show
	return page, nil
}

func (m *Mock) LoadOlder(cid string) (bool, error) {
	m.mu.Lock()
	c := m.convs[cid]
	if c == nil || !c.made {
		m.mu.Unlock()
		return false, errors.New("not open")
	}
	c.loaded += 40
	more := c.loaded < len(c.msgs)
	page := m.pageLocked(c)
	m.mu.Unlock()
	time.Sleep(150 * time.Millisecond)
	emit("messages", map[string]any{"conversationId": cid, "messages": page})
	return more, nil
}

// SetViewing marks the chat read when it is viewed, as the real backend does.
func (m *Mock) SetViewing(cid string, focused bool) {
	m.mu.Lock()
	m.viewing, m.focused = cid, focused
	unread := cid != "" && focused && m.convs[cid] != nil && m.convs[cid].c.Unread
	m.mu.Unlock()
	if unread {
		m.MarkRead(cid)
	}
}

func (m *Mock) MarkRead(cid string) {
	m.mu.Lock()
	c := m.convs[cid]
	changed := c != nil && c.c.Unread
	if changed {
		c.c.Unread = false
	}
	m.mu.Unlock()
	m.notif.Clear(cid)
	if changed {
		m.emitConversations()
	}
}

func (m *Mock) StartConversation(numbers []string) (string, error) {
	if len(numbers) == 0 {
		return "", errors.New("no number")
	}
	m.mu.Lock()
	for _, c := range m.convs {
		if !c.c.IsGroup && len(numbers) == 1 && c.c.Name == numbers[0] {
			m.mu.Unlock()
			return c.c.ID, nil
		}
	}
	m.seq++
	id := fmt.Sprintf("c-new%d", m.seq)
	name := strings.Join(numbers, ", ")
	ps := []mperson{}
	for i, n := range numbers {
		ps = append(ps, mperson{id: fmt.Sprintf("p-s%d-%d", m.seq, i), name: n, color: "#868e96"})
	}
	c := &mconv{kind: "chat", people: ps, seed: hash64(id), made: true, loaded: 40}
	c.c = model.Conversation{ID: id, Name: name, Timestamp: time.Now().UnixMilli(), IsGroup: len(ps) > 1, Color: "#868e96", MyID: "me", IsRCS: true}
	for _, p := range ps {
		c.c.AvatarIDs = append(c.c.AvatarIDs, "a-"+p.id)
		c.c.Participants = append(c.c.Participants, p.name)
	}
	m.convs[id] = c
	m.mu.Unlock()
	m.emitConversations()
	return id, nil
}

func (m *Mock) SetTyping(string) {}

func (m *Mock) SetArchived(cid string, archived bool) error {
	m.mu.Lock()
	if c := m.convs[cid]; c != nil {
		c.c.Archived = archived
	}
	m.mu.Unlock()
	m.emitConversations()
	return nil
}

func (m *Mock) DeleteConversation(cid string) error {
	m.mu.Lock()
	delete(m.convs, cid)
	m.mu.Unlock()
	m.emitConversations()
	return nil
}

func (m *Mock) BlockConversation(cid string, report bool) error { return m.DeleteConversation(cid) }

func (m *Mock) Contacts() ([]Contact, error) {
	out := []Contact{}
	r := rngFor("contacts")
	for i, f := range mockFirst {
		l := mockLast[(i*7)%len(mockLast)]
		n := fmt.Sprintf("(555) 01%02d-%04d", i, r.IntN(10000))
		out = append(out, Contact{Name: f + " " + l, Number: n, Raw: "+1555" + strconv.Itoa(1000000+i*137), Color: mockColors[i%len(mockColors)]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (m *Mock) HideAlerts(cid string, hide bool) {
	m.mu.Lock()
	if hide {
		m.prefs.HiddenAlerts[cid] = true
	} else {
		delete(m.prefs.HiddenAlerts, cid)
	}
	m.mu.Unlock()
}

func (m *Mock) SetPinned(cid string, pinned bool) error {
	m.mu.Lock()
	if c := m.convs[cid]; c != nil {
		c.c.Pinned = pinned
	}
	m.prefs.Pins[cid] = pinned
	m.mu.Unlock()
	m.emitConversations()
	return nil
}

func (m *Mock) GetPrefs() storage.Prefs {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.prefs
}

func (m *Mock) SetPrefs(p storage.Prefs) error {
	if p.HiddenAlerts == nil {
		p.HiddenAlerts = map[string]bool{}
	}
	if p.Pins == nil {
		p.Pins = map[string]bool{}
	}
	m.mu.Lock()
	m.prefs = p
	m.mu.Unlock()
	return nil
}

// ---------------------------------------------------------------- pairing (a simulation: no browser, no phone)

func (m *Mock) StartPairing() {
	m.mu.Lock()
	m.pairing++
	gen := m.pairing
	m.mu.Unlock()
	step := func(s SignInStep) bool {
		m.mu.Lock()
		ok := m.pairing == gen
		m.mu.Unlock()
		if ok {
			emit("signin", s)
		}
		return ok
	}
	go func() {
		if !step(SignInStep{Step: "browser"}) {
			return
		}
		time.Sleep(2 * time.Second)
		if !step(SignInStep{Step: "starting"}) {
			return
		}
		time.Sleep(1 * time.Second)
		if !step(SignInStep{Step: "emoji", Emoji: "🦊"}) {
			return
		}
		time.Sleep(5 * time.Second)
		if !step(SignInStep{Step: "connecting"}) {
			return
		}
		time.Sleep(1500 * time.Millisecond)
		m.mu.Lock()
		if m.pairing != gen {
			m.mu.Unlock()
			return
		}
		m.convs, m.order = map[string]*mconv{}, nil
		m.build()
		m.status = Status{Phase: PhaseReady}
		m.mu.Unlock()
		m.accountReset() // a new pairing
		m.emitStatus()
		m.emitConversations()
	}()
}

func (m *Mock) CancelPairing() {
	m.mu.Lock()
	m.pairing++
	m.mu.Unlock()
	emit("signin", SignInStep{Step: "idle"})
}

func (m *Mock) Logout() {
	m.mu.Lock()
	m.pairing++
	m.convs, m.order = map[string]*mconv{}, nil
	m.status = Status{Phase: PhaseLogin}
	m.mu.Unlock()
	m.accountReset()
	emit("conversations", []model.Conversation{})
	m.emitStatus()
}

func (m *Mock) UseHere() error {
	m.mu.Lock()
	m.status.Inactive, m.status.Banner = false, ""
	m.mu.Unlock()
	m.emitStatus()
	return nil
}
