//go:build windows

package keys

import (
	"errors"
	"syscall"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

var keybdEvent = syscall.NewLazyDLL("user32.dll").NewProc("keybd_event")

const (
	keyExtended = 0x0001
	keyUp       = 0x0002
)

// Virtual-key codes. Extended keys (arrows, Home/End, Page) need the flag.
var vk = map[string]struct {
	code uintptr
	ext  bool
}{
	"Right": {0x27, true}, "Left": {0x25, true}, "Home": {0x24, true}, "End": {0x23, true},
	"Page_Up": {0x21, true}, "Page_Down": {0x22, true},
	"F5": {0x74, false}, "Escape": {0x1B, false}, "Return": {0x0D, false}, "Tab": {0x09, false},
	"Space": {0x20, false}, "b": {0x42, false}, "w": {0x57, false}, "d": {0x44, false},
	"VolUp": {0xAF, false}, "VolDown": {0xAE, false}, "Mute": {0xAD, false},
	"0": {0x30, false}, "1": {0x31, false}, "2": {0x32, false}, "3": {0x33, false}, "4": {0x34, false},
	"5": {0x35, false}, "6": {0x36, false}, "7": {0x37, false}, "8": {0x38, false}, "9": {0x39, false},
}

type winSender struct{}

func New() (KeySender, error) { return winSender{}, nil }

func press(code uintptr, flags uintptr, up bool) {
	if up {
		flags |= keyUp
	}
	keybdEvent.Call(code, 0, flags, 0)
}

func (winSender) Send(a protocol.Action) error {
	c, ok := ComboFor(a)
	if !ok {
		return errors.New("unknown action")
	}
	k, ok := vk[c.Key]
	if !ok {
		return errors.New("unsupported key " + c.Key)
	}
	var mods []uintptr
	if c.Mods&ModPrimary != 0 {
		mods = append(mods, 0x11) // Ctrl
	}
	if c.Mods&ModSwitch != 0 {
		mods = append(mods, 0x12) // Alt
	}
	if c.Mods&ModSuper != 0 {
		mods = append(mods, 0x5B) // Windows key
	}
	for _, m := range mods {
		press(m, 0, false)
	}
	var f uintptr
	if k.ext {
		f = keyExtended
	}
	press(k.code, f, false)
	press(k.code, f, true)
	for i := len(mods) - 1; i >= 0; i-- {
		press(mods[i], 0, true)
	}
	return nil
}
