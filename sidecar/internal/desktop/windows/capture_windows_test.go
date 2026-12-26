//go:build windows

package windows

import (
	"testing"

	"github.com/icodehq/icode-dive/sidecar/internal/desktop"
)

// TestCaptureWindowPixelsBitBltRoundTrip exercises the full GDI path
// (screen DC -> compatible bitmap -> BitBlt -> deselect -> GetDIBits). It
// guards against calling GetDIBits while the bitmap is still selected into a
// device context, which fails on some Windows configurations.
func TestCaptureWindowPixelsBitBltRoundTrip(t *testing.T) {
	pixels, width, height, err := captureWindowPixels(
		0,
		desktop.Rect{X: 0, Y: 0, Width: 64, Height: 64},
		false,
	)
	if err != nil {
		t.Fatalf("captureWindowPixels: %v", err)
	}
	if width != 64 || height != 64 || len(pixels) != width*height*4 {
		t.Fatalf("unexpected capture buffer: width=%d height=%d bytes=%d", width, height, len(pixels))
	}
}
