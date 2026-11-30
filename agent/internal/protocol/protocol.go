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
)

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
}

func validAction(a Action) bool {
	switch a {
	case ActionNext, ActionPrev, ActionStart, ActionStop, ActionBlank:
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
	default:
		return Message{}, fmt.Errorf("unknown type %q", m.Type)
	}
	return m, nil
}
