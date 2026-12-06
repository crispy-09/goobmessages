package main

import (
	"os"
	"path/filepath"
	"testing"
)

func fakeLink(t *testing.T, script string) *Messages {
	dir := t.TempDir()
	bin := filepath.Join(dir, "fakelink")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	on := true
	return &Messages{gate: func() bool { return on }, linkBin: func() string { return bin }}
}

func TestGoobLinkOffByDefaultAndDial(t *testing.T) {
	m := &Messages{}
	if err := m.PhoneCall("+15550100"); err == nil {
		t.Fatal("must refuse while the switch is off")
	}
	m = fakeLink(t, `[ "$1" = "--dial" ] && [ "$2" = "+15550100" ] && exit 0; echo bad; exit 1`)
	if err := m.PhoneCall("+1 (555) 0100"); err != nil {
		t.Fatalf("digits are cleaned and passed: %v", err)
	}
	m = fakeLink(t, `echo "the phone isn't connected"; exit 1`)
	if err := m.PhoneCall("123"); err == nil || err.Error() != "the phone isn't connected" {
		t.Fatalf("GoobLink's message should reach the page: %v", err)
	}
}
