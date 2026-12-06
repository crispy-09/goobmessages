package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

func heicToJPEG(data []byte) ([]byte, error) {
	dir, err := os.MkdirTemp("", "goobheic")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	in, out := filepath.Join(dir, "in.heic"), filepath.Join(dir, "out.jpg")
	if err := os.WriteFile(in, data, 0o600); err != nil {
		return nil, err
	}
	if b, err := exec.Command("/usr/bin/sips", "-s", "format", "jpeg", "-s", "formatOptions", "85", in, "--out", out).CombinedOutput(); err != nil {
		return nil, errors.New("sips: " + string(b))
	}
	return os.ReadFile(out)
}
