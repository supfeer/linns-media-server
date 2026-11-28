#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#include <stdint.h>

extern void linnYouTubeLoginFinished(uintptr_t handle, char *data, int outcome);
extern int linnYouTubeNavigationAllowed(char *url);

@interface LinnYouTubeView : NSView
@end
@implementation LinnYouTubeView
- (BOOL)isOpaque { return YES; }
- (void)drawRect:(NSRect)rect {
    [NSColor.windowBackgroundColor setFill];
    NSRectFill(rect);
}
@end

@interface LinnYouTubeLogin : NSObject <WKNavigationDelegate, WKUIDelegate>
@property(nonatomic) uintptr_t handle;
@property(nonatomic) BOOL finished;
@property(nonatomic, retain) NSDictionary *labels;
@property(nonatomic, retain) WKWebView *web;
@property(nonatomic, retain) NSTextField *message;
@property(nonatomic, retain) NSButton *connectButton;
@property(nonatomic, retain) NSWindow *hostWindow;
@property(nonatomic, retain) NSView *panel;
@property(nonatomic, retain) NSResponder *previousResponder;
@property(nonatomic, retain) NSMenuItem *editMenu;
- (void)finish:(NSString *)data outcome:(int)outcome;
@end

static LinnYouTubeLogin *activeLogin;

@implementation LinnYouTubeLogin
- (void)dealloc {
    [_labels release];
    [_web release];
    [_message release];
    [_connectButton release];
    [_hostWindow release];
    [_panel release];
    [_previousResponder release];
    [_editMenu release];
    [super dealloc];
}

- (void)showLoginInWindow:(NSWindow *)window {
    if (!window.contentView) {
        [self finish:nil outcome:2];
        return;
    }
    self.hostWindow = window;
    self.previousResponder = window.firstResponder;
    NSRect bounds = window.contentView.bounds;
    self.panel = [[[LinnYouTubeView alloc] initWithFrame:bounds] autorelease];
    self.panel.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
    self.panel.wantsLayer = YES;
    self.panel.accessibilityLabel = self.labels[@"title"];
    [[NSNotificationCenter defaultCenter] addObserver:self selector:@selector(hostWindowClosed:)
        name:NSWindowWillCloseNotification object:window];

    // WebKit uses the responder chain's Edit menu for standard text shortcuts.
    NSMenu *edit = [[[NSMenu alloc] initWithTitle:self.labels[@"edit"]] autorelease];
    for (NSArray *command in @[@[@"undo", @"undo:", @"z"], @[@"redo", @"redo:", @"z"],
        @[@"cut", @"cut:", @"x"], @[@"copy", @"copy:", @"c"],
        @[@"paste", @"paste:", @"v"], @[@"select_all", @"selectAll:", @"a"]]) {
        NSMenuItem *item = [[[NSMenuItem alloc] initWithTitle:self.labels[command[0]]
            action:NSSelectorFromString(command[1]) keyEquivalent:command[2]] autorelease];
        if ([command[0] isEqualToString:@"redo"]) {
            item.keyEquivalentModifierMask = NSEventModifierFlagCommand | NSEventModifierFlagShift;
        }
        [edit addItem:item];
    }
    self.editMenu = [[[NSMenuItem alloc] initWithTitle:self.labels[@"edit"] action:NULL keyEquivalent:@""] autorelease];
    self.editMenu.submenu = edit;
    [NSApp.mainMenu insertItem:self.editMenu atIndex:MIN(1, NSApp.mainMenu.numberOfItems)];

    WKWebViewConfiguration *configuration = [[[WKWebViewConfiguration alloc] init] autorelease];
    // WebKit's persistent store belongs to Linn, not to Safari or another browser.
    configuration.websiteDataStore = [WKWebsiteDataStore defaultDataStore];
    configuration.mediaTypesRequiringUserActionForPlayback = WKAudiovisualMediaTypeAll;
    self.web = [[[WKWebView alloc] initWithFrame:NSMakeRect(0, 98, bounds.size.width, MAX(0, bounds.size.height - 98)) configuration:configuration] autorelease];
    self.web.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
    self.web.navigationDelegate = self;
    self.web.UIDelegate = self;
    [self.panel addSubview:self.web];

    self.message = [NSTextField wrappingLabelWithString:self.labels[@"hint"]];
    self.message.frame = NSMakeRect(16, 46, bounds.size.width - 32, 44);
    self.message.autoresizingMask = NSViewWidthSizable;
    [self.panel addSubview:self.message];

    NSButton *cancel = [NSButton buttonWithTitle:self.labels[@"cancel"] target:self action:@selector(cancel:)];
    cancel.frame = NSMakeRect(16, 10, 110, 32);
    cancel.keyEquivalent = @"\033";
    [self.panel addSubview:cancel];
    NSButton *reload = [NSButton buttonWithTitle:self.labels[@"reload"] target:self action:@selector(reload:)];
    reload.frame = NSMakeRect(136, 10, 170, 32);
    [self.panel addSubview:reload];
    self.connectButton = [NSButton buttonWithTitle:self.labels[@"connect"] target:self action:@selector(connect:)];
    self.connectButton.frame = NSMakeRect(bounds.size.width - 236, 10, 220, 32);
    self.connectButton.autoresizingMask = NSViewMinXMargin;
    [self.panel addSubview:self.connectButton];

    [window.contentView addSubview:self.panel positioned:NSWindowAbove relativeTo:nil];
    [window makeKeyAndOrderFront:nil];
    [window makeFirstResponder:self.web];
    [NSApp activateIgnoringOtherApps:YES];
    [self.web loadRequest:[NSURLRequest requestWithURL:[NSURL URLWithString:@"https://www.youtube.com/"]]];
}

