package ui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/op"

	"github.com/MorenoLand/GScript.Suite2/assets"
)

func TestDrawIconSizes(t *testing.T) {
	ico := assets.IconTinted("times", 32, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	if ico == nil {
		t.Fatal("nil icon")
	}
	for _, size := range []int{32, 16, 12} {
		var ops op.Ops
		DrawImage(&ops, ico, image.Rect(0, 0, size, size), true)
		w, err := headless.NewWindow(size, size)
		if err != nil {
			t.Fatal(err)
		}
		if err := w.Frame(&ops); err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rect(0, 0, size, size))
		if err := w.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		f, _ := os.Create("../build/icon-times-" + string(rune('0'+size/4)) + ".png")
		if f != nil {
			_ = png.Encode(f, img)
			f.Close()
		}
		w.Release()
	}
}
