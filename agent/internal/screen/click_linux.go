//go:build linux

package screen

import (
	"os/exec"
	"strconv"
)

func click(x, y int) error {
	return exec.Command("xdotool", "mousemove", strconv.Itoa(x), strconv.Itoa(y), "click", "1").Run()
}
