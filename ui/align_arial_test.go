package ui

import (
	"image"
	"image/color"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestTextAlignCenterArial(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(110, 20)), Now: time.Now()}
	f := FontsDefault()
	c := &Context{Gtx: gtx, Fonts: f}
	c.TextFont(image.Rect(0, 0, 110, 18), "50 ms", 12, "Arial", color.NRGBA{R: 255, A: 255}, AlignCenter)
	w, err := headless.NewWindow(110, 20)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Release()
	if err := w.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	out := image.NewRGBA(image.Rect(0, 0, 110, 20))
	if err := w.Screenshot(out); err != nil {
		t.Fatal(err)
	}
	minX, maxX := 1000, -1
	for y := 0; y < 20; y++ {
		for x := 0; x < 110; x++ {
			r, _, _, _ := out.At(x, y).RGBA()
			if r>>8 > 40 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	t.Logf("arial centered ink %d..%d", minX, maxX)
	if minX < 15 || maxX > 95 {
		t.Fatalf("arial centered text ink spans %d..%d, expected roughly 16..94", minX, maxX)
	}
}
