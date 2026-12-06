//go:build !production || mock

package main

// mockAllowed: a development build (no production tag), or one built with the mock tag on purpose
// (wails3 package EXTRA_TAGS=mock), may run the made-up backend.
const mockAllowed = true
