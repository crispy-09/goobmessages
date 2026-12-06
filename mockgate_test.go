package main

import "testing"

// The mock is chosen by the environment or the settings file only where the build allows it at all.
func TestWantMock(t *testing.T) {
	for _, c := range []struct{ env, setting string }{{"mock", ""}, {"", "mock"}} {
		if got := wantMock(c.env, c.setting); got != mockAllowed {
			t.Errorf("wantMock(%q, %q) = %v, build allows %v", c.env, c.setting, got, mockAllowed)
		}
	}
	if wantMock("", "") || wantMock("real", "") {
		t.Error("mock without asking")
	}
}
