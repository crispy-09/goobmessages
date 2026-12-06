//go:build !darwin

package main

// activateForKeyboard is needed only for the macOS menu bar panel (activate_darwin.go).
func activateForKeyboard() {}
