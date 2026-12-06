//go:build !darwin

package main

import "errors"

func heicToJPEG([]byte) ([]byte, error) {
	return nil, errors.New("HEIC conversion is only available on macOS")
}
