package main

import (
	"testing"
	"time"
)

type fakeSender struct {
	Backend
	sent  []string
	phase string
}

func (f *fakeSender) SendText(cid, text, replyTo string) error {
	f.sent = append(f.sent, cid+":"+text)
	return nil
}
func (f *fakeSender) GetStatus() Status { return Status{Phase: f.phase} }

func TestSchedulerSendsWhenDueAndConnected(t *testing.T) {
	f := &fakeSender{phase: PhaseReady}
	s := newScheduler(f, t.TempDir())
	now := time.Now()
	s.now = func() time.Time { return now }
	if _, err := s.add("c1", "hi", "", now.Add(time.Minute).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	s.fire(false)
	if len(f.sent) != 0 {
		t.Fatal("sent early")
	}
	now = now.Add(61 * time.Second)
	s.fire(false)
	if len(f.sent) != 1 || len(s.list("")) != 0 {
		t.Fatalf("sent=%v left=%v", f.sent, s.list(""))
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
	if len(f.sent) != 0 || s.list("")[0].State != "waiting" {
		t.Fatal("should wait while offline")
	}
	now = now.Add(11 * time.Minute)
	f.phase = PhaseReady
	s.fire(false)
	if len(f.sent) != 0 || s.list("")[0].State != "stale" {
		t.Fatalf("a long-overdue message must ask, not send: %v", s.list(""))
	}
	if err := s.sendNow(s.list("")[0].ID); err != nil || len(f.sent) != 1 {
		t.Fatal("send now should send")
	}
}

func TestSchedulerSleepMakesDueMessagesStaleAndSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	f := &fakeSender{phase: PhaseReady}
	s := newScheduler(f, dir)
	now := time.Now()
	s.now = func() time.Time { return now }
	s.add("c1", "a", "", now.Add(time.Minute).UnixMilli())
	now = now.Add(90 * time.Second)
	s.fire(true) // the clock jumped
	if s.list("")[0].State != "stale" || len(f.sent) != 0 {
		t.Fatal("after sleep a due message asks")
	}
	s2 := newScheduler(f, dir) // a restart reads it back
	if len(s2.list("")) != 1 {
		t.Fatal("not persisted")
	}
}
