package main

import (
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

// Send Later. A scheduled message waits in a file in the settings folder and is sent by this program, so it goes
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
}

func newScheduler(b Backend, dir string) *scheduler {
	s := &scheduler{b: b, path: filepath.Join(dir, "scheduled.json"), stop: make(chan struct{}), now: time.Now}
	s.loadLocked()
	return s
}

// loadLocked reads the file. One that can't be read is renamed to scheduled.json.bad (and logged, without its
// content), so it is never written over.
func (s *scheduler) loadLocked() {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return
	}
	var items []Scheduled
	if err := json.Unmarshal(data, &items); err != nil {
		s.setAsideLocked("not valid JSON") // the parser's message quotes a character of the file: not logged
		return
	}
	s.items = items
}

func (s *scheduler) setAsideLocked(why string) {
	if err := os.Rename(s.path, s.path+".bad"); err != nil {
		log.Printf("Send Later: %s can't be read (%s) nor moved aside (%v)", filepath.Base(s.path), why, err)
		return
	}
	log.Printf("Send Later: %s can't be read (%s); kept as %s.bad", filepath.Base(s.path), why, filepath.Base(s.path))
}

func (s *scheduler) start() {
	s.mu.Lock()
	s.markDueStaleLocked()
	s.saveLocked()
	s.mu.Unlock()
	go s.loop()
}

// markDueStaleLocked runs on start: whatever came due while the app was closed asks first, however little it is
// overdue, and one that was being sent when the app stopped may or may not have gone out, so it asks too.
func (s *scheduler) markDueStaleLocked() {
	now := s.now().UnixMilli()
	for i := range s.items {
		it := &s.items[i]
		if (it.State == stateWaiting && it.At <= now) || it.State == stateSending {
			it.State = stateStale
		}
	}
}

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
	last := s.now().Round(0)
	for {
		select {
		case <-s.stop:
			return
		case <-t.C:
		}
		now := s.now().Round(0)
		woke := now.Sub(last) > 4*tick // the clock jumped: the Mac slept
		last = now
		s.fire(woke)
	}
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

func (s *scheduler) saveLocked() {
	data, _ := json.MarshalIndent(s.items, "", " ")
	_ = os.MkdirAll(filepath.Dir(s.path), 0o700)
	tmp := s.path + ".tmp"
	if os.WriteFile(tmp, data, 0o600) == nil {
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
