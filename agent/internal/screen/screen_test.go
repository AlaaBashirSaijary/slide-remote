package screen

import (
	"bytes"
	"image"
	"image/jpeg"
	"testing"
)

func TestEncodeFrameShrinksAndIsJPEG(t *testing.T) {
	b, err := EncodeFrame(image.NewRGBA(image.Rect(0, 0, 1600, 900)), 800, 60)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(b))
	if err != nil || cfg.Width != 800 || cfg.Height != 450 {
		t.Fatalf("got %dx%d err %v", cfg.Width, cfg.Height, err)
	}
}

func TestEncodeFrameKeepsSmallImages(t *testing.T) {
	b, _ := EncodeFrame(image.NewRGBA(image.Rect(0, 0, 64, 36)), 800, 60)
	cfg, _ := jpeg.DecodeConfig(bytes.NewReader(b))
	if cfg.Width != 64 {
		t.Fatalf("width %d", cfg.Width)
	}
}
