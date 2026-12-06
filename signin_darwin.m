// Google sign-in window for macOS: a WKWebView in a throwaway (non-persistent) data store. When navigation reaches
// messages.google.com the cookies are read from the store's cookie jar (they are HttpOnly, so page scripts can't
// see them) and handed to Go; the window then closes. Nothing is kept in the web view afterwards.
#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#include "signin_darwin.h"

extern void goSignInResult(uintptr_t handle, char *cookies, int ok);
extern void goSignInLog(char *msg);

static NSMutableDictionary<NSNumber *, id> *gSignIns; // handle -> GoobSignIn, main thread only

static void slog(NSString *s) { goSignInLog((char *)[s UTF8String]); }

// Log URLs without query strings (they can carry tokens).
static NSString *stripQuery(NSURL *u) {
    if (!u) return @"(null)";
    NSURLComponents *c = [NSURLComponents componentsWithURL:u resolvingAgainstBaseURL:NO];
    c.query = nil; c.fragment = nil;
    return c.string ?: @"(url)";
}

@interface GoobSignIn : NSObject <WKNavigationDelegate, WKUIDelegate, NSWindowDelegate>
@property (nonatomic) uintptr_t handle;
@property (nonatomic, strong) NSWindow *window;
@property (nonatomic, strong) WKWebView *view;
@property (nonatomic) BOOL finished, fetching, closing;
@property (nonatomic) int attempts;
@end

@implementation GoobSignIn

- (void)finish:(NSString *)cookies ok:(BOOL)ok {
    if (self.finished) return;
    self.finished = YES;
    goSignInResult(self.handle, (char *)[(cookies ?: @"") UTF8String], ok ? 1 : 0);
}

- (void)closeWindow {
    if (self.closing) return;
    self.closing = YES;
    self.view.navigationDelegate = nil;
    [self.window close];
    [gSignIns removeObjectForKey:@(self.handle)];
}

- (void)fetchCookies {
    if (self.finished || self.fetching) return;
    self.fetching = YES;
    self.attempts++;
    WKHTTPCookieStore *store = self.view.configuration.websiteDataStore.httpCookieStore;
    [store getAllCookies:^(NSArray<NSHTTPCookie *> *cookies) {
        self.fetching = NO;
        if (self.finished) return;
        NSMutableString *out = [NSMutableString string];
        BOOL hasSAPISID = NO;
        for (NSHTTPCookie *c in cookies) {
            if ([c.name rangeOfCharacterFromSet:[NSCharacterSet characterSetWithCharactersInString:@"\t\n"]].location != NSNotFound) continue;
            if ([c.value rangeOfCharacterFromSet:[NSCharacterSet characterSetWithCharactersInString:@"\t\n"]].location != NSNotFound) continue;
            if ([c.name isEqualToString:@"SAPISID"]) hasSAPISID = YES;
            [out appendFormat:@"%@\t%@\t%@\n", c.name, c.value, c.domain];
        }
        slog([NSString stringWithFormat:@"cookies read (attempt %d), SAPISID %@", self.attempts, hasSAPISID ? @"present" : @"missing"]);
        if (hasSAPISID) {
            [self finish:out ok:YES];
            dispatch_async(dispatch_get_main_queue(), ^{ [self closeWindow]; });
            return;
        }
        // Cookies can land a moment after the redirect: keep trying for ~20 s.
        if (self.attempts < 20) {
            dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 1 * NSEC_PER_SEC), dispatch_get_main_queue(), ^{ [self fetchCookies]; });
        }
    }];
}

- (void)webView:(WKWebView *)w didCommitNavigation:(WKNavigation *)n {
    slog([NSString stringWithFormat:@"load %@", stripQuery(w.URL)]);
    if (self.finished) return;
    if ([w.URL.absoluteString hasPrefix:@"https://messages.google.com/"]) [self fetchCookies];
}
- (void)webView:(WKWebView *)w didFinishNavigation:(WKNavigation *)n {
    if (!self.finished && [w.URL.absoluteString hasPrefix:@"https://messages.google.com/"]) [self fetchCookies];
}
- (void)webView:(WKWebView *)w didFailProvisionalNavigation:(WKNavigation *)n withError:(NSError *)e {
    slog([NSString stringWithFormat:@"load failed %@ (%ld)", stripQuery(w.URL), (long)e.code]);
}
- (void)webViewWebContentProcessDidTerminate:(WKWebView *)w { slog(@"web process terminated"); [w reload]; }

// Popups (for example "Learn more") open in the same view instead of a new window.
- (WKWebView *)webView:(WKWebView *)w createWebViewWithConfiguration:(WKWebViewConfiguration *)c forNavigationAction:(WKNavigationAction *)a windowFeatures:(WKWindowFeatures *)f {
    if (a.request.URL) [w loadRequest:a.request];
    return nil;
}

- (void)windowWillClose:(NSNotification *)n {
    if (!self.closing) { self.closing = YES; self.view.navigationDelegate = nil; [gSignIns removeObjectForKey:@(self.handle)]; }
    [self finish:@"" ok:NO]; // closed by the user: cancelled (no-op after a finished sign-in)
}
@end

void goob_signin_start(uintptr_t handle, const char *url, const char *cookie_uri, const char *user_agent, const char *title) {
    NSString *u = [NSString stringWithUTF8String:url], *ua = [NSString stringWithUTF8String:user_agent], *t = [NSString stringWithUTF8String:title];
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!gSignIns) gSignIns = [NSMutableDictionary dictionary];
        GoobSignIn *s = [GoobSignIn new];
        s.handle = handle;
        WKWebViewConfiguration *cfg = [WKWebViewConfiguration new];
        cfg.websiteDataStore = [WKWebsiteDataStore nonPersistentDataStore];
        NSRect frame = NSMakeRect(0, 0, 520, 760);
        s.view = [[WKWebView alloc] initWithFrame:frame configuration:cfg];
        s.view.customUserAgent = ua; // Google rejects unknown embedded browsers; Safari's identity works
        s.view.navigationDelegate = s;
        s.view.UIDelegate = s;
        s.window = [[NSWindow alloc] initWithContentRect:frame
                                               styleMask:NSWindowStyleMaskTitled | NSWindowStyleMaskClosable | NSWindowStyleMaskResizable
                                                 backing:NSBackingStoreBuffered defer:NO];
        s.window.title = t;
        s.window.releasedWhenClosed = NO;
        s.window.delegate = s;
        s.window.contentView = s.view;
        [s.window center];
        gSignIns[@(handle)] = s;
        [s.view loadRequest:[NSURLRequest requestWithURL:[NSURL URLWithString:u]]];
        [NSApp activateIgnoringOtherApps:YES];
        [s.window makeKeyAndOrderFront:nil];
    });
}

void goob_signin_close(uintptr_t handle) {
    dispatch_async(dispatch_get_main_queue(), ^{
        GoobSignIn *s = gSignIns[@(handle)];
        if (s) { [s finish:@"" ok:NO]; [s closeWindow]; }
    });
}
