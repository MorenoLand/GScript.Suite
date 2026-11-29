package ui

import (
	"image"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/op"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestDrawSubImageBody(t *testing.T) {
	img, err := assets.Image("images/body.png")
	if err != nil {
		t.Fatal(err)
	}
	var ops op.Ops
	DrawSubImage(&ops, img, image.Rect(64, 128, 96, 160), image.Rect(0, 0, 160, 160), true)
	w, err := headless.NewWindow(160, 160)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Release()
	if err := w.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	out := image.NewRGBA(image.Rect(0, 0, 160, 160))
	if err := w.Screenshot(out); err != nil {
		t.Fatal(err)
	}
	opaque := 0
	for y := 0; y < 160; y++ {
		for x := 0; x < 160; x++ {
			r, g, b, a := out.At(x, y).RGBA()
			_ = r
			_ = g
			_ = b
			if a > 0 {
				opaque++
			}
		}
	}
	if opaque < 1000 {
		t.Fatalf("subimage draw was empty (%d opaque)", opaque)
	}
}
