package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"goobmessages/internal/model"
	"goobmessages/internal/urlsafe"
)

// The sending side of the development backend. "Sending" changes only the in-memory list: the message goes
// sending, sent, delivered, read, and in the chats that answer (Maya, and any chat opened with a person) a reply
// comes back after a typing indicator. A text starting with "/fail" fails, to show the failed state.

func (m *Mock) newID(cid string) string {
	m.seq++
	return fmt.Sprintf("m-%s-n%d", cid, m.seq)
}

func (m *Mock) SendText(cid, text, replyTo string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return errors.New("empty message")
	}
	m.mu.Lock()
	c := m.convs[cid]
	if c == nil {
		m.mu.Unlock()
		return errors.New("no such conversation")
	}
	if c.c.ReadOnly {
		m.mu.Unlock()
		return errors.New("you can't reply to this sender")
	}
	m.make(c)
	if c.loaded == 0 {
		c.loaded = 40
	}
	id := m.newID(cid)
	msg := model.Message{ID: id, TmpID: id, ConversationID: cid, Text: text, FromMe: true, ParticipantID: "me",
		Timestamp: time.Now().UnixMilli(), State: model.StateSending, Local: true, ReplyToID: replyTo,
		Media: []model.Media{}, Reactions: []model.Reaction{}}
	c.msgs = append(c.msgs, msg)
	c.loaded++
	c.c.Preview, c.c.Timestamp = text, msg.Timestamp
	m.mu.Unlock()
	m.emitMessages(cid)
	m.emitConversations()
	go m.deliver(cid, id, strings.HasPrefix(text, "/fail"))
	return nil
}

func (m *Mock) setState(cid, id, state string) {
	m.mu.Lock()
	if c := m.convs[cid]; c != nil {
		for i := len(c.msgs) - 1; i >= 0; i-- {
			if c.msgs[i].ID == id {
				if state == model.StateFailed || model.StateRank(state) > model.StateRank(c.msgs[i].State) {
					c.msgs[i].State, c.msgs[i].Local = state, false
				}
				break
			}
		}
	}
	m.mu.Unlock()
	m.emitMessages(cid)
}

func (m *Mock) deliver(cid, id string, fail bool) {
	time.Sleep(500 * time.Millisecond)
	if fail {
		m.setState(cid, id, model.StateFailed)
		return
	}
	m.setState(cid, id, model.StateSent)
	time.Sleep(700 * time.Millisecond)
	m.setState(cid, id, model.StateDelivered)
	m.mu.Lock()
	c := m.convs[cid]
	answers := c != nil && !c.c.ReadOnly && (c.kind == "echo" || c.kind == "chat" || c.kind == "tiny" || c.kind == "cjk" || c.kind == "rtl" || c.kind == "group")
	var p mperson
	var text string
	if answers {
		r := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 1))
		p = c.people[r.IntN(len(c.people))]
		text = mockShort[r.IntN(len(mockShort))]
		switch c.kind {
		case "echo":
			text = "You said: " + lastMineText(c)
		case "cjk":
			text = mockCJK[r.IntN(len(mockCJK))]
		case "rtl":
			text = mockRTL[r.IntN(len(mockRTL))]
		}
	}
	m.mu.Unlock()
	if !answers {
		return
	}
	time.Sleep(1200 * time.Millisecond)
	m.setState(cid, id, model.StateRead)
	emit("typing", map[string]any{"conversationId": cid, "typing": true})
	time.Sleep(2200 * time.Millisecond)
	emit("typing", map[string]any{"conversationId": cid, "typing": false})
	m.incoming(cid, p, text)
}

func lastMineText(c *mconv) string {
	if k := lastMine(c.msgs); k >= 0 {
		return c.msgs[k].Text
	}
	return ""
}

