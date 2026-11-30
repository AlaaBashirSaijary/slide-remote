// Package screen captures the laptop display and clicks on it.
package screen

import (
	"bytes"
	"image"
	"image/jpeg"
	"sync"

	xdraw "golang.org/x/image/draw"
)

type Screen interface {
	// Capture returns the current picture of the shared display.
	Capture() (image.Image, error)
	// Click clicks at a position given as fractions (0..1) of the display.
	Click(x, y float64) error
}

// EncodeFrame shrinks img to at most maxW pixels wide and encodes it as JPEG.
func EncodeFrame(img image.Image, maxW, quality int) ([]byte, error) {
	b := img.Bounds()
	if b.Dx() > maxW && maxW > 0 {
		h := b.Dy() * maxW / b.Dx()
		dst := image.NewRGBA(image.Rect(0, 0, maxW, h))
		xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, xdraw.Src, nil)
		img = dst
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Fake is a Screen for tests.
type Fake struct {
	mu     sync.Mutex
	Img    image.Image
	Err    error
	Clicks [][2]float64
}

func (f *Fake) Capture() (image.Image, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	if f.Img == nil {
		f.Img = image.NewRGBA(image.Rect(0, 0, 64, 36))
	}
	return f.Img, nil
}

func (f *Fake) Click(x, y float64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Clicks = append(f.Clicks, [2]float64{x, y})
	return nil
}

func (f *Fake) ClickCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.Clicks)
}
