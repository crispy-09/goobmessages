package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestIsHEIC(t *testing.T) {
	if !isHEIC("a.HEIC", nil) || isHEIC("a.jpg", []byte("xxxx")) {
		t.Fatal("by name")
	}
	if !isHEIC("noext", append([]byte{0, 0, 0, 24}, []byte("ftypheic")...)) {
		t.Fatal("by header")
	}
}

func TestHEICBecomesJPEG(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	dir := t.TempDir()
	// a one-colour picture made by the system itself, converted to HEIC, then back through our path
	png := filepath.Join(dir, "a.png")
	rawPNG := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x08\x00\x00\x00\x08\x08\x02\x00\x00\x00Q\xb3\xa6\xe7\x00\x00\x00\x14IDAT\x08\xd7c\xf8\xcf\xc0\x00\x03\x03\x03\x03\x03\x03\x00\x00\x15\x00\x03\xd8\xd1\x9f\x17\x00\x00\x00\x00IEND\xaeB`\x82")
	_ = os.WriteFile(png, rawPNG, 0o600)
	heic := filepath.Join(dir, "a.heic")
	if out, err := exec.Command("/usr/bin/sips", "-s", "format", "heic", png, "--out", heic).CombinedOutput(); err != nil {
		t.Skipf("this Mac can't make a HEIC: %s", out)
	}
	data, _ := os.ReadFile(heic)
	name, mime, jpg := attachmentForSend("IMG_1.HEIC", "", data)
	if name != "IMG_1.jpg" || mime != "image/jpeg" || !bytes.HasPrefix(jpg, []byte{0xff, 0xd8}) {
		t.Fatalf("got %s %s %d bytes", name, mime, len(jpg))
	}
}
