package ui

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestDrawImageScale(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	src.Set(0, 0, color.NRGBA{R: 255, A: 255})
	src.Set(1, 0, color.NRGBA{G: 255, A: 255})
	src.Set(0, 1, color.NRGBA{B: 255, A: 255})
	src.Set(1, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(100, 100))}
	DrawImage(&ops, src, image.Rect(0, 0, 100, 100), true)
	w, err := headless.NewWindow(100, 100)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Release()
	if err := w.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	out := image.NewRGBA(image.Rect(0, 0, 100, 100))
	if err := w.Screenshot(out); err != nil {
		t.Fatal(err)
	}
	check := func(x, y int, want string) {
		r, g, b, _ := out.At(x, y).RGBA()
		got := ""
		if r>>8 > 128 {
			got += "r"
		}
		if g>>8 > 128 {
			got += "g"
		}
		if b>>8 > 128 {
			got += "b"
		}
		if got != want {
			t.Fatalf("pixel %d,%d = %s, want %s", x, y, got, want)
		}
	}
	check(25, 25, "r")
	check(75, 25, "g")
	check(25, 75, "b")
	check(75, 75, "rgb")
	_ = gtx
}