- (void)cancel:(id)sender { [self finish:nil outcome:1]; }
- (void)hostWindowClosed:(NSNotification *)notification { [self finish:nil outcome:1]; }
- (void)reload:(id)sender {
    self.message.stringValue = self.labels[@"hint"];
    if (self.web.URL) {
        [self.web reload];
    } else {
        [self.web loadRequest:[NSURLRequest requestWithURL:[NSURL URLWithString:@"https://www.youtube.com/"]]];
    }
}

- (void)finish:(NSString *)data outcome:(int)outcome {
    if (self.finished) return;
    self.finished = YES;
    // Cancellation and pending WebKit completions can both release the controller.
    [self retain];
    [self.web stopLoading];
    self.web.navigationDelegate = nil;
    self.web.UIDelegate = nil;
    [[NSNotificationCenter defaultCenter] removeObserver:self];
    if ([NSApp.mainMenu.itemArray containsObject:self.editMenu]) [NSApp.mainMenu removeItem:self.editMenu];
    [self.panel removeFromSuperview];
    [self.hostWindow makeFirstResponder:self.previousResponder];
    [self.web.configuration.websiteDataStore removeDataOfTypes:
        [NSSet setWithObjects:WKWebsiteDataTypeDiskCache, WKWebsiteDataTypeMemoryCache, nil]
        modifiedSince:[NSDate distantPast] completionHandler:^{}];
    if (activeLogin == self) {
        [activeLogin release];
        activeLogin = nil;
    }
    linnYouTubeLoginFinished(self.handle, (char *)(data.UTF8String ?: ""), outcome);
    [self autorelease];
}

