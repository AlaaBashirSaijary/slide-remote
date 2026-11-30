//go:build windows

package screen

import "syscall"

var (
	user32     = syscall.NewLazyDLL("user32.dll")
	setCursor  = user32.NewProc("SetCursorPos")
	mouseEvent = user32.NewProc("mouse_event")
)

const (
	leftDown = 0x0002
	leftUp   = 0x0004
)

func click(x, y int) error {
	setCursor.Call(uintptr(x), uintptr(y))
	mouseEvent.Call(leftDown, 0, 0, 0, 0)
	mouseEvent.Call(leftUp, 0, 0, 0, 0)
	return nil
}
