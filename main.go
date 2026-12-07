// GoobMessages: an SMS/RCS client for Google Messages on macOS, Windows and Linux. Started from GoobKit's app
// template (window with a sidebar and settings, a tray icon, on macOS a menu bar panel drawn with the same web UI).
// The messaging itself is in app.go (the real backend: libgm and the phone) and mock.go (a made-up one for
// development); the window talks to either through the Backend interface (backend.go).
package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"goobkit/theme"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/dock"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"goobmessages/internal/storage"
)

// Names a new app changes when it copies the template.
const (
	appName     = "GoobMessages"      // window title, tray tooltip and menu
	appID       = "dev.goob.messages" // reverse-DNS; the single-instance key. Match productIdentifier in build/config.yml
	appSettings = "GoobMessages"      // the settings folder's name in the user's config folder
)

// The windows' names: Messages.SetViewing tells by them where a call comes from.
const (
	mainWindowName  = "main"
	panelWindowName = "panel"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	startHidden := slices.Contains(os.Args[1:], "--hidden") // used by autostart: start in the tray

	// The development backend (mock.go) has its own settings folder and single-instance key, keeps no session, and
	// never touches the real app's files.
	folder, uniqueID, title := appSettings, appID, appName
	settings, err := NewSettings(folder)
	if err != nil {
		log.Fatal(err)
	}
	useMock := wantMock(os.Getenv("GOOBMESSAGES_BACKEND"), settings.String("backend", ""))
	if useMock {
		folder, uniqueID, title = appSettings+" mock", appID+".mock", appName+" (mock data)"
		if settings, err = NewSettings(folder); err != nil {
			log.Fatal(err)
		}
	} else {
		setupLogFile()
	}

	var app *application.App
	// The suite theme (GoobKit's contracts/theme.md): light or dark and the colour, shared by every Goob app.
	suiteTheme := theme.NewService(theme.Options{OnChange: func(s theme.State) {
		if app != nil {
			app.Event.Emit("goob:theme", s)
		}
	}})
	defer theme.Shutdown(suiteTheme)

	notifySvc := notifications.New()
	dockSvc := dock.New()
	var backend Backend
	if useMock {
		storage.UseSessionStore(&storage.MemorySession{})
		backend = NewMock(notifySvc)
	} else {
		useSystemSessionStore() // the login keychain on macOS
		backend = NewApp(notifySvc)
	}

	var mw *application.WebviewWindow
	convertHEICOn = func() bool { return settings.Bool("convertHeic", true) }
	sleepSummaryOn = func() bool { return settings.Bool("sleepSummary", true) }
	msgSvc := newMessages(backend, settingsDir(folder))
	msgSvc.gate = func() bool { return settings.Bool("gooblink", false) }
	msgSvc.linkBin = func() string { return settings.String("gooblinkPath", "") }
	var tray *Tray
	app = application.New(application.Options{
		Name:        appName,
		Description: "SMS and RCS client for Google Messages",
		Services: []application.Service{application.NewService(settings), application.NewService(msgSvc),
			application.NewService(suiteTheme), application.NewService(notifySvc), application.NewService(dockSvc)},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: mediaMiddleware(backend),
		},
		Mac: application.MacOptions{
			// The app keeps running in the menu bar / tray when its window is closed.
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: uniqueID,
			// Opening the app again brings its window forward instead of starting a second copy.
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { showMain(mw) },
		},
	})
	settings.app = app

	mw = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      mainWindowName,
		Title:     title,
		Width:     int(settings.Float("windowWidth", 1100)),
		Height:    int(settings.Float("windowHeight", 740)),
		MinWidth:  640,
		MinHeight: 440,
		Hidden:    startHidden,
		URL:       "/",
		// Transparent, so the page's own background shows from the first frame (no white flash in dark mode).
		BackgroundType: application.BackgroundTypeTransparent,
		EnableFileDrop: true,
		Mac: application.MacWindow{
			TitleBar:                application.MacTitleBarHiddenInset,
			InvisibleTitleBarHeight: 52,
		},
	})
	setMainWindow(mw)
	tray = setupTray(app, mw, settings, msgSvc.setPanelShown)

	// The Dock icon (macOS; General > "Show in the Dock", on by default). Off: the app lives in the menu bar and is
	// in the Dock only while its window is open. Without the menu bar icon the Dock icon stays, or there would be
	// no way back to the app.
	dockIcon = func(windowOpen bool) {
		setDockIcon(windowOpen || settings.Bool("dock", true) || !tray.Visible())
	}
	app.Event.On("settings:changed", func(e *application.CustomEvent) {
		if ch, ok := e.Data.(map[string]any); ok && (ch["key"] == "dock" || ch["key"] == "tray") {
			dockIcon(mw.IsVisible())
		}
	})
	rememberSize(mw, settings)

	// Files dropped on the window go to the page, which knows which chat is open.
	// They are remembered for a short while: SendFiles sends only files that came this way.
	mw.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		files := e.Context().DroppedFiles()
		msgSvc.grantFiles(files)
		app.Event.Emit("files:dropped", files)
	})

	// The unread count: window title, menu bar label, and the dock badge.
	var lastUnread atomic32
	// The dock service waits for the main thread (dispatch_sync), so a badge call made on the main thread ends
	// the program (SIGTRAP), and the real backend reports its state there while the services start. So: only
	// once the application runs, and never on the main thread.
	var running atomic.Bool
	badge := func(n int) {
		if !running.Load() {
			return
		}
		go func() {
			if settings.Bool("dockBadge", true) && n > 0 {
				_ = dockSvc.SetBadge(strconv.Itoa(n))
			} else {
				_ = dockSvc.RemoveBadge()
			}
		}()
	}
	refreshUnread := func(n int) {
		lastUnread.set(n)
		tray.SetUnread(n, settings.Bool("trayCount", true))
		badge(n)
	}
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		running.Store(true)
		dockIcon(!startHidden)
		badge(lastUnread.get())
		// GOOBMESSAGES_MOCK_PANEL=<conversation id>: the mock opens the menu bar panel at that chat (for checks);
		// with GOOBMESSAGES_MOCK_PANEL_TYPE=<text> it also types that text and Return there (mockprobe_darwin.go).
		if cid := os.Getenv("GOOBMESSAGES_MOCK_PANEL"); useMock && cid != "" {
			go func() {
				time.Sleep(3 * time.Second)
				if text := os.Getenv("GOOBMESSAGES_MOCK_PANEL_TYPE"); text != "" {
					mockPanelTypeCheck(tray, cid, text)
					return
				}
				tray.showPanelChat(cid)
			}()
		}
	})
	backend.SetOnUnread(refreshUnread)
	prev := settings.OnChange
	settings.OnChange = func(key string, value any) {
		if prev != nil {
			prev(key, value)
		}
		if key == "trayCount" || key == "dockBadge" {
			refreshUnread(lastUnread.get())
		}
	}

	// Closing the window hides it when "keep running" is on (notifications keep coming); otherwise it quits.
	mw.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		if backend.GetPrefs().KeepRunning {
			mw.Hide()
			dockIcon(false)
		} else {
			app.Quit()
		}
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// wantMock says whether to run the development backend: asked for by GOOBMESSAGES_BACKEND=mock or "backend":
// "mock" in the settings file, and allowed by the build (never in a release build, see mockgate_*.go).
func wantMock(env, setting string) bool {
	asked := env == "mock" || setting == "mock"
	if asked && !mockAllowed {
		log.Print("The mock backend is not available in a release build; using the real one")
	}
	return asked && mockAllowed
}

