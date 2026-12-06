package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"
)

// fakeSender records what it sends. With gate set, each SendText reports on started and then waits for gate.
type fakeSender struct {
	Backend
	mu      sync.Mutex
	sent    []string
	phase   string
	gate    chan struct{}
	started chan struct{}
}

func (f *fakeSender) SendText(cid, text, replyTo string) error {
	if f.gate != nil {
		f.started <- struct{}{}
		<-f.gate
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, cid+":"+text)
	return nil
}
func (f *fakeSender) GetStatus() Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return Status{Phase: f.phase}
}
func (f *fakeSender) sentList() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.sent...)
}
func (f *fakeSender) setPhase(p string) { f.mu.Lock(); f.phase = p; f.mu.Unlock() }

var testKey = bytes.Repeat([]byte{7}, 32)

// keyed returns a scheduler that has its key, as after the keyring has answered.
func keyed(b Backend, dir string, now func() time.Time) *scheduler {
	s := newScheduler(b, dir)
	if now != nil {
		s.now = now
	}
	s.setKey(testKey, false)
	return s
}

func gatedSender() *fakeSender {
	return &fakeSender{phase: PhaseReady, gate: make(chan struct{}), started: make(chan struct{}, 4)}
}

func TestSchedulerSendsWhenDueAndConnected(t *testing.T) {
	f := &fakeSender{phase: PhaseReady}
	s := newScheduler(f, t.TempDir())
	now := time.Now()
	s.now = func() time.Time { return now }
	if _, err := s.add("c1", "hi", "", now.Add(time.Minute).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	s.fire(false)
	if len(f.sentList()) != 0 {
		t.Fatal("sent early")
	}
	now = now.Add(61 * time.Second)
	s.fire(false)
	if len(f.sentList()) != 1 || len(s.list("")) != 0 {
		t.Fatalf("sent=%v left=%v", f.sentList(), s.list(""))
	}
}

func TestSchedulerWaitsWhenNotConnectedThenAsks(t *testing.T) {
	f := &fakeSender{phase: PhaseConnecting}
	s := newScheduler(f, t.TempDir())
	now := time.Now()
	s.now = func() time.Time { return now }
	s.add("c1", "hi", "", now.Add(time.Minute).UnixMilli())
	now = now.Add(2 * time.Minute)
	s.fire(false)
	if len(f.sentList()) != 0 || s.list("")[0].State != "waiting" {
		t.Fatal("should wait while offline")
	}
	now = now.Add(11 * time.Minute)
	f.setPhase(PhaseReady)
	s.fire(false)
	if len(f.sentList()) != 0 || s.list("")[0].State != "stale" {
		t.Fatalf("a long-overdue message must ask, not send: %v", s.list(""))
	}
	if err := s.sendNow(s.list("")[0].ID); err != nil || len(f.sentList()) != 1 {
		t.Fatal("send now should send")
	}
}

func TestSchedulerSleepMakesDueMessagesStaleAndSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	f := &fakeSender{phase: PhaseReady}
	now := time.Now()
	s := keyed(f, dir, func() time.Time { return now })
	s.add("c1", "a", "", now.Add(time.Minute).UnixMilli())
	now = now.Add(90 * time.Second)
	s.fire(true) // the clock jumped
	if s.list("")[0].State != "stale" || len(f.sentList()) != 0 {
		t.Fatal("after sleep a due message asks")
	}
	s2 := keyed(f, dir, nil) // a restart reads it back
	if len(s2.list("")) != 1 {
		t.Fatal("not persisted")
	}
}

// Editing or cancelling a message while it is being sent is refused (it can no longer be changed), and the list
// says it is being sent.
func TestSchedulerEditAndCancelRefusedWhileSending(t *testing.T) {
	f := gatedSender()
	s := newScheduler(f, t.TempDir())
	now := time.Now()
	var mu sync.Mutex
	s.now = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	it, _ := s.add("c1", "old", "", now.Add(time.Minute).UnixMilli())
	mu.Lock()
	now = now.Add(61 * time.Second)
	mu.Unlock()
	done := make(chan struct{})
	go func() { s.fire(false); close(done) }()
	<-f.started
	if got := s.list("")[0].State; got != "sending" {
		t.Fatalf("state while sending = %q", got)
	}
	if err := s.edit(it.ID, "new", now.Add(time.Hour).UnixMilli()); err == nil {
		t.Fatal("edit during a send must fail")
	}
	if err := s.cancel(it.ID); err == nil {
		t.Fatal("cancel during a send must fail")
	}
	close(f.gate)
	<-done
	if got := f.sentList(); len(got) != 1 || got[0] != "c1:old" {
		t.Fatalf("sent %v", got)
	}
	if len(s.list("")) != 0 {
		t.Fatal("a sent message stays listed")
	}
}