- (void)connect:(id)sender {
    if (!self.connectButton.enabled || self.finished) return;
    NSString *host = self.web.URL.host.lowercaseString;
    if (![host isEqualToString:@"youtube.com"] && ![host hasSuffix:@".youtube.com"]) {
        self.message.stringValue = self.labels[@"signin"];
        return;
    }
    self.connectButton.enabled = NO;
    self.message.stringValue = self.labels[@"reading"];
    [self.web.configuration.websiteDataStore.httpCookieStore getAllCookies:^(NSArray<NSHTTPCookie *> *cookies) {
        if (self.finished) return;
        NSMutableArray *exported = [NSMutableArray array];
        BOOL signedIn = NO;
        for (NSHTTPCookie *cookie in cookies) {
            if (![cookie.domain isEqualToString:@".youtube.com"] &&
                ![cookie.domain isEqualToString:@"youtube.com"] &&
                ![cookie.domain isEqualToString:@"www.youtube.com"]) continue;
            if (cookie.expiresDate && [cookie.expiresDate timeIntervalSinceNow] <= 0) continue;
            if (([cookie.name isEqualToString:@"SAPISID"] || [cookie.name isEqualToString:@"__Secure-3PAPISID"]) && cookie.value.length) signedIn = YES;
            [exported addObject:@{@"domain": cookie.domain, @"name": cookie.name, @"value": cookie.value,
                @"path": cookie.path, @"secure": @(cookie.secure),
                @"expirationDate": @(cookie.expiresDate ? cookie.expiresDate.timeIntervalSince1970 : 0)}];
        }
        self.connectButton.enabled = YES;
        if (!signedIn) {
            self.message.stringValue = self.labels[@"signin"];
            return;
        }
        NSData *encoded = [NSJSONSerialization dataWithJSONObject:exported options:0 error:NULL];
        if (!encoded || encoded.length > 512 * 1024) {
            [self finish:nil outcome:2];
            return;
        }
        NSString *json = [[[NSString alloc] initWithData:encoded encoding:NSUTF8StringEncoding] autorelease];
        [self finish:json outcome:0];
    }];
}

- (void)webView:(WKWebView *)webView decidePolicyForNavigationAction:(WKNavigationAction *)action decisionHandler:(void (^)(WKNavigationActionPolicy))decisionHandler {
    if (action.targetFrame && !action.targetFrame.mainFrame) {
        decisionHandler(WKNavigationActionPolicyAllow);
        return;
    }
    BOOL allowed = linnYouTubeNavigationAllowed((char *)(action.request.URL.absoluteString.UTF8String ?: ""));
    if (!allowed) self.message.stringValue = self.labels[@"blocked"];
    decisionHandler(allowed ? WKNavigationActionPolicyAllow : WKNavigationActionPolicyCancel);
}

- (WKWebView *)webView:(WKWebView *)webView createWebViewWithConfiguration:(WKWebViewConfiguration *)configuration forNavigationAction:(WKNavigationAction *)action windowFeatures:(WKWindowFeatures *)features {
    if (!action.targetFrame && linnYouTubeNavigationAllowed((char *)(action.request.URL.absoluteString.UTF8String ?: ""))) {
        [webView loadRequest:action.request];
    }
    return nil;
}

- (void)webView:(WKWebView *)webView didFinishNavigation:(WKNavigation *)navigation {
    self.message.stringValue = self.labels[@"hint"];
}
- (void)webView:(WKWebView *)webView didFailProvisionalNavigation:(WKNavigation *)navigation withError:(NSError *)error {
    if (error.code != NSURLErrorCancelled) self.message.stringValue = self.labels[@"load_error"];
}
- (void)webView:(WKWebView *)webView didFailNavigation:(WKNavigation *)navigation withError:(NSError *)error {
    if (error.code != NSURLErrorCancelled) self.message.stringValue = self.labels[@"load_error"];
}
- (void)webViewWebContentProcessDidTerminate:(WKWebView *)webView {
    self.message.stringValue = self.labels[@"load_error"];
}
@end

void linn_youtube_open(uintptr_t handle, uintptr_t nativeWindow, const char *labels) {
    NSString *text = [[NSString alloc] initWithUTF8String:labels];
    NSWindow *window = (NSWindow *)nativeWindow;
    dispatch_async(dispatch_get_main_queue(), ^{
        if (activeLogin) {
            linnYouTubeLoginFinished(handle, "", 2);
            return;
        }
        NSDictionary *strings = [NSJSONSerialization JSONObjectWithData:[text dataUsingEncoding:NSUTF8StringEncoding] options:0 error:NULL];
        if (!strings) {
            linnYouTubeLoginFinished(handle, "", 2);
            return;
        }
        activeLogin = [[LinnYouTubeLogin alloc] init];
        activeLogin.handle = handle;
        activeLogin.labels = strings;
        [activeLogin showLoginInWindow:window];
    });
    [text release];
}

void linn_youtube_close(uintptr_t handle) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (activeLogin && activeLogin.handle == handle) [activeLogin finish:nil outcome:1];
    });
}
