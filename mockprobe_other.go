//go:build !darwin || (production && !mock)

package main

// GOOBMESSAGES_MOCK_PANEL_TYPE is a macOS development check only (mockprobe_darwin.go); elsewhere the panel just opens.
func mockPanelTypeCheck(t *Tray, cid, _ string) { t.showPanelChat(cid) }
