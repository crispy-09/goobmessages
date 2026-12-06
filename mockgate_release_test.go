//go:build production && !mock

package main

import "testing"

// Run with: go test -tags production -run Release .
func TestReleaseBuildNeverMocks(t *testing.T) {
	if mockAllowed || wantMock("mock", "mock") {
		t.Fatal("a release build must not run the mock backend")
	}
}
