package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// Quick changes from several callers must leave the file holding the same value as memory: the last one stored.
func TestSetKeepsFileInStepWithMemory(t *testing.T) {
	for round := 0; round < 20; round++ {
		s := &Settings{path: filepath.Join(t.TempDir(), "settings.json"), values: map[string]any{}}
		var wg sync.WaitGroup
		for i := 0; i < 50; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				if err := s.set("n", float64(i), "test"); err != nil {
					t.Error(err)
				}
			}(i)
		}
		wg.Wait()
		data, err := os.ReadFile(s.path)
		if err != nil {
			t.Fatal(err)
		}
		var onDisk map[string]any
		if err := json.Unmarshal(data, &onDisk); err != nil {
			t.Fatal(err)
		}
		if onDisk["n"] != s.All()["n"] {
			t.Fatalf("round %d: file has %v, memory has %v", round, onDisk["n"], s.All()["n"])
		}
		info, _ := os.Stat(s.path)
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("mode %v", info.Mode().Perm())
		}
	}
}

// The page may store only its own settings, with values of the right kind, and the GoobLink command only as a
// file named GoobLink.
func TestPageSetIsAllowListed(t *testing.T) {
	s := &Settings{path: filepath.Join(t.TempDir(), "settings.json"), values: map[string]any{}}
	ok := []struct {
		k string
		v any
	}{{"sendLater", false}, {"sidebarWidth", float64(300)}, {"gooblinkPath", ""}, {"gooblinkPath", "/opt/bin/GoobLink"}, {"gooblinkPath", `C:\\Tools\\gooblink.exe`}}
	for _, c := range ok {
		if err := s.Set(c.k, c.v, "t"); err != nil {
			t.Errorf("Set(%q, %v): %v", c.k, c.v, err)
		}
	}
	bad := []struct {
		k string
		v any
	}{{"backend", "mock"}, {"windowWidth", float64(10)}, {"sendLater", "yes"}, {"gooblinkPath", "/bin/sh"}, {"gooblinkPath", true}}
	for _, c := range bad {
		if err := s.Set(c.k, c.v, "t"); err == nil {
			t.Errorf("Set(%q, %v) was accepted", c.k, c.v)
		}
	}
	if s.String("backend", "") != "" || s.String("gooblinkPath", "") == "/bin/sh" {
		t.Fatal("a refused value was stored")
	}
}