// Two "Send now" calls at once send the message once; the second is refused.
func TestSchedulerSendNowOnce(t *testing.T) {
	f := gatedSender()
	s := newScheduler(f, t.TempDir())
	now := time.Now()
	s.now = func() time.Time { return now }
	it, _ := s.add("c1", "hi", "", now.Add(time.Minute).UnixMilli())
	first := make(chan error)
	go func() { first <- s.sendNow(it.ID) }()
	<-f.started
	second := make(chan error, 1)
	go func() { second <- s.sendNow(it.ID) }()
	select {
	case err := <-second:
		if err == nil {
			t.Fatal("a second Send now must be refused")
		}
	case <-f.started:
		t.Fatal("sent twice")
	case <-time.After(2 * time.Second):
		t.Fatal("second Send now neither refused nor sent")
	}
	close(f.gate)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	if got := f.sentList(); len(got) != 1 {
		t.Fatalf("sent %v", got)
	}
}

// A message that came due while the app was closed asks first, however little it is overdue.
func TestSchedulerDueWhileClosedAsks(t *testing.T) {
	dir := t.TempDir()
	f := &fakeSender{phase: PhaseReady}
	now := time.Now()
	s := keyed(f, dir, func() time.Time { return now })
	s.add("c1", "hi", "", now.Add(time.Minute).UnixMilli())
	later := now.Add(2 * time.Minute) // 1 minute overdue at the next start
	s2 := keyed(f, dir, func() time.Time { return later })
	s2.fire(false)
	if len(f.sentList()) != 0 || s2.list("")[0].State != "stale" {
		t.Fatalf("sent=%v items=%v", f.sentList(), s2.list(""))
	}
}