// incoming adds a message from someone else, raises the unread state and notification unless the chat is open.
func (m *Mock) incoming(cid string, p mperson, text string) {
	m.mu.Lock()
	c := m.convs[cid]
	if c == nil {
		m.mu.Unlock()
		return
	}
	id := m.newID(cid)
	msg := model.Message{ID: id, ConversationID: cid, Text: text, ParticipantID: p.id, SenderName: p.name, SenderIsContact: true,
		Timestamp: time.Now().UnixMilli(), Media: []model.Media{}, Reactions: []model.Reaction{}}
	if c.made {
		c.msgs = append(c.msgs, msg)
		c.loaded++
	}
	c.c.Preview, c.c.Timestamp = text, msg.Timestamp
	if c.c.IsGroup {
		c.c.Preview = strings.Fields(p.name)[0] + ": " + text
	}
	seen := m.viewing == cid && m.focused
	if !seen {
		c.c.Unread = true
	}
	name, group := c.c.Name, c.c.IsGroup
	m.mu.Unlock()
	m.emitMessages(cid)
	m.emitConversations()
	if !seen {
		m.notif.Enqueue(model.Alert{ConversationID: cid, ConversationName: name, SenderName: p.name, Text: text, IsGroup: group, Timestamp: time.Now()})
	}
}

func (m *Mock) PickAndSendFiles(cid string) error {
	paths, err := pickFiles("Choose attachments")
	if err != nil || len(paths) == 0 {
		return err
	}
	return m.SendFiles(cid, paths)
}

