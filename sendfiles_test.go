package main

import (
	"testing"
	"time"

	"goobmessages/internal/model"
)

func mockWithChat(t *testing.T) (*Mock, *Messages, func() int) {
	mock := NewMock(nil)
	mock.convs["c-test"] = &mconv{made: true, c: model.Conversation{ID: "c-test"}, msgs: []model.Message{}}
	sent := func() int {
		mock.mu.Lock()
		defer mock.mu.Unlock()
		return len(mock.convs["c-test"].msgs)
	}
	return mock, newMessages(mock, t.TempDir()), sent
}

// SendFiles sends only files the drop handler handed out, each once and only for a short while; a path the page
// names by itself is refused, and refuses the whole call.
func TestSendFilesOnlyGrantedPaths(t *testing.T) {
	_, m, sent := mockWithChat(t)
	if err := m.SendFiles("c-test", []string{"/etc/passwd"}); err == nil || sent() != 0 {
		t.Fatal("a path that was never dropped was sent")
	}
	m.grantFiles([]string{"/tmp/dropped/a.png", "/tmp/dropped/b.pdf"})
	if err := m.SendFiles("c-test", []string{"/tmp/dropped/a.png", "/etc/passwd"}); err == nil || sent() != 0 {
		t.Fatal("a mix of dropped and other paths was sent")
	}
	if err := m.SendFiles("c-test", []string{"/tmp/dropped/a.png", "/tmp/dropped/../dropped/b.pdf"}); err != nil || sent() != 2 {
		t.Fatalf("dropped files weren't sent: %v, %d sent", err, sent())
	}
	if err := m.SendFiles("c-test", []string{"/tmp/dropped/a.png"}); err == nil || sent() != 2 {
		t.Fatal("a dropped file was sent twice from one drop")
	}
	m.grantFiles([]string{"/tmp/dropped/c.png"})
	m.grantMu.Lock()
	m.granted["/tmp/dropped/c.png"] = time.Now().Add(-time.Second)
	m.grantMu.Unlock()
	if err := m.SendFiles("c-test", []string{"/tmp/dropped/c.png"}); err == nil || sent() != 2 {
		t.Fatal("an expired drop was sent")
	}
}

func TestCheckRecipients(t *testing.T) {
	good := [][]string{{"+1 (555) 555-0100"}, {"5555550100", "+44 20 7946 0000"}, {"12345"}, {"someone@example.com"}, {" 555 ", ""}}
	for _, n := range good {
		if err := checkRecipients(n); err != nil {
			t.Errorf("%q refused: %v", n, err)
		}
	}
	bad := [][]string{{"12"}, {"call me"}, {"555\x00123"}, {"<script>"}, {"555-0100; rm"}, {string(make([]byte, 101))}}
	for _, n := range bad {
		if err := checkRecipients(n); err == nil {
			t.Errorf("%q accepted", n)
		}
	}
	many := make([]string, maxRecipients+1)
	for i := range many {
		many[i] = "5555550100"
	}
	if checkRecipients(many) == nil {
		t.Error("too many recipients accepted")
	}
}
