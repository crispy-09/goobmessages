// Package storage persists the paired session and user preferences in the per-user config directory
// (~/.config/GoobMessages on Linux, %AppData%\GoobMessages on Windows, ~/Library/Application Support/GoobMessages on macOS). Files are written atomically with
// owner-only permissions. This package writes no message content; the two things that do keep message text on disk
// encrypt it with the message cache key from the OS keyring: the message cache (internal/msgcache, in the user's
// cache folder) and Send Later (scheduler.go, scheduled.json in this folder). Unpairing deletes both and the key.
package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/google/uuid"
	"go.mau.fi/mautrix-gmessages/pkg/libgm"
)

const appDir = "GoobMessages"

func dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	d := filepath.Join(base, appDir)
	return d, os.MkdirAll(d, 0o700)
}

func writeAtomic(name string, data []byte) error {
	d, err := dir()
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(d, "."+name+".*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	// CreateTemp creates the file 0600 on Unix; on Windows the per-user AppData ACL protects it.
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(d, name))
}

func read(name string) ([]byte, error) {
	d, err := dir()
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(d, name))
}

// Session is everything needed to resume without re-pairing.
type Session struct {
	Auth *libgm.AuthData `json:"auth"`
}

var sessionMu sync.Mutex

// SessionStore is where the paired session lives. On macOS it is the login keychain (internal/keychain, set up in
// main.go); on Linux and Windows a 0600 file in the settings folder (a credential store on those systems can't
// hold a session of this size reliably); with the development backend, memory only.
type SessionStore interface {
	Get() ([]byte, error)
	Set([]byte) error
	Delete() error
}

var sessionStore SessionStore = fileSession{}

// UseSessionStore chooses where the session is kept (call once, before the app starts).
func UseSessionStore(s SessionStore) { sessionStore = s }

type fileSession struct{}

func (fileSession) Get() ([]byte, error) { return read("session.json") }
func (fileSession) Set(b []byte) error   { return writeAtomic("session.json", b) }
func (fileSession) Delete() error {
	d, err := dir()
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(d, "session.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// MemorySession keeps the session only while the app runs.
type MemorySession struct {
	mu sync.Mutex
	b  []byte
}

func (m *MemorySession) Get() ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.b == nil {
		return nil, os.ErrNotExist
	}
	return m.b, nil
}
func (m *MemorySession) Set(b []byte) error {
	m.mu.Lock()
	m.b = append([]byte(nil), b...)
	m.mu.Unlock()
	return nil
}
func (m *MemorySession) Delete() error { m.mu.Lock(); m.b = nil; m.mu.Unlock(); return nil }

func LoadSession() (*libgm.AuthData, error) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	b, err := sessionStore.Get()
	if err != nil {
		return nil, err
	}
	var s Session
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	if s.Auth == nil || s.Auth.Mobile == nil || s.Auth.Browser == nil {
		return nil, errors.New("session is not paired")
	}
	if s.Auth.IsGoogleAccount() && (!s.Auth.HasCookies() || s.Auth.PairingID == uuid.Nil) {
		return nil, errors.New("google session is incomplete")
	}
	return s.Auth, nil
}

func SaveSession(a *libgm.AuthData) error {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	b, err := json.Marshal(Session{Auth: a})
	if err != nil {
		return err
	}
	return sessionStore.Set(b)
}

func DeleteSession() error {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	return sessionStore.Delete()
}

// Prefs are user settings shown in the Settings sheet.
type Prefs struct {
	Notifications bool            `json:"notifications"`
	Previews      bool            `json:"previews"`
	KeepRunning   bool            `json:"keepRunning"` // closing the window hides it
	EnterToSend   bool            `json:"enterToSend"`
	HiddenAlerts  map[string]bool `json:"hiddenAlerts"`
	// Pins are local pin/unpin choices per conversation (true = pinned, false = unpinned even if the phone pins
	// it). Google's pin RPC isn't known, so pins live on this computer only.
	Pins map[string]bool `json:"pins"`
	// LinkPreviews: "everyone", "contacts" (links from saved contacts and from you) or "off".
	LinkPreviews string `json:"linkPreviews"`
}

func DefaultPrefs() Prefs {
	return Prefs{Notifications: true, Previews: true, KeepRunning: true, EnterToSend: true,
		HiddenAlerts: map[string]bool{}, Pins: map[string]bool{}, LinkPreviews: "contacts"}
}

func LoadPrefs() Prefs {
	p := DefaultPrefs()
	if b, err := read("prefs.json"); err == nil {
		_ = json.Unmarshal(b, &p)
	}
	if p.HiddenAlerts == nil {
		p.HiddenAlerts = map[string]bool{}
	}
	if p.Pins == nil {
		p.Pins = map[string]bool{}
	}
	switch p.LinkPreviews {
	case "everyone", "contacts", "off":
	default:
		p.LinkPreviews = "contacts"
	}
	return p
}

func SavePrefs(p Prefs) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic("prefs.json", b)
}

// ThemePath is an optional user stylesheet (e.g. generated by matugen) that overrides the UI's color variables.
func ThemePath() (string, error) {
	d, err := dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "theme.css"), nil
}
