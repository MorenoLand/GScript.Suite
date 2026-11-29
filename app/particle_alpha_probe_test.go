package app

import (
	"image"
	"image/color"
	"testing"
)

func TestParticleTintAlphaProbe(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	out := particleTinted(img, "probe", 1, 1, 1, 0.5)
	if got := out.RGBAAt(0, 0).A; got != 127 && got != 128 {
		t.Fatalf("alpha %d, want ~127", got)
	}
}
