//go:build linux

package keys

import (
	"errors"
	"os/exec"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

type linuxSender struct{}

func New() (KeySender, error) {
	if _, err := exec.LookPath("xdotool"); err != nil {
		return nil, errors.New("xdotool not found; install it (e.g. sudo apt install xdotool). X11 only, Wayland is not supported yet")
	}
	return linuxSender{}, nil
}

func (linuxSender) Send(a protocol.Action) error {
	name, ok := KeyFor(a)
	if !ok {
		return errors.New("unknown action")
	}
	return exec.Command("xdotool", "key", name).Run()
}
