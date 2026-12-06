package main

import (
	"bytes"
	"path/filepath"
	"strings"
)

// HEIC to JPEG on attach: the phone's Messages and most recipients can't show HEIC/HEIF pictures, so they are sent
// as JPEG. Only macOS can convert (heic_darwin.go, with the system's own `sips`); elsewhere the file goes as it is.

// isHEIC says whether the bytes or the name are a HEIC/HEIF picture.
func isHEIC(name string, data []byte) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".heic", ".heif":
		return true
	}
	if len(data) >= 12 && bytes.Equal(data[4:8], []byte("ftyp")) {
		switch string(data[8:12]) {
		case "heic", "heix", "mif1", "msf1", "heim", "heis", "hevc", "hevx":
			return true
		}
	}
	return false
}

// attachmentForSend converts a HEIC picture to JPEG when it can; anything else comes back unchanged. When the
// conversion fails the original is sent (better a HEIC than nothing).
// convertHEICOn is the "Convert HEIC pictures" switch (set from the settings in main.go).
var convertHEICOn = func() bool { return true }

func attachmentForSend(name, mime string, data []byte) (string, string, []byte) {
	if !convertHEICOn() || !isHEIC(name, data) {
		return name, mime, data
	}
	jpg, err := heicToJPEG(data)
	if err != nil || len(jpg) == 0 {
		return name, mime, data
	}
	return strings.TrimSuffix(name, filepath.Ext(name)) + ".jpg", "image/jpeg", jpg
}
