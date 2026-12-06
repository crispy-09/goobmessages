//go:build !darwin

package main

// On Linux and Windows the session stays in an owner-only file in the settings folder (internal/storage).
func useSystemSessionStore() {}
