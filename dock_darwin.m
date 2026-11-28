#import <Cocoa/Cocoa.h>
#include <stdbool.h>

static bool desired_dock_visible = false;

void linn_set_dock_visible(bool visible) {
    dispatch_async(dispatch_get_main_queue(), ^{
        desired_dock_visible = visible;
        [NSApplication sharedApplication];
        NSApplicationActivationPolicy target = desired_dock_visible
            ? NSApplicationActivationPolicyRegular
            : NSApplicationActivationPolicyAccessory;
        if ([NSApp activationPolicy] != target) {
            [NSApp setActivationPolicy:target];
        }
        if (desired_dock_visible) {
            [NSApp activateIgnoringOtherApps:YES];
            for (NSWindow *w in [NSApp windows]) {
                if (w.isVisible && ![w.title isEqualToString:@"SystrayMonitor"]) {
                    [w makeKeyAndOrderFront:nil];
                }
            }
        }
    });
}
