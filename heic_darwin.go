package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// sipsTimeout bounds one conversion: a hung sips would otherwise hold the send forever.
var sipsTimeout = time.Minute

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
	ctx, cancel := context.WithTimeout(context.Background(), sipsTimeout)
	defer cancel()
	if b, err := exec.CommandContext(ctx, "/usr/bin/sips", "-s", "format", "jpeg", "-s", "formatOptions", "85", in, "--out", out).CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return nil, errors.New("sips: timed out")
		}
		return nil, errors.New("sips: " + string(b))
	}
	return os.ReadFile(out)
}
