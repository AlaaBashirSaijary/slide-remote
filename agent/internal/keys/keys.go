// Package keys turns presentation actions into OS key presses.
package keys

import (
	"sync"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

type KeySender interface {
	Send(a protocol.Action) error
}

// KeyFor returns the key name for an action.
func KeyFor(a protocol.Action) (string, bool) {
	switch a {
	case protocol.ActionNext:
		return "Right", true
	case protocol.ActionPrev:
		return "Left", true
	case protocol.ActionStart:
		return "F5", true
	case protocol.ActionStop:
		return "Escape", true
	case protocol.ActionBlank:
		return "b", true
	}
	return "", false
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
