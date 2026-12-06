//go:build !windows && !(linux && cgo) && !(darwin && cgo)

package main

import "context"

// Sign-in needs a native web view: it is built with cgo on macOS and Linux and with WebView2 on Windows.
func googleSignIn(context.Context) (map[string]string, error) { return nil, errSignInFailed }
