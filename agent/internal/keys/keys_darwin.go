//go:build darwin

package keys

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreGraphics
#include <ApplicationServices/ApplicationServices.h>

static int trusted() { return AXIsProcessTrusted(); }

static void press(int code, int cmd) {
	CGEventRef d = CGEventCreateKeyboardEvent(NULL, (CGKeyCode)code, true);
	CGEventRef u = CGEventCreateKeyboardEvent(NULL, (CGKeyCode)code, false);
	if (cmd) {
		CGEventSetFlags(d, kCGEventFlagMaskCommand);
		CGEventSetFlags(u, kCGEventFlagMaskCommand);
	}
	CGEventPost(kCGHIDEventTap, d);
	CGEventPost(kCGHIDEventTap, u);
	CFRelease(d);
	CFRelease(u);
}
*/
import "C"

import (
	"errors"
	"os/exec"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

var codes = map[string]int{
	"Right": 124, "Left": 123, "F5": 96, "Escape": 53, "b": 11,
	"Home": 115, "End": 119, "Return": 36, "Tab": 48, "Space": 49,
	"Page_Up": 116, "Page_Down": 121, "w": 13, "d": 2,
	"0": 29, "1": 18, "2": 19, "3": 20, "4": 21, "5": 23, "6": 22, "7": 26, "8": 28, "9": 25,
}

const keyShowDesktop = 103 // F11, the default "Show Desktop" shortcut

type macSender struct{}

var errAccess = errors.New("macOS Accessibility permission missing: System Settings > Privacy & Security > Accessibility, enable Terminal (or this program), then restart it")

func New() (KeySender, error) {
	if C.trusted() == 0 {
		return nil, errAccess
	}
	return macSender{}, nil
}

func osa(lines ...string) error {
	var args []string
	for _, l := range lines {
		args = append(args, "-e", l)
	}
	return exec.Command("osascript", args...).Run()
}

func volume(delta string) error {
	return osa(
		"set v to (output volume of (get volume settings)) "+delta,
		"if v > 100 then set v to 100",
		"if v < 0 then set v to 0",
		"set volume output volume v",
	)
}

func (macSender) Send(a protocol.Action) error {
	c, ok := ComboFor(a)
	if !ok {
		return errors.New("unknown action")
	}
	if C.trusted() == 0 {
		return errAccess
	}
	switch c.Key {
	case "VolUp":
		return volume("+ 6")
	case "VolDown":
		return volume("- 6")
	case "Mute":
		return osa("set volume output muted (not (output muted of (get volume settings)))")
	}
	if c.Mods&ModSuper != 0 && c.Key == "d" {
		C.press(C.int(keyShowDesktop), 0)
		return nil
	}
	code, ok := codes[c.Key]
	if !ok {
		return errors.New("unsupported key " + c.Key)
	}
	cmd := 0
	if c.Mods&(ModPrimary|ModSwitch) != 0 {
		cmd = 1
	}
	C.press(C.int(code), C.int(cmd))
	return nil
}
