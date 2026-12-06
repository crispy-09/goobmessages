package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Send Later. A scheduled message waits in a file in the settings folder (encrypted, see setKey) and is sent by this program, so it goes
// out only while GoobMessages is running and connected (the phone has no timer for it). It is never sent on its own
// when it is late: one more than staleAfter overdue (the Mac slept, or the app was offline), one that came due
// during a sleep, and one that came due while the app was closed (however little it is overdue) are marked stale
// and the page asks. The scheduler works through the Backend interface, so the mock and the real backend behave
// the same.

// Scheduled is one waiting message.
type Scheduled struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	Text           string `json:"text"`
	ReplyTo        string `json:"replyTo"`
	At             int64  `json:"at"`    // unix milliseconds
	State          string `json:"state"` // waiting, sending, stale (overdue, asks), failed
	Error          string `json:"error,omitempty"`
}

const staleAfter = 10 * time.Minute

const (
	stateWaiting = "waiting"
	stateSending = "sending" // handed to the backend: it can't be edited or cancelled any more
	stateStale   = "stale"
	stateFailed  = "failed"
)

var errSending = errors.New("that message is being sent and can't be changed now")

type scheduler struct {
	b     Backend
	path  string
	mu    sync.Mutex
	items []Scheduled
	stop  chan struct{}
	now   func() time.Time
	// The file is encrypted with the message cache's key (AES-256-GCM, like internal/msgcache), handed over by the
	// backend through AccountHooks.Key once the keyring has given it. Until then (or with no keyring at all) the
	// messages live in memory only and the file is neither read nor written; unpairing deletes file and key.
	aead   cipher.AEAD
	loaded bool // the file has been read under the current key
}

const scheduledMagic = "GMS1" // file header: magic, 12-byte nonce, then the AES-GCM ciphertext of the JSON list

func newScheduler(b Backend, dir string) *scheduler {
	return &scheduler{b: b, path: filepath.Join(dir, "scheduled.json"), stop: make(chan struct{}), now: time.Now}
}

// setKey hands over the key (nil: it is gone, unpairing). fresh means it was just made: a file under an earlier key
// can never be read again and is deleted. The first key reads the file and adds what was scheduled before it came.
func (s *scheduler) setKey(key []byte, fresh bool) {
	var aead cipher.AEAD
	if key != nil {
		block, err := aes.NewCipher(key)
		if err == nil {
			aead, err = cipher.NewGCM(block)
		}
		if err != nil {
			log.Printf("Send Later: key rejected (%v); scheduled messages are kept in memory only", err)
			aead = nil
		}
	}
	s.mu.Lock()
	s.aead = aead
	if aead == nil {
		s.loaded = false
		s.mu.Unlock()
		return
	}
	if !s.loaded {
		s.loaded = true
		s.items = append(s.loadLocked(fresh), s.items...)
	}
	s.saveLocked()
	s.mu.Unlock()
	s.changed()
}

// loadLocked reads the file. Whatever came due while the app was closed is marked stale. One that can't be read
// is renamed to scheduled.json.bad (and logged, without its content), so it is never written over; under a fresh
// key it is deleted instead (it was encrypted under a key that is gone). A plain JSON file from an earlier version
// is read and then written back encrypted.
func (s *scheduler) loadLocked(fresh bool) []Scheduled {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil
	}
	plain := data
	if bytes.HasPrefix(data, []byte(scheduledMagic)) {
		if plain, err = s.openLocked(data); err != nil {
			if fresh {
				_ = os.Remove(s.path)
			} else {
				s.setAsideLocked("can't be decrypted with this key")
			}
			return nil
		}
	}
	var items []Scheduled
	if err := json.Unmarshal(plain, &items); err != nil {
		s.setAsideLocked("not valid JSON") // the parser's message quotes a character of the file: not logged
		return nil
	}
	now := s.now().UnixMilli()
	for i := range items {
		it := &items[i]
		// due while the app was closed: asks, however little it is overdue; one being sent when the app stopped
		// may or may not have gone out, so it asks too
		if (it.State == stateWaiting && it.At <= now) || it.State == stateSending {
			it.State = stateStale
		}
	}
	return items
}

