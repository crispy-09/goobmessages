//go:build darwin && (!production || mock)

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#include <stdlib.h>

// probeKeyState says, for the log, whether the app is active, which window AppKit hands key presses to, and the
// panel's state.
static char* probeKeyState(void) {
	__block NSString* s = nil;
	dispatch_sync(dispatch_get_main_queue(), ^{
		NSWindow* k = [NSApp keyWindow];
		s = [NSString stringWithFormat:@"app active=%d keyWindow=%@ firstResponder=%@", [NSApp isActive],
			k ? NSStringFromClass([k class]) : @"none", k ? NSStringFromClass([[k firstResponder] class]) : @"none"];
		for (NSWindow* w in [NSApp windows]) {
			if (![w isKindOfClass:[NSPanel class]]) continue;
			s = [s stringByAppendingFormat:@"; panel visible=%d key=%d nonactivating=%d", [w isVisible], [w isKeyWindow],
				([w styleMask] & NSWindowStyleMaskNonactivatingPanel) != 0];
		}
	});
	return strdup([s UTF8String]);
}

// probeLeaveForFinder makes Finder the active app, as when the user works in another app and then clicks the menu
// bar icon.
static void probeLeaveForFinder(void) {
	dispatch_sync(dispatch_get_main_queue(), ^{
		NSRunningApplication* f = [[NSRunningApplication runningApplicationsWithBundleIdentifier:@"com.apple.finder"] firstObject];
		[NSApp yieldActivationToApplication:f];
		[f activateWithOptions:0];
	});
}

// probePostKeys queues key presses in the app's own event queue (no Accessibility permission involved). They then go
// the way a typed key goes once the window server has handed it to this app: NSApp -> key window -> first responder.
static void probePostKeys(const char* utf8) {
	NSString* text = [NSString stringWithUTF8String:utf8];
	dispatch_async(dispatch_get_main_queue(), ^{
		NSInteger win = [[NSApp keyWindow] windowNumber];
		for (NSUInteger i = 0; i < text.length; i++) {
			NSString* ch = [text substringWithRange:NSMakeRange(i, 1)];
			unsigned short code = [ch isEqualToString:@"\r"] ? 36 : 0;
			for (int up = 0; up < 2; up++) {
				NSEvent* e = [NSEvent keyEventWithType:(up ? NSEventTypeKeyUp : NSEventTypeKeyDown) location:NSZeroPoint
					modifierFlags:0 timestamp:[[NSProcessInfo processInfo] systemUptime] windowNumber:win context:nil
					characters:ch charactersIgnoringModifiers:ch isARepeat:NO keyCode:code];
				[NSApp postEvent:e atStart:NO];
			}
		}
	});
}
*/
import "C"

import (
	"log"
	"time"
	"unsafe"
)

// mockPanelTypeCheck backs GOOBMESSAGES_MOCK_PANEL_TYPE (development builds and the mock tag only, never a release
// build): with Finder made the active app, it opens the menu bar panel at a chat the way a click on the icon does,
// types the text and Return, and logs the key state on the way. Typing reached the composer and sent when the panel
// is still key at the end and the echo chat answers. It can't stand in for the window server's routing of real key
// presses, only for what AppKit and the page do with them.
func mockPanelTypeCheck(t *Tray, cid, text string) {
	C.probeLeaveForFinder()
	time.Sleep(3 * time.Second)
	log.Print("mock panel check, before showing: ", mockKeyState())
	t.showPanelChat(cid)
	time.Sleep(time.Second)
	log.Print("mock panel check, before typing: ", mockKeyState())
	p := C.CString(text + "\r")
	defer C.free(unsafe.Pointer(p))
	C.probePostKeys(p)
	time.Sleep(2 * time.Second)
	log.Print("mock panel check, after typing: ", mockKeyState())
}

func mockKeyState() string {
	p := C.probeKeyState()
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p)
}
