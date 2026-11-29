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

func TestGridClosesRightAndBottomEdges(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(100, 100))}
	Fill(&ops, image.Rect(0, 0, 100, 100), color.NRGBA{A: 255})
	Grid(&ops, image.Rect(10, 10, 90, 70), 16, color.NRGBA{R: 255, A: 255})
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
	red := func(x, y int) bool {
		r, g, b, _ := out.At(x, y).RGBA()
		return r>>8 > 128 && g>>8 < 80 && b>>8 < 80
	}
	black := func(x, y int) bool {
		r, g, b, _ := out.At(x, y).RGBA()
		return r>>8 < 80 && g>>8 < 80 && b>>8 < 80
	}
	if !red(10, 40) || !red(26, 40) {
		t.Fatal("left/interior vertical grid lines missing")
	}
	if !red(89, 40) {
		t.Fatal("right edge grid line missing")
	}
	if !black(90, 40) {
		t.Fatal("grid painted outside right edge")
	}
	if !red(50, 69) {
		t.Fatal("bottom edge grid line missing")
	}
	if !black(50, 70) {
		t.Fatal("grid painted outside bottom edge")
	}
	_ = gtx
}
