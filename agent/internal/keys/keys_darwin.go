//go:build darwin

package keys

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreGraphics
#include <ApplicationServices/ApplicationServices.h>

static int trusted() { return AXIsProcessTrusted(); }

static void press(int code) {
	CGEventRef d = CGEventCreateKeyboardEvent(NULL, (CGKeyCode)code, true);
	CGEventRef u = CGEventCreateKeyboardEvent(NULL, (CGKeyCode)code, false);
	CGEventPost(kCGHIDEventTap, d);
	CGEventPost(kCGHIDEventTap, u);
	CFRelease(d);
	CFRelease(u);
}
*/
import "C"

import (
	"errors"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

var codes = map[protocol.Action]int{
	protocol.ActionNext:  124, // right arrow
	protocol.ActionPrev:  123, // left arrow
	protocol.ActionStart: 96,  // F5
	protocol.ActionStop:  53,  // escape
	protocol.ActionBlank: 11,  // b
}

type macSender struct{}

var errAccess = errors.New("macOS Accessibility permission missing: System Settings > Privacy & Security > Accessibility, enable Terminal (or this program), then restart it")

func New() (KeySender, error) {
	if C.trusted() == 0 {
		return nil, errAccess
	}
	return macSender{}, nil
}

func (macSender) Send(a protocol.Action) error {
	c, ok := codes[a]
	if !ok {
		return errors.New("unknown action")
	}
	if C.trusted() == 0 {
		return errAccess
	}
	C.press(C.int(c))
	return nil
}
