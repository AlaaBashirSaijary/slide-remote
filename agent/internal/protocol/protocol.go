// Package protocol defines the JSON wire messages between phone and agent.
package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Action string

const (
	ActionNext  Action = "next"
	ActionPrev  Action = "prev"
	ActionStart Action = "start"
	ActionStop  Action = "stop"
	ActionBlank Action = "blank"

	// Slides, window and sound controls.
	ActionFirst      Action = "first"
	ActionLast       Action = "last"
	ActionClose      Action = "close" // close the current document/window
	ActionSwitchApp  Action = "switchapp"
	ActionDesktop    Action = "desktop"
	ActionVolUp      Action = "volup"
	ActionVolDown    Action = "voldown"
	ActionMute       Action = "mute"
	ActionPlayPause  Action = "playpause"
	ActionScrollUp   Action = "scrollup"
	ActionScrollDown Action = "scrolldown"
)

// Internal actions: used by the agent itself (for "goto"), never accepted
// from the phone as a "key" message.
const (
	ActionDigit0 Action = "digit0" // digit1 .. digit9 follow the same pattern
	ActionEnter  Action = "enter"
)

// DigitAction returns the internal action for a decimal digit 0..9.
func DigitAction(d int) Action { return Action(fmt.Sprintf("digit%d", d)) }

const MaxFrame = 1024

type Message struct {
	Type   string `json:"t"`
	Token  string `json:"token,omitempty"`
	Action Action `json:"k,omitempty"`
	Error  string `json:"error,omitempty"`
	// X and Y are a tap position as a fraction (0..1) of the laptop screen.
	X *float64 `json:"x,omitempty"`
	Y *float64 `json:"y,omitempty"`
	// On turns screen mirroring on or off ("mirror" messages).
	On *bool `json:"on,omitempty"`
	// N is a slide number ("goto" messages).
	N *int `json:"n,omitempty"`
	// ID names an app from the list sent by the agent ("launch" messages).
	ID string `json:"id,omitempty"`
	// Apps is the reply to an "apps" request.
	Apps []App `json:"apps,omitempty"`
}

// App is a program installed on the laptop that the phone may open.
type App struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func validAction(a Action) bool {
	switch a {
	case ActionNext, ActionPrev, ActionStart, ActionStop, ActionBlank,
		ActionFirst, ActionLast, ActionClose, ActionSwitchApp, ActionDesktop,
		ActionVolUp, ActionVolDown, ActionMute, ActionPlayPause,
		ActionScrollUp, ActionScrollDown:
		return true
	}
	return false
}

// Parse validates and decodes one frame sent by the phone.
func Parse(b []byte) (Message, error) {
	var m Message
	if len(b) > MaxFrame {
		return m, errors.New("frame too large")
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return Message{}, fmt.Errorf("malformed message: %w", err)
	}
	switch m.Type {
	case "hello":
		if m.Token == "" {
			return Message{}, errors.New("missing token")
		}
	case "key":
		if !validAction(m.Action) {
			return Message{}, fmt.Errorf("unknown action %q", m.Action)
		}
	case "tap":
		if m.X == nil || m.Y == nil || *m.X < 0 || *m.X > 1 || *m.Y < 0 || *m.Y > 1 {
			return Message{}, errors.New("tap needs x and y between 0 and 1")
		}
	case "mirror":
		if m.On == nil {
			return Message{}, errors.New("mirror needs on=true|false")
		}
	case "goto":
		if m.N == nil || *m.N < 1 || *m.N > 9999 {
			return Message{}, errors.New("goto needs n between 1 and 9999")
		}
	case "apps":
	case "launch":
		if m.ID == "" || len(m.ID) > 64 {
			return Message{}, errors.New("launch needs an app id")
		}
	default:
		return Message{}, fmt.Errorf("unknown type %q", m.Type)
	}
	return m, nil
}
