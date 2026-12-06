package main

import (
	"strings"
	"testing"
	"time"
)

// A conversion that takes too long is stopped and reported, not waited for.
func TestHEICConversionTimesOut(t *testing.T) {
	prev := sipsTimeout
	sipsTimeout = time.Nanosecond
	defer func() { sipsTimeout = prev }()
	if _, err := heicToJPEG([]byte("not really a picture")); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("err = %v", err)
	}
}