// mediaMiddleware serves the backend's attachments and link-card images (/media/…, /preview/…) to the page; every
// other path goes on to the page's own files.
func mediaMiddleware(b Backend) application.Middleware {
	return func(next http.Handler) http.Handler {
		media := b.MediaHandler()
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, mediaPathPrefix) || strings.HasPrefix(r.URL.Path, previewPathPrefix) {
				media.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

type atomic32 struct {
	mu sync.Mutex
	n  int
}

func (a *atomic32) set(n int) { a.mu.Lock(); a.n = n; a.mu.Unlock() }
func (a *atomic32) get() int  { a.mu.Lock(); defer a.mu.Unlock(); return a.n }

// rememberSize keeps the window's size in the settings (windowWidth, windowHeight), written a moment after the
// last resize, so the next start opens at the same size.
func rememberSize(w *application.WebviewWindow, settings *Settings) {
	var mu sync.Mutex
	var t *time.Timer
	w.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) {
		mu.Lock()
		defer mu.Unlock()
		if t != nil {
			t.Stop()
		}
		t = time.AfterFunc(600*time.Millisecond, func() {
			if w.IsMaximised() || w.IsFullscreen() || w.IsMinimised() {
				return
			}
			width, height := w.Size()
			if width > 0 && height > 0 {
				settings.set("windowWidth", float64(width), "go")
				settings.set("windowHeight", float64(height), "go")
			}
		})
	})
}

// dockIcon sets the Dock icon for the main window being open or not (set in main once the tray exists).
var dockIcon = func(windowOpen bool) {}

// showMain brings the main window forward from wherever it is (hidden, minimised, behind other windows).
func showMain(w *application.WebviewWindow) {
	if w == nil {
		return
	}
	dockIcon(true)
	application.InvokeAsync(func() {
		if w.IsMinimised() {
			w.UnMinimise()
		}
		w.Show().Focus()
		if runtime.GOOS == "darwin" {
			application.Get().Show() // also activates the app, so the window comes to the front
		}
	})
}
