package main

import (
	"context"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type viewBackend struct {
	Backend
	calls []string
}

func (v *viewBackend) SetViewing(cid string, focused bool) { v.calls = append(v.calls, cid) }

type namedWindow struct {
	application.Window
	name string
}

func (w namedWindow) Name() string { return w.name }

// Only the main window decides which chat is being viewed; the menu bar panel's calls are ignored.
func TestSetViewingOnlyFromMainWindow(t *testing.T) {
	b := &viewBackend{}
	m := &Messages{b: b}
	from := func(name string) context.Context {
		return context.WithValue(context.Background(), application.WindowKey, application.Window(namedWindow{name: name}))
	}
	m.SetViewing(from("panel"), "", false)
	m.SetViewing(from(mainWindowName), "c1", true)
	m.SetViewing(context.Background(), "c2", true) // from Go
	if len(b.calls) != 2 || b.calls[0] != "c1" || b.calls[1] != "c2" {
		t.Fatalf("calls %v", b.calls)
	}
}
