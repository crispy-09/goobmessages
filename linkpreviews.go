package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"goobmessages/internal/linkpreview"
	"goobmessages/internal/model"
)

const (
	previewPathPrefix = "/preview/"
	previewMaxEntries = 300
	previewRetryAfter = 5 * time.Minute
)

// LinkPreview is a link card for the UI. Image/Icon are /preview/ URLs served from memory.
type LinkPreview struct {
	URL      string `json:"url"`
	Title    string `json:"title"`
	SiteName string `json:"siteName"`
	Host     string `json:"host"`
	Image    string `json:"image"`
	Icon     string `json:"icon"`
}

type previewEntry struct {
	done     chan struct{}
	result   *LinkPreview
	failedAt time.Time
}

type previewStore struct {
	fetcher *linkpreview.Fetcher
	mu      sync.Mutex
	entries map[string]*previewEntry
	order   []string
	images  *byteLRU
	mimes   map[string]string
}

func newPreviewStore() *previewStore {
	return &previewStore{
		fetcher: linkpreview.New(),
		entries: map[string]*previewEntry{},
		images:  newByteLRU(48 << 20),
		mimes:   map[string]string{},
	}
}

// previewTarget is the URL actually fetched: cleartext is upgraded to https, and it must be a public https host.
func previewTarget(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (!strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https")) {
		return ""
	}
	return linkpreview.Upgrade(u)
}

// previewPermitted is the link-preview setting, enforced in Go: the link must be in the message's text, and the
// message must come from you, from a saved contact (mode "contacts", also the default for an unknown mode), or
// from anyone (mode "everyone"); "off" allows nothing. The page makes the same choice (previewAllowed in
// frontend/src/lib/previews.svelte.js) so it doesn't ask; this keeps page script alone from making the app fetch
// a link it names, or a link a stranger sent.
func previewPermitted(mode string, m model.Message, conv model.Conversation, raw string) bool {
	switch mode {
	case "off":
		return false
	case "everyone":
	default:
		if !m.FromMe && !m.SenderIsContact && !slices.Contains(conv.ContactIDs, m.ParticipantID) {
			return false
		}
	}
	return m.ID != "" && !m.Local && linkInText(m.Text, raw)
}

// linkInText reports whether the link's host appears in the text (the page turns "example.com" into
// "https://example.com/", so the URL itself needn't be there).
func linkInText(text, raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host != "" && strings.Contains(strings.ToLower(text), host)
}

// findMessage finds the message with the given id in a list.
func findMessage(list []model.Message, id string) (model.Message, bool) {
	for _, m := range list {
		if m.ID == id {
			return m, true
		}
	}
	return model.Message{}, false
}

// LinkPreview fetches (once) and returns a link card for a link in a message, or null when the link has none or
// isn't allowed (previewPermitted).
func (a *App) LinkPreview(cid, msgID, raw string) (*LinkPreview, error) {
	conv, _ := a.store.Conversation(cid)
	msg, ok := findMessage(a.store.Messages(cid), msgID)
	if !ok || !previewPermitted(a.GetPrefs().LinkPreviews, msg, conv, raw) {
		return nil, nil
	}
	target := previewTarget(raw)
	if target == "" {
		return nil, nil
	}
	s := a.previews
	s.mu.Lock()
	e, ok := s.entries[target]
	if ok && e.done == nil && e.result == nil && time.Since(e.failedAt) > previewRetryAfter {
		ok = false // failed a while ago: try again
	}
	if !ok {
		e = &previewEntry{done: make(chan struct{})}
		s.entries[target] = e
		s.order = append(s.order, target)
		for len(s.order) > previewMaxEntries {
			delete(s.entries, s.order[0])
			s.order = s.order[1:]
		}
		s.mu.Unlock()
		a.fetchPreview(target, e)
		s.mu.Lock()
	}
	done := e.done
	s.mu.Unlock()
	if done != nil {
		<-done
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return e.result, nil
}

func (a *App) fetchPreview(target string, e *previewEntry) {
	s := a.previews
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	r, err := s.fetcher.Preview(ctx, target)
	var out *LinkPreview
	if err == nil {
		out = &LinkPreview{URL: r.URL, Title: r.Title, SiteName: r.SiteName, Host: r.Host}
		if r.Image != nil {
			out.Image = s.putImage(r.Image)
		}
		if r.Icon != nil {
			out.Icon = s.putImage(r.Icon)
		}
	}
	s.mu.Lock()
	e.result = out
	if out == nil {
		e.failedAt = time.Now()
	}
	close(e.done)
	e.done = nil
	s.mu.Unlock()
}

func (s *previewStore) putImage(img *linkpreview.Image) string {
	h := sha256.Sum256(img.Data)
	tok := hex.EncodeToString(h[:16])
	s.images.Put(tok, img.Data)
	s.mu.Lock()
	if len(s.mimes) > 4*previewMaxEntries {
		s.mimes = map[string]string{}
	}
	s.mimes[tok] = img.Mime
	s.mu.Unlock()
	return previewPathPrefix + tok
}

func (s *previewStore) image(tok string) ([]byte, string, bool) {
	data, ok := s.images.Get(tok)
	if !ok {
		return nil, "", false
	}
	s.mu.Lock()
	mt := s.mimes[tok]
	s.mu.Unlock()
	return data, mt, mt != ""
}
