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

	"github.com/MorenoLand/GScript.Suite2/theme"
)

func TestTextAlignCenterRendersCentered(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(250, 20)), Now: time.Now()}
	f := FontsDefault()
	c := &Context{Gtx: gtx, Fonts: f, Metrics: theme.Metrics{BodySize: 12, FontName: "chevyray"}}
	c.Text(image.Rect(0, 0, 249, 18), "Saved Objects", 12, color.NRGBA{R: 255, A: 255}, AlignCenter)
	w, err := headless.NewWindow(250, 20)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Release()
	if err := w.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	out := image.NewRGBA(image.Rect(0, 0, 250, 20))
	if err := w.Screenshot(out); err != nil {
		t.Fatal(err)
	}
	minX, maxX := 1000, -1
	for y := 0; y < 20; y++ {
		for x := 0; x < 250; x++ {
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
	if minX < 40 || maxX > 210 {
		t.Fatalf("centered text ink spans %d..%d, expected roughly 85..165", minX, maxX)
	}
}