// A damaged file is kept aside as scheduled.json.bad, never written over.
func TestSchedulerKeepsDamagedFileAside(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "scheduled.json")
	if err := os.WriteFile(path, []byte("[{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := &fakeSender{phase: PhaseReady}
	s := keyed(f, dir, nil)
	if _, err := s.add("c1", "hi", "", time.Now().Add(time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	bad, err := os.ReadFile(path + ".bad")
	if err != nil || string(bad) != "[{not json" {
		t.Fatalf("damaged file not kept: %q %v", bad, err)
	}
}

type convBackend struct {
	fakeSender
	deleteErr error
}

func (c *convBackend) DeleteConversation(cid string) error             { return c.deleteErr }
func (c *convBackend) BlockConversation(cid string, report bool) error { return c.deleteErr }

// Blocking or deleting a conversation cancels what was scheduled for it (it could no longer be seen there).
func TestBlockAndDeleteCancelScheduled(t *testing.T) {
	b := &convBackend{fakeSender: fakeSender{phase: PhaseReady}}
	m := &Messages{b: b, sched: newScheduler(b, t.TempDir())}
	at := time.Now().Add(time.Hour).UnixMilli()
	for _, cid := range []string{"c1", "c2", "c3"} {
		if _, err := m.ScheduleText(cid, "hi", "", at); err != nil {
			t.Fatal(err)
		}
	}
	if err := m.DeleteConversation("c1"); err != nil {
		t.Fatal(err)
	}
	if err := m.BlockConversation("c2", false); err != nil {
		t.Fatal(err)
	}
	left := m.Scheduled("")
	if len(left) != 1 || left[0].ConversationID != "c3" {
		t.Fatalf("left %v", left)
	}
	b.deleteErr = errSending // a failed delete keeps them
	_ = m.DeleteConversation("c3")
	if len(m.Scheduled("")) != 1 {
		t.Fatal("a failed delete must keep the scheduled messages")
	}
}

// Signing out drops what was scheduled and deletes the file, so a later account never gets it.
func TestLogoutClearsScheduled(t *testing.T) {
	dir := t.TempDir()
	m := newMessages(NewMock(nil), dir)
	m.sched.setKey(testKey, false)
	if _, err := m.ScheduleText("c1", "hi", "", time.Now().Add(time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "scheduled.json")); err != nil {
		t.Fatal(err)
	}
	m.Logout()
	if len(m.Scheduled("")) != 0 {
		t.Fatal("still scheduled after signing out")
	}
	if _, err := os.Stat(filepath.Join(dir, "scheduled.json")); !os.IsNotExist(err) {
		t.Fatalf("file left behind: %v", err)
	}
}

// The file is encrypted: the text is not in it, it reads back with the key, not with another one.
func TestSchedulerFileIsEncrypted(t *testing.T) {
	dir := t.TempDir()
	f := &fakeSender{phase: PhaseReady}
	s := keyed(f, dir, nil)
	if _, err := s.add("conv-secret", "a very private text", "", time.Now().Add(time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "scheduled.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("private")) || bytes.Contains(data, []byte("conv-secret")) {
		t.Fatal("scheduled.json holds plain text")
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", info.Mode().Perm())
	}
	if got := keyed(f, dir, nil).list(""); len(got) != 1 || got[0].Text != "a very private text" {
		t.Fatalf("read back %v", got)
	}
	// another key, not fresh: kept aside, never written over
	other := newScheduler(f, dir)
	other.setKey(bytes.Repeat([]byte{9}, 32), false)
	if len(other.list("")) != 0 {
		t.Fatal("read with the wrong key")
	}
	if _, err := os.Stat(path + ".bad"); err != nil {
		t.Fatal("unreadable file not kept aside")
	}
}

// Under a fresh key (the old one is gone) an old file is deleted; without a key nothing is written.
func TestSchedulerFreshKeyAndNoKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "scheduled.json")
	f := &fakeSender{phase: PhaseReady}
	keyed(f, dir, nil).add("c1", "hi", "", time.Now().Add(time.Hour).UnixMilli())
	s := newScheduler(f, dir)
	if _, err := s.add("c2", "before the key", "", time.Now().Add(time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); bytes.Contains(data, []byte("before the key")) {
		t.Fatal("written without a key")
	}
	s.setKey(bytes.Repeat([]byte{9}, 32), true)
	if _, err := os.Stat(path + ".bad"); err == nil {
		t.Fatal("a file under a deleted key is kept aside instead of deleted")
	}
	if got := s.list(""); len(got) != 1 || got[0].ConversationID != "c2" {
		t.Fatalf("items %v", got)
	}
	s.setKey(nil, false) // unpairing: the key is gone, nothing more is written with it
	s.add("c3", "after", "", time.Now().Add(time.Hour).UnixMilli())
	if got := newSchedulerWith(f, dir, bytes.Repeat([]byte{9}, 32)).list(""); len(got) != 1 {
		t.Fatalf("written after the key was dropped: %v", got)
	}
}

func newSchedulerWith(b Backend, dir string, key []byte) *scheduler {
	s := newScheduler(b, dir)
	s.setKey(key, false)
	return s
}

// A plain file from the version before encryption is read once and written back encrypted.
func TestSchedulerMigratesPlainFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "scheduled.json")
	at := time.Now().Add(time.Hour).UnixMilli()
	plain := `[{"id":"s1","conversationId":"c1","text":"old plain","replyTo":"","at":` + strconv.FormatInt(at, 10) + `,"state":"waiting"}]`
	if err := os.WriteFile(path, []byte(plain), 0o600); err != nil {
		t.Fatal(err)
	}
	s := keyed(&fakeSender{phase: PhaseReady}, dir, nil)
	if got := s.list(""); len(got) != 1 || got[0].Text != "old plain" || got[0].State != "waiting" {
		t.Fatalf("items %v", got)
	}
	if data, _ := os.ReadFile(path); bytes.Contains(data, []byte("old plain")) {
		t.Fatal("not written back encrypted")
	}
}

// A tick held back by App Nap is not a sleep; a wall-clock jump the monotonic clock didn't see is.
func TestLateTickIsNotSleep(t *testing.T) {
	if slept(5*time.Minute, 5*time.Minute) {
		t.Fatal("a late tick counted as a sleep")
	}
	if !slept(2*time.Hour, 5*time.Second) {
		t.Fatal("a sleep was missed")
	}
}
