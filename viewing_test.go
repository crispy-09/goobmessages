package main

import (
	"context"
	"fmt"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type viewBackend struct {
	Backend
	calls []string
}

func (v *viewBackend) SetViewing(cid string, focused bool) {
	v.calls = append(v.calls, fmt.Sprintf("%s/%v", cid, focused))
}

func (v *viewBackend) last() string { return v.calls[len(v.calls)-1] }

type namedWindow struct {
	application.Window
	name string
}

func (w namedWindow) Name() string { return w.name }

func from(name string) context.Context {
	return context.WithValue(context.Background(), application.WindowKey, application.Window(namedWindow{name: name}))
}

// The main window (or Go) sets the viewed chat; an unknown window can't.
func TestSetViewingFromMainWindow(t *testing.T) {
	b := &viewBackend{}
	m := &Messages{b: b}
	m.SetViewing(from(mainWindowName), "c1", true)
	m.SetViewing(context.Background(), "c2", true) // from Go
	m.SetViewing(from("other"), "c3", true)
	if len(b.calls) != 2 || b.calls[0] != "c1/true" || b.calls[1] != "c2/true" {
		t.Fatalf("calls %v", b.calls)
	}
}

// The panel's chat counts only while the panel is open: opening the panel views nothing, a chat shown in it is
// viewed (and so marked read), going back to the list or closing the panel hands the main window's state back, and a
// call that arrives after the panel closed is ignored.
func TestSetViewingFromPanelOnlyWhileShown(t *testing.T) {
	b := &viewBackend{}
	m := &Messages{b: b}
	m.SetViewing(from(mainWindowName), "main", false)

	m.SetViewing(from(panelWindowName), "p1", true) // panel hidden: ignored
	if len(b.calls) != 1 {
		t.Fatalf("hidden panel changed viewing: %v", b.calls)
	}
	m.setPanelShown(true)
	if b.last() != "main/false" {
		t.Fatalf("opening the panel viewed something: %v", b.calls)
	}
	m.SetViewing(from(panelWindowName), "p1", true)
	if b.last() != "p1/true" {
		t.Fatalf("panel chat not viewed: %v", b.calls)
	}
	m.SetViewing(from(mainWindowName), "main", false) // the main window lost focus meanwhile: the panel still wins
	if b.last() != "p1/true" {
		t.Fatalf("main window took over the open panel's chat: %v", b.calls)
	}
	m.SetViewing(from(panelWindowName), "", false) // back to the list
	if b.last() != "main/false" {
		t.Fatalf("list still viewing: %v", b.calls)
	}
	m.SetViewing(from(panelWindowName), "p2", true)
	m.setPanelShown(false)
	if b.last() != "main/false" {
		t.Fatalf("closed panel still viewing: %v", b.calls)
	}
	n := len(b.calls)
	m.SetViewing(from(panelWindowName), "p2", true) // late call after the panel closed
	if len(b.calls) != n {
		t.Fatalf("late panel call applied: %v", b.calls)
	}
	m.setPanelShown(true) // opening again starts at the list: p2 is not viewed
	if b.last() != "main/false" {
		t.Fatalf("reopened panel remembered its chat: %v", b.calls)
	}
}
