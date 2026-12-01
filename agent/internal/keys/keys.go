// Package keys turns presentation actions into OS key presses.
package keys

import (
	"strconv"
	"sync"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

type KeySender interface {
	Send(a protocol.Action) error
}

// Mod is a modifier held while a key is pressed.
type Mod uint8

const (
	// ModPrimary is Cmd on macOS and Ctrl on Windows and Linux.
	ModPrimary Mod = 1 << iota
	// ModSwitch is the app-switcher modifier: Cmd on macOS, Alt elsewhere.
	ModSwitch
	// ModSuper is the Windows/Super key (not used on macOS).
	ModSuper
)

// Combo is a logical key press, interpreted per operating system.
type Combo struct {
	Mods Mod
	Key  string // Right, Left, F5, Escape, b, Home, End, Return, Tab, Space, Page_Up, Page_Down, 0-9, w, d, VolUp, VolDown, Mute
}

// ComboFor returns the key press for an action.
func ComboFor(a protocol.Action) (Combo, bool) {
	switch a {
	case protocol.ActionNext:
		return Combo{Key: "Right"}, true
	case protocol.ActionPrev:
		return Combo{Key: "Left"}, true
	case protocol.ActionStart:
		return Combo{Key: "F5"}, true
	case protocol.ActionStop:
		return Combo{Key: "Escape"}, true
	case protocol.ActionBlank:
		return Combo{Key: "b"}, true
	case protocol.ActionFirst:
		return Combo{Key: "Home"}, true
	case protocol.ActionLast:
		return Combo{Key: "End"}, true
	case protocol.ActionClose:
		return Combo{Mods: ModPrimary, Key: "w"}, true
	case protocol.ActionSwitchApp:
		return Combo{Mods: ModSwitch, Key: "Tab"}, true
	case protocol.ActionDesktop:
		return Combo{Mods: ModSuper, Key: "d"}, true
	case protocol.ActionVolUp:
		return Combo{Key: "VolUp"}, true
	case protocol.ActionVolDown:
		return Combo{Key: "VolDown"}, true
	case protocol.ActionMute:
		return Combo{Key: "Mute"}, true
	case protocol.ActionPlayPause:
		return Combo{Key: "Space"}, true
	case protocol.ActionScrollUp:
		return Combo{Key: "Page_Up"}, true
	case protocol.ActionScrollDown:
		return Combo{Key: "Page_Down"}, true
	case protocol.ActionEnter:
		return Combo{Key: "Return"}, true
	}
	for d := 0; d <= 9; d++ {
		if a == protocol.DigitAction(d) {
			return Combo{Key: string(rune('0' + d))}, true
		}
	}
	return Combo{}, false
}

// KeyFor returns the key name of an action (modifiers ignored).
func KeyFor(a protocol.Action) (string, bool) {
	c, ok := ComboFor(a)
	return c.Key, ok
}

// GotoActions types a slide number followed by Enter.
func GotoActions(n int) []protocol.Action {
	var out []protocol.Action
	for _, ch := range strconv.Itoa(n) {
		out = append(out, protocol.DigitAction(int(ch-'0')))
	}
	return append(out, protocol.ActionEnter)
}

// Fake records actions; used in tests.
type Fake struct {
	mu   sync.Mutex
	Sent []protocol.Action
	Err  error
}

// Count returns how many actions were recorded (safe across goroutines).
func (f *Fake) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.Sent)
}

func (f *Fake) Send(a protocol.Action) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Sent = append(f.Sent, a)
	return nil
}