func (s *scheduler) sealLocked(plain []byte) []byte {
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		panic(err) // crypto/rand doesn't fail on supported platforms
	}
	out := append([]byte(scheduledMagic), nonce...)
	return s.aead.Seal(out, nonce, plain, []byte(filepath.Base(s.path)))
}

func (s *scheduler) openLocked(sealed []byte) ([]byte, error) {
	n := len(scheduledMagic) + s.aead.NonceSize()
	if len(sealed) < n {
		return nil, errors.New("short file")
	}
	return s.aead.Open(nil, sealed[len(scheduledMagic):n], sealed[n:], []byte(filepath.Base(s.path)))
}

func (s *scheduler) setAsideLocked(why string) {
	if err := os.Rename(s.path, s.path+".bad"); err != nil {
		log.Printf("Send Later: %s can't be read (%s) nor moved aside (%v)", filepath.Base(s.path), why, err)
		return
	}
	log.Printf("Send Later: %s can't be read (%s); kept as %s.bad", filepath.Base(s.path), why, filepath.Base(s.path))
}

func (s *scheduler) start() { go s.loop() }

func (s *scheduler) close() {
	select {
	case <-s.stop:
	default:
		close(s.stop)
	}
}

func (s *scheduler) overdue(it Scheduled) bool {
	return s.now().Sub(time.UnixMilli(it.At)) > staleAfter
}

func (s *scheduler) loop() {
	const tick = 5 * time.Second
	t := time.NewTicker(tick)
	defer t.Stop()
	last := s.now()
	for {
		select {
		case <-s.stop:
			return
		case <-t.C:
		}
		now := s.now()
		woke := slept(now.Round(0).Sub(last.Round(0)), now.Sub(last))
		last = now
		s.fire(woke)
	}
}

// slept tells a sleep from a late tick. Over a sleep the wall clock runs on but the monotonic clock (which Go reads
// from a clock that stops while macOS or Linux sleep) does not; a tick that is merely late, because App Nap or timer
// coalescing held a hidden app back, moves both alike and must not turn due messages stale.
func slept(wallGap, monoGap time.Duration) bool {
	return wallGap-monoGap > 30*time.Second
}

// fire sends what is due, and marks stale what is far overdue. After a sleep, anything that came due during it is
// stale, however little it is overdue. What is sent is marked "sending" under the lock first, so an edit, a cancel
// or "Send now" in the meantime is refused instead of being lost.
func (s *scheduler) fire(woke bool) {
	st := s.b.GetStatus()
	ready := st.Phase == PhaseReady && !st.Inactive // not connected: it waits, and turns stale if that lasts
	s.mu.Lock()
	var due []Scheduled
	changed := false
	for i := range s.items {
		it := &s.items[i]
		if it.State != stateWaiting || s.now().UnixMilli() < it.At {
			continue
		}
		if s.overdue(*it) || woke {
			it.State = stateStale
			changed = true
			continue
		}
		if !ready {
			continue
		}
		it.State = stateSending
		changed = true
		due = append(due, *it)
	}
	if changed {
		s.saveLocked()
	}
	s.mu.Unlock()
	if changed {
		s.changed()
	}
	for _, it := range due {
		_ = s.deliver(it)
	}
}

// deliver sends an item already marked "sending": it is removed when sent, marked failed when not.
func (s *scheduler) deliver(it Scheduled) error {
	err := s.b.SendText(it.ConversationID, it.Text, it.ReplyTo)
	s.mu.Lock()
	if err != nil {
		if p := s.findLocked(it.ID); p != nil {
			p.State, p.Error = stateFailed, err.Error()
		}
	} else {
		s.removeLocked(it.ID)
	}
	s.saveLocked()
	s.mu.Unlock()
	s.changed()
	return err
}

func (s *scheduler) findLocked(id string) *Scheduled {
	for i := range s.items {
		if s.items[i].ID == id {
			return &s.items[i]
		}
	}
	return nil
}

