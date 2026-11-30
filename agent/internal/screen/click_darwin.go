//go:build darwin

package screen

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreGraphics
#include <ApplicationServices/ApplicationServices.h>

static int trusted() { return AXIsProcessTrusted(); }

static void clickAt(double x, double y) {
	CGPoint p = CGPointMake(x, y);
	CGEventRef m = CGEventCreateMouseEvent(NULL, kCGEventMouseMoved, p, kCGMouseButtonLeft);
	CGEventRef d = CGEventCreateMouseEvent(NULL, kCGEventLeftMouseDown, p, kCGMouseButtonLeft);
	CGEventRef u = CGEventCreateMouseEvent(NULL, kCGEventLeftMouseUp, p, kCGMouseButtonLeft);
	CGEventPost(kCGHIDEventTap, m);
	CGEventPost(kCGHIDEventTap, d);
	CGEventPost(kCGHIDEventTap, u);
	CFRelease(m); CFRelease(d); CFRelease(u);
}

static int screenAllowed() { return CGPreflightScreenCaptureAccess(); }
*/
import "C"

import "errors"

func click(x, y int) error {
	if C.trusted() == 0 {
		return errors.New("macOS Accessibility permission missing: System Settings > Privacy & Security > Accessibility, enable Terminal (or this program), then restart it")
	}
	C.clickAt(C.double(x), C.double(y))
	return nil
}

func captureAllowed() bool { return C.screenAllowed() != 0 }
