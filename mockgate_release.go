//go:build production && !mock

package main

// mockAllowed: a release build never runs the made-up backend, whatever the environment or the settings file say.
const mockAllowed = false
