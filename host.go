package main

import (
	"errors"
	"os"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// The few things the messaging side needs from the window system, behind plain functions so the backends don't
// import Wails types around the code.

// mainWindow is set by main() once the window exists.
var (
	mainWindowMu sync.Mutex
	mainWindow   *application.WebviewWindow
)

func setMainWindow(w *application.WebviewWindow) {
	mainWindowMu.Lock()
	mainWindow = w
	mainWindowMu.Unlock()
}
func getMainWindow() *application.WebviewWindow {
	mainWindowMu.Lock()
	defer mainWindowMu.Unlock()
	return mainWindow
}

// emit sends an event to every window.
func emit(name string, data any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(name, data)
	}
}

func showMainWindow() { showMain(getMainWindow()) }

func setWindowTitle(t string) {
	if w := getMainWindow(); w != nil {
		application.InvokeAsync(func() { w.SetTitle(t) })
	}
}

func hostQuit() {
	if app := application.Get(); app != nil {
		app.Quit()
	}
}

// openURL opens a link in the default browser (a variable so tests can watch it).
var openURL = func(u string) {
	if app := application.Get(); app != nil {
		_ = app.Browser.OpenURL(u)
	}
}

// pickFiles shows the system file picker for several files; no choice gives no files and no error.
func pickFiles(title string) ([]string, error) {
	app := application.Get()
	if app == nil {
		return nil, errors.New("no window")
	}
	return app.Dialog.OpenFile().SetTitle(title).CanChooseFiles(true).CanChooseDirectories(false).PromptForMultipleSelection()
}

// saveFileDialog asks where to save; "" if the user cancelled.
func saveFileDialog(title, name string) (string, error) {
	app := application.Get()
	if app == nil {
		return "", errors.New("no window")
	}
	p, err := app.Dialog.SaveFile().SetMessage(title).SetFilename(name).CanCreateDirectories(true).PromptForSingleSelection()
	if err != nil && errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return p, err
}
