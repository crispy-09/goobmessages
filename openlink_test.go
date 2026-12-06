package main

import "testing"

// Links from messages open through the Messages service, and only allow-listed ones (both backends).
func TestOpenLinkChecksTheLink(t *testing.T) {
	var opened []string
	prev := openURL
	openURL = func(u string) { opened = append(opened, u) }
	defer func() { openURL = prev }()
	m := newMessages(NewMock(nil), t.TempDir())
	m.OpenLink("https://example.com/a")
	m.OpenLink("javascript:alert(1)")
	m.OpenLink("file:///etc/passwd")
	if len(opened) != 1 || opened[0] != "https://example.com/a" {
		t.Fatalf("opened %v", opened)
	}
}
