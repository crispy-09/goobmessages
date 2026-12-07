package main

import (
	"testing"

	"goobmessages/internal/model"
)

// The link-preview setting is enforced in Go: off fetches nothing, contacts only links from you or a saved
// contact, everyone any sender; the link must be in the message either way.
func TestPreviewPermitted(t *testing.T) {
	conv := model.Conversation{ID: "c", ContactIDs: []string{"p-saved"}}
	link := "https://example.com/a"
	mine := model.Message{ID: "1", FromMe: true, Text: "see example.com/a"}
	contact := model.Message{ID: "2", ParticipantID: "p-x", SenderIsContact: true, Text: "https://example.com/a"}
	inConv := model.Message{ID: "3", ParticipantID: "p-saved", Text: "https://example.com/a"}
	stranger := model.Message{ID: "4", ParticipantID: "p-stranger", Text: "https://example.com/a"}
	other := model.Message{ID: "5", FromMe: true, Text: "no link here"}
	local := model.Message{ID: "6", FromMe: true, Local: true, Text: "https://example.com/a"}
	cases := []struct {
		mode string
		m    model.Message
		want bool
	}{
		{"off", mine, false},
		{"off", contact, false},
		{"contacts", mine, true},
		{"contacts", contact, true},
		{"contacts", inConv, true},
		{"contacts", stranger, false},
		{"", stranger, false},        // an unknown or empty mode is "contacts"
		{"bogus", stranger, false},   // likewise
		{"everyone", stranger, true}, // the user chose it
		{"everyone", other, false},   // the link isn't in that message
		{"everyone", local, false},   // not sent yet
	}
	for _, c := range cases {
		if got := previewPermitted(c.mode, c.m, conv, link); got != c.want {
			t.Errorf("mode %q, message %s: %v, want %v", c.mode, c.m.ID, got, c.want)
		}
	}
}

// Through the bound service with the mock backend: a stranger's link gets no card under the default setting,
// a contact's does, and a message or chat the backend doesn't know gets none.
func TestLinkPreviewRefusedForStrangerByDefault(t *testing.T) {
	mock := NewMock(nil)
	mock.convs["c-test"] = &mconv{made: true, loaded: 2,
		c: model.Conversation{ID: "c-test", ContactIDs: []string{"p-friend"}},
		msgs: []model.Message{
			{ID: "m-1", ConversationID: "c-test", ParticipantID: "p-stranger", Text: "https://example.com/x"},
			{ID: "m-2", ConversationID: "c-test", ParticipantID: "p-friend", Text: "https://example.com/x"},
		}}
	m := newMessages(mock, t.TempDir())
	if p, _ := m.LinkPreview("c-test", "m-1", "https://example.com/x"); p != nil {
		t.Error("a stranger's link was previewed with the default setting")
	}
	if p, _ := m.LinkPreview("c-test", "m-2", "https://example.com/x"); p == nil {
		t.Error("a contact's link was not previewed")
	}
	if p, _ := m.LinkPreview("c-test", "m-2", "https://example.org/other"); p != nil {
		t.Error("a link that isn't in the message was previewed")
	}
	if p, _ := m.LinkPreview("c-none", "m-2", "https://example.com/x"); p != nil {
		t.Error("a message the backend doesn't have was previewed")
	}
	prefs := mock.GetPrefs()
	prefs.LinkPreviews = "everyone"
	mock.SetPrefs(prefs)
	if p, _ := m.LinkPreview("c-test", "m-1", "https://example.com/x"); p == nil {
		t.Error("with everyone, a stranger's link was not previewed")
	}
	prefs.LinkPreviews = "off"
	mock.SetPrefs(prefs)
	if p, _ := m.LinkPreview("c-test", "m-2", "https://example.com/x"); p != nil {
		t.Error("with off, a link was previewed")
	}
}