func (s *scheduler) changed() { emit("scheduled:changed", nil) }

func (s *scheduler) removeLocked(id string) {
	for i := range s.items {
		if s.items[i].ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return
		}
	}
}

// saveLocked writes the list, encrypted; without a key nothing is written (memory only).
func (s *scheduler) saveLocked() {
	if s.aead == nil || !s.loaded {
		return
	}
	data, _ := json.Marshal(s.items)
	_ = os.MkdirAll(filepath.Dir(s.path), 0o700)
	tmp := s.path + ".tmp"
	if os.WriteFile(tmp, s.sealLocked(data), 0o600) == nil {
		_ = os.Rename(tmp, s.path)
	}
}

func (s *scheduler) add(cid, text, replyTo string, at int64) (Scheduled, error) {
	if text == "" {
		return Scheduled{}, errors.New("there is nothing to send")
	}
	if at <= s.now().UnixMilli() {
		return Scheduled{}, errors.New("pick a time in the future")
	}
	it := Scheduled{ID: fmt.Sprintf("s%d", s.now().UnixNano()), ConversationID: cid, Text: text, ReplyTo: replyTo, At: at, State: stateWaiting}
	s.mu.Lock()
	s.items = append(s.items, it)
	s.saveLocked()
	s.mu.Unlock()
	s.changed()
	return it, nil
}

func (s *scheduler) list(cid string) []Scheduled {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Scheduled{}
	for _, it := range s.items {
		if cid == "" || it.ConversationID == cid {
			out = append(out, it)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At < out[j].At })
	return out
}

func (s *scheduler) edit(id, text string, at int64) error {
	if text == "" || at <= s.now().UnixMilli() {
		return errors.New("a message and a time in the future are needed")
	}
	s.mu.Lock()
	p := s.findLocked(id)
	switch {
	case p == nil:
		s.mu.Unlock()
		return errors.New("that message is no longer scheduled")
	case p.State == stateSending:
		s.mu.Unlock()
		return errSending
	}
	p.Text, p.At, p.State, p.Error = text, at, stateWaiting, ""
	s.saveLocked()
	s.mu.Unlock()
	s.changed()
	return nil
}

// cancel deletes a waiting, stale or failed message; one being sent can't be stopped any more.
func (s *scheduler) cancel(id string) error {
	s.mu.Lock()
	if p := s.findLocked(id); p != nil && p.State == stateSending {
		s.mu.Unlock()
		return errSending
	}
	s.removeLocked(id)
	s.saveLocked()
	s.mu.Unlock()
	s.changed()
	return nil
}

// clear drops every scheduled message and deletes the file (signed out, or a new pairing: the conversation ids
// belong to the old account, and another account can use the same ones).
func (s *scheduler) clear() {
	s.mu.Lock()
	s.items = nil
	_ = os.Remove(s.path)
	s.mu.Unlock()
	s.changed()
}

// cancelConversation drops every message scheduled for a conversation (it was deleted or blocked). One already
// being sent can't be stopped; it is removed when the send finishes.
func (s *scheduler) cancelConversation(cid string) {
	s.mu.Lock()
	kept := s.items[:0]
	n := len(s.items)
	for _, it := range s.items {
		if it.ConversationID != cid || it.State == stateSending {
			kept = append(kept, it)
		}
	}
	s.items = kept
	changed := len(kept) != n
	if changed {
		s.saveLocked()
	}
	s.mu.Unlock()
	if changed {
		s.changed()
	}
}

// sendNow answers the question for a stale or failed message: yes, send it now. The item is claimed ("sending")
// under the lock, so a second call while the first is under way is refused instead of sending it twice.
func (s *scheduler) sendNow(id string) error {
	s.mu.Lock()
	p := s.findLocked(id)
	switch {
	case p == nil:
		s.mu.Unlock()
		return errors.New("that message is no longer scheduled")
	case p.State == stateSending:
		s.mu.Unlock()
		return errSending
	}
	p.State, p.Error = stateSending, ""
	it := *p
	s.saveLocked()
	s.mu.Unlock()
	s.changed()
	return s.deliver(it)
}
