package main

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"
)

// The GoobLink hooks (switch "GoobLink" in Settings > General, off by default): a call button in a chat and
// "Picture from the phone's camera" in the attach menu. GoobMessages asks the GoobLink app, which holds the link to
// the phone, through its command line; the contract is written in docs/feedback.md for GoobLink's developer:
//
//	GoobLink --dial <number>   exit 0 once the phone has started the call; else a message on stdout, exit 1
//	GoobLink --photo           the phone opens its camera; exit 0 and the picture's path on stdout; else a message
//
// Neither is built in GoobLink yet. The command to run is the "gooblink" setting's path ("" looks for GoobLink on
// the PATH); it is never the installed legacy GoobLink.app.

func (m *Messages) gooblink(timeout time.Duration, args ...string) (string, error) {
	if m.gate == nil || !m.gate() {
		return "", errors.New("GoobLink is switched off in Settings")
	}
	bin := "GoobLink"
	if m.linkBin != nil {
		if p := m.linkBin(); p != "" {
			bin = p
		}
	}
	path, err := exec.LookPath(bin)
	if err != nil {
		return "", errors.New("GoobLink wasn't found; set its path in Settings")
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, args...).Output()
	text := strings.TrimSpace(string(out))
	if err != nil {
		if text == "" {
			text = "GoobLink couldn't do that"
		}
		return "", errors.New(text)
	}
	return text, nil
}

// PhoneCall makes the phone dial the number (through GoobLink).
func (m *Messages) PhoneCall(number string) error {
	n := strings.Map(func(r rune) rune {
		if r == '+' || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, number)
	if n == "" {
		return errors.New("this chat has no number to call")
	}
	_, err := m.gooblink(30*time.Second, "--dial", n)
	return err
}

// PhoneCamera has the phone take a picture (through GoobLink) and sends it to the chat.
func (m *Messages) PhoneCamera(cid string) error {
	path, err := m.gooblink(2*time.Minute, "--photo")
	if err != nil {
		return err
	}
	return m.b.SendFiles(cid, []string{path})
}
