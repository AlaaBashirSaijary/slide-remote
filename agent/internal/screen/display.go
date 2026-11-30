package screen

import (
	"errors"
	"fmt"
	"image"

	"github.com/kbinani/screenshot"
)

// Display is a real monitor of this laptop.
type Display struct{ index int }

// New returns the display with the given index (0 is the main one).
func New(index int) (*Display, error) {
	n := screenshot.NumActiveDisplays()
	if n == 0 {
		return nil, errors.New("no display found")
	}
	if index < 0 || index >= n {
		return nil, fmt.Errorf("display %d does not exist (found %d)", index, n)
	}
	return &Display{index: index}, nil
}

func (d *Display) Capture() (image.Image, error) {
	if !captureAllowed() {
		return nil, errors.New("macOS Screen Recording permission missing: System Settings > Privacy & Security > Screen Recording, enable Terminal (or this program), then restart it")
	}
	return screenshot.CaptureDisplay(d.index)
}

func (d *Display) Click(x, y float64) error {
	b := screenshot.GetDisplayBounds(d.index)
	px := b.Min.X + int(x*float64(b.Dx()-1))
	py := b.Min.Y + int(y*float64(b.Dy()-1))
	return click(px, py)
}
