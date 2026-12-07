package main

import (
	_ "embed"
	"fmt"
	"runtime"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Tray icons: a template image on macOS (drawn black, the menu bar tints it), a coloured one elsewhere.
//
//go:embed build/tray/tray-template.png
var trayTemplateIcon []byte

//go:embed build/tray/tray.png
var trayIcon []byte

const (
	panelWidth  = 360
	panelHeight = 480
)

// Tray is the menu bar / tray icon. On macOS a click opens the menu bar panel (a web view in an NSPanel) and a
// right-click opens the menu; on Windows and Linux a click shows the main window and the menu has the rest.
type Tray struct {
	app        *application.App
	tray       *application.SystemTray
	panel      *application.WebviewWindow // macOS only
	mainWindow *application.WebviewWindow
	visible    bool
}

// onPanel is told each time the menu bar panel is shown (true) or hidden (false): what it shows counts as viewed
// only while it is open (Messages.SetViewing).
func setupTray(app *application.App, mainWindow *application.WebviewWindow, settings *Settings, onPanel func(bool)) *Tray {
	t := &Tray{app: app, mainWindow: mainWindow}
	t.tray = app.SystemTray.New()
	t.tray.SetTooltip(appName)

	menu := app.NewMenu()
	menu.Add("Open " + appName).OnClick(func(*application.Context) { showMain(mainWindow) })
	menu.AddSeparator()
	menu.Add("Quit " + appName).OnClick(func(*application.Context) { app.Quit() })
	t.tray.SetMenu(menu)

	if runtime.GOOS == "darwin" {
		t.tray.SetTemplateIcon(trayTemplateIcon)
		t.panel = newPanel(app, onPanel)
		t.tray.AttachWindow(t.panel).WindowOffset(4)
		t.tray.OnClick(t.togglePanel)
		t.tray.OnRightClick(func() { t.tray.OpenMenu() })
	} else {
		t.tray.SetIcon(trayIcon)
		t.tray.OnClick(func() { showMain(mainWindow) })
	}
	if runtime.GOOS == "linux" {
		// The item's id and title (Wails would call it "Wails"); trays list and remember items by them. Not on
		// macOS, where a label is drawn beside the icon (the unread count).
		t.tray.SetLabel(appName)
	}

	// The panel asks for the main window (optionally at a pane) with this event.
	app.Event.On("panel:open-main", func(e *application.CustomEvent) {
		if t.panel != nil {
			t.panel.Hide()
		}
		showMain(mainWindow)
		if pane, ok := e.Data.(string); ok && pane != "" {
			mainWindow.EmitEvent("navigate", pane)
		}
	})
	app.Event.On("app:quit", func(*application.CustomEvent) { app.Quit() })

	// The "Show in menu bar" switch (key "tray", on by default).
	t.setVisible(settings.Bool("tray", true))
	app.Event.On("settings:changed", func(e *application.CustomEvent) {
		if ch, ok := e.Data.(map[string]any); ok && ch["key"] == "tray" {
			on, _ := ch["value"].(bool)
			t.setVisible(on)
		}
	})
	return t
}

// SetUnread shows the unread count beside the menu bar icon (macOS) and in the tooltip, when "Show the unread count"
// is on.
func (t *Tray) SetUnread(n int, show bool) {
	application.InvokeAsync(func() {
		tip := appName
		if n > 0 {
			tip = fmt.Sprintf("%s (%d unread)", appName, n)
		}
		t.tray.SetTooltip(tip)
		if runtime.GOOS == "darwin" {
			if n > 0 && show {
				t.tray.SetLabel(strconv.Itoa(n))
			} else {
				t.tray.SetLabel("")
			}
		}
	})
}

func (t *Tray) setVisible(on bool) {
	t.visible = on
	application.InvokeAsync(func() {
		if on {
			t.tray.Show()
		} else {
			if t.panel != nil {
				t.panel.Hide()
			}
			t.tray.Hide()
		}
	})
}

// Visible reports whether the icon is shown. Closing the main window keeps the app running only when it is: with no
// icon there would be no way back to the app. On Linux that also needs a tray on the desktop to show it.
func (t *Tray) Visible() bool { return t.visible && trayHostPresent() }

// togglePanel is a click on the menu bar icon: it closes the panel if it is open, else opens it.
func (t *Tray) togglePanel() {
	if t.panel.IsVisible() {
		t.panel.Hide()
		return
	}
	t.showPanel()
}

// showPanel places the panel under the icon, shows it, makes it key, and makes the app active. The panel is a
// non-activating NSPanel (it doesn't pull the main window forward), but a key panel in an app that is not active
// takes clicks only: key presses still go to the app that was active, so nothing could be typed in its search
// field, quick reply or chat. Activating here, right after the user's click on the icon, gives it the keyboard.
func (t *Tray) showPanel() {
	t.tray.ShowWindow()
	activateForKeyboard()
}

// showPanelChat opens the panel at a chat (macOS; used by the mock's GOOBMESSAGES_MOCK_PANEL, for checks).
func (t *Tray) showPanelChat(cid string) {
	if t.panel == nil {
		return
	}
	t.showPanel()
	time.Sleep(500 * time.Millisecond)
	t.panel.EmitEvent("panel:open-chat", cid)
}

// newPanel creates the menu bar panel once, hidden, so its page is already loaded when the icon is clicked: showing
// it is then only a window move and an order-front, with no page load in between.
func newPanel(app *application.App, onPanel func(bool)) *application.WebviewWindow {
	panel := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:            panelWindowName,
		Width:           panelWidth,
		Height:          panelHeight,
		URL:             "/#panel",
		Frameless:       true,
		Hidden:          true,
		DisableResize:   true,
		AlwaysOnTop:     true,
		HideOnFocusLost: true, // click-away closes it
		// Escape is handled by the page (lib/layers.js): it closes an open menu first and hides the panel only when
		// nothing else is open. Wails' HideOnEscape would hide the panel before the page saw the key.
		BackgroundType: application.BackgroundTypeTransparent,
		Mac: application.MacWindow{
			// An NSPanel that doesn't activate the app by itself. That alone leaves key presses with the app that
			// was active, so showPanel activates the app when the icon is clicked (see there).
			WindowClass:      application.MacWindowClassPanel,
			PanelPreferences: application.MacPanelPreferences{NonActivating: true},
			WindowLevel:      application.MacWindowLevelPopUpMenu,
			CollectionBehavior: application.MacWindowCollectionBehaviorCanJoinAllSpaces |
				application.MacWindowCollectionBehaviorFullScreenAuxiliary |
				application.MacWindowCollectionBehaviorTransient |
				application.MacWindowCollectionBehaviorIgnoresCycle,
			CornerRadius: 12,
		},
	})
	// Tell the page each time it is shown, so it can put focus in its first field.
	panel.OnWindowEvent(events.Common.WindowShow, func(*application.WindowEvent) {
		onPanel(true)
		panel.EmitEvent("panel:shown")
	})
	panel.OnWindowEvent(events.Common.WindowHide, func(*application.WindowEvent) { onPanel(false) })
	panel.OnWindowEvent(events.Common.WindowLostFocus, func(*application.WindowEvent) { onPanel(false) })
	return panel
}
