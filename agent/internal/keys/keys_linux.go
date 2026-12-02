//go:build linux

package keys

import (
	"errors"
	"os/exec"
	"strings"

	"github.com/AlaaBashirSaijary/slide-remote/agent/internal/protocol"
)

type linuxSender struct{}

func New() (KeySender, error) {
	if _, err := exec.LookPath("xdotool"); err != nil {
		return nil, errors.New("xdotool not found; install it (e.g. sudo apt install xdotool). X11 only, Wayland is not supported yet")
	}
	return linuxSender{}, nil
}

var xkey = map[string]string{
	"VolUp":   "XF86AudioRaiseVolume",
	"VolDown": "XF86AudioLowerVolume",
	"Mute":    "XF86AudioMute",
	"Space":   "space",
}

func (linuxSender) Send(a protocol.Action) error {
	c, ok := ComboFor(a)
	if !ok {
		return errors.New("unknown action")
	}
	var parts []string
	if c.Mods&ModPrimary != 0 {
		parts = append(parts, "ctrl")
	}
	if c.Mods&ModSwitch != 0 {
		parts = append(parts, "alt")
	}
	if c.Mods&ModSuper != 0 {
		parts = append(parts, "super")
	}
	name := c.Key
	if v, ok := xkey[name]; ok {
		name = v
	}
	parts = append(parts, name)
	return exec.Command("xdotool", "key", strings.Join(parts, "+")).Run()
}
