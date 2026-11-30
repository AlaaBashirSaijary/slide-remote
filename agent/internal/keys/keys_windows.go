//go:build windows

package keys

import (
	"errors"
	"syscall"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

var keybdEvent = syscall.NewLazyDLL("user32.dll").NewProc("keybd_event")

const keyUp = 0x0002

var vk = map[protocol.Action]uintptr{
	protocol.ActionNext:  0x27, // VK_RIGHT
	protocol.ActionPrev:  0x25, // VK_LEFT
	protocol.ActionStart: 0x74, // VK_F5
	protocol.ActionStop:  0x1B, // VK_ESCAPE
	protocol.ActionBlank: 0x42, // 'B'
}

type winSender struct{}

func New() (KeySender, error) { return winSender{}, nil }

func (winSender) Send(a protocol.Action) error {
	code, ok := vk[a]
	if !ok {
		return errors.New("unknown action")
	}
	keybdEvent.Call(code, 0, 0, 0)
	keybdEvent.Call(code, 0, keyUp, 0)
	return nil
}