func (m *Mock) SendFiles(cid string, paths []string) error {
	for _, p := range paths {
		name := p[strings.LastIndexAny(p, `/\`)+1:]
		if err := m.sendAttachment(cid, name, mimeFor(name)); err != nil {
			return err
		}
	}
	return nil
}

func (m *Mock) SendFileData(cid, name, mime, b64 string) error {
	if _, err := base64.StdEncoding.DecodeString(b64); err != nil {
		return errors.New("invalid file data")
	}
	return m.sendAttachment(cid, name, mime)
}

// sendAttachment shows the attachment as a sent message with a made-up picture (the file itself is never read).
func (m *Mock) sendAttachment(cid, name, mime string) error {
	m.mu.Lock()
	c := m.convs[cid]
	if c == nil || c.c.ReadOnly {
		m.mu.Unlock()
		return errors.New("can't send here")
	}
	m.make(c)
	id := m.newID(cid)
	med := model.Media{ID: fmt.Sprintf("pdf-%d", m.seq), Mime: mime, Name: name, Size: 120000}
	if strings.HasPrefix(mime, "image/") {
		med = model.Media{ID: fmt.Sprintf("img-%d-640x480", m.seq), Mime: "image/jpeg", Name: name, Width: 640, Height: 480, Size: 120000}
	}
	msg := model.Message{ID: id, TmpID: id, ConversationID: cid, FromMe: true, ParticipantID: "me", Timestamp: time.Now().UnixMilli(),
		State: model.StateSending, Local: true, Media: []model.Media{med}, Reactions: []model.Reaction{}}
	c.msgs = append(c.msgs, msg)
	c.loaded++
	c.c.Preview, c.c.Timestamp = "Attachment", msg.Timestamp
	m.mu.Unlock()
	m.emitMessages(cid)
	m.emitConversations()
	go m.deliver(cid, id, false)
	return nil
}

func mimeFor(name string) string {
	l := strings.ToLower(name)
	switch {
	case strings.HasSuffix(l, ".png"):
		return "image/png"
	case strings.HasSuffix(l, ".jpg"), strings.HasSuffix(l, ".jpeg"):
		return "image/jpeg"
	case strings.HasSuffix(l, ".gif"):
		return "image/gif"
	case strings.HasSuffix(l, ".pdf"):
		return "application/pdf"
	}
	return "application/octet-stream"
}

func (m *Mock) React(cid, msgID, emoji string, remove bool) error {
	m.mu.Lock()
	c := m.convs[cid]
	if c == nil {
		m.mu.Unlock()
		return errors.New("no such conversation")
	}
	for i := range c.msgs {
		if c.msgs[i].ID != msgID {
			continue
		}
		rs := []model.Reaction{}
		found := false
		for _, r := range c.msgs[i].Reactions {
			if r.Emoji == emoji {
				found = true
				if remove {
					r.Count--
					r.ByMe = false
				} else {
					r.Count++
					r.ByMe = true
				}
			}
			if r.Count > 0 {
				rs = append(rs, r)
			}
		}
		if !found && !remove {
			rs = append(rs, model.Reaction{Emoji: emoji, Count: 1, ByMe: true})
		}
		c.msgs[i].Reactions = rs
		break
	}
	m.mu.Unlock()
	m.emitMessages(cid)
	return nil
}

func (m *Mock) DeleteMessage(cid, msgID string) error {
	m.mu.Lock()
	if c := m.convs[cid]; c != nil {
		for i := range c.msgs {
			if c.msgs[i].ID == msgID {
				c.msgs = append(c.msgs[:i], c.msgs[i+1:]...)
				c.loaded--
				break
			}
		}
	}
	m.mu.Unlock()
	m.emitMessages(cid)
	return nil
}

// ---------------------------------------------------------------- pictures

func (m *Mock) GetMedia(mediaID, keyB64, mime string) (string, error) {
	return mediaPathPrefix + "mock-" + url.PathEscape(mediaID), nil
}

func (m *Mock) SaveMedia(mediaID, keyB64, name string) error {
	path, err := saveFileDialog("Save attachment", sanitizeFilename(name))
	if err != nil || path == "" {
		return err
	}
	data, _ := mockBytes(mediaID)
	return writeSavedFile(path, data)
}

func (m *Mock) Avatar(key string) string {
	if !strings.HasPrefix(key, "a-") && !strings.HasPrefix(key, "group:") {
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if rest, ok := strings.CutPrefix(key, "group:"); ok {
		if c := m.convs[rest]; c == nil || !c.c.HasGroupAvatar {
			return ""
		}
		return "data:image/png;base64," + base64.StdEncoding.EncodeToString(genPNG(hash64(key), 96, 96, true))
	}
	// a person's photo is decided by the id alone: two in three have one, the rest show their initials
	n, err := strconv.Atoi(strings.TrimPrefix(strings.TrimPrefix(key, "a-"), "p-"))
	if err != nil || n%3 == 1 {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(genPNG(hash64(key), 96, 96, true))
}

// OpenLink opens a link from a message in the default browser, with the real backend's check (allow-listed schemes).
func (m *Mock) OpenLink(u string) {
	if urlsafe.IsOpenableLink(u) {
		openURL(u)
	}
}

// LinkPreview makes up a card for example.* links, with the real backend's check of the setting (previewPermitted).
func (m *Mock) LinkPreview(cid, msgID, raw string) (*LinkPreview, error) {
	m.mu.Lock()
	mode := m.prefs.LinkPreviews
	var msg model.Message
	var conv model.Conversation
	ok := false
	if c := m.convs[cid]; c != nil {
		conv = c.c
		msg, ok = findMessage(c.msgs, msgID)
	}
	m.mu.Unlock()
	if !ok || !previewPermitted(mode, msg, conv, raw) {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil || !strings.Contains(u.Host, "example") {
		return nil, nil
	}
	h := hash64(u.Host + u.Path)
	titles := []string{"Planning the trip: what we know so far", "Lentil soup that takes twenty minutes", "A long title about nothing in particular that goes on"}
	return &LinkPreview{URL: raw, Title: titles[h%3], SiteName: "Example", Host: u.Host,
		Image: previewPathPrefix + "mock-" + strconv.FormatUint(h, 10)}, nil
}

func mockMediaHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		var id string
		switch {
		case strings.HasPrefix(p, mediaPathPrefix+"mock-"):
			id = strings.TrimPrefix(p, mediaPathPrefix+"mock-")
		case strings.HasPrefix(p, previewPathPrefix+"mock-"):
			id = "img-" + strings.TrimPrefix(p, previewPathPrefix+"mock-") + "-640x336"
		default:
			http.NotFound(w, r)
			return
		}
		id, _ = url.PathUnescape(id)
		data, mime := mockBytes(id)
		w.Header().Set("Content-Type", mime)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "private, max-age=3600")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	})
}

var (
	mockCacheMu sync.Mutex
	mockCache   = map[string][]byte{}
)

// mockBytes makes the bytes of a made-up attachment: a picture from the id, a quiet two-second tone for voice
// messages, a few lines of text for documents.
func mockBytes(id string) ([]byte, string) {
	mockCacheMu.Lock()
	defer mockCacheMu.Unlock()
	kind, rest, _ := strings.Cut(id, "-")
	switch kind {
	case "img":
		if b, ok := mockCache[id]; ok {
			return b, "image/png"
		}
		parts := strings.Split(rest, "-")
		w, h := 480, 360
		if len(parts) == 2 {
			if ws, hs, ok := strings.Cut(parts[1], "x"); ok {
				w, _ = strconv.Atoi(ws)
				h, _ = strconv.Atoi(hs)
			}
		}
		if w <= 0 || h <= 0 || w > 1600 || h > 1600 {
			w, h = 480, 360
		}
		b := genPNG(hash64(id), w, h, false)
		mockCache[id] = b
		return b, "image/png"
	case "aud":
		return genWAV(), "audio/wav"
	}
	return []byte("A made-up document for the development backend.\n"), "application/octet-stream"
}

// genPNG draws a soft gradient with a few shapes: deterministic for a seed, nothing like a real photo.
func genPNG(seed uint64, w, h int, portrait bool) []byte {
	r := rand.New(rand.NewPCG(seed, seed>>7))
	hue := r.Float64() * 360
	c1, c2 := hsl(hue, 0.55, 0.62), hsl(math.Mod(hue+40+r.Float64()*60, 360), 0.6, 0.38)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			t := (float64(x)/float64(w) + float64(y)/float64(h)) / 2
			img.SetRGBA(x, y, mix(c1, c2, t))
		}
	}
	for i := 0; i < 4; i++ {
		cx, cy := r.IntN(w), r.IntN(h)
		rad := float64(min(w, h)) * (0.1 + r.Float64()*0.3)
		col := hsl(math.Mod(hue+r.Float64()*120, 360), 0.5, 0.75)
		col.A = 110
		for y := max(0, cy-int(rad)); y < min(h, cy+int(rad)); y++ {
			for x := max(0, cx-int(rad)); x < min(w, cx+int(rad)); x++ {
				if d := math.Hypot(float64(x-cx), float64(y-cy)); d < rad {
					draw.Draw(img, image.Rect(x, y, x+1, y+1), &image.Uniform{col}, image.Point{}, draw.Over)
				}
			}
		}
	}
	if portrait { // a head and shoulders: just two shapes, so an avatar reads as a photo of someone
		fill := hsl(math.Mod(hue+180, 360), 0.3, 0.9)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if math.Hypot(float64(x-w/2), float64(y-h*38/100)) < float64(h)*0.18 || math.Hypot(float64(x-w/2), float64(y-h*100/100)) < float64(h)*0.42 {
					img.SetRGBA(x, y, fill)
				}
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 255}
}

func hsl(h, s, l float64) color.RGBA {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	mm := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return color.RGBA{uint8((r + mm) * 255), uint8((g + mm) * 255), uint8((b + mm) * 255), 255}
}

// genWAV is two seconds of a very quiet tone (mono, 8 kHz, 16-bit) so a voice message has something to play.
func genWAV() []byte {
	const rate, secs = 8000, 2
	n := rate * secs
	var b bytes.Buffer
	le := func(v any) { _ = bytesWrite(&b, v) }
	b.WriteString("RIFF")
	le(uint32(36 + n*2))
	b.WriteString("WAVEfmt ")
	le(uint32(16))
	le(uint16(1))
	le(uint16(1))
	le(uint32(rate))
	le(uint32(rate * 2))
	le(uint16(2))
	le(uint16(16))
	b.WriteString("data")
	le(uint32(n * 2))
	for i := 0; i < n; i++ {
		le(int16(600 * math.Sin(2*math.Pi*330*float64(i)/rate)))
	}
	return b.Bytes()
}

func bytesWrite(b *bytes.Buffer, v any) error { return binaryWrite(b, v) }
