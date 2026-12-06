//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

static void activateForPanel(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		if (@available(macOS 14.0, *)) {
			[NSApp activate];
		} else {
			[NSApp activateIgnoringOtherApps:YES];
		}
	});
}
*/
import "C"

// activateForKeyboard makes GoobMessages the active app, so that what is typed goes to the menu bar panel. A
// non-activating NSPanel can be made key without this, and then takes clicks, but the window server keeps sending
// key presses to the app that was active before (see the README, "Typing in the menu bar panel").
func activateForKeyboard() { C.activateForPanel() }
