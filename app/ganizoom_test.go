package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestGaniZoomRange(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	_, gv, _ := a.activeGani()
	at := image.Pt(40, -20)
	gv.zoomStep(1, at)
	if gv.zoom != 2 || gv.panX != -40 || gv.panY != 20 {
		t.Fatalf("anchored zoom %v %d %d", gv.zoom, gv.panX, gv.panY)
	}
	gv.zoomStep(100, image.Point{})
	if gv.zoom != 64 {
		t.Fatalf("maximum %v", gv.zoom)
	}
	gv.zoom, gv.panX, gv.panY, gv.split = 1, 0, 0, true
	h := newSmokeHarness(t, a)
	h.frame()
	r := ui.DebugRects()["gani.canvas"]
	h.click(r[0]+(r[2]-r[0])*3/4, r[1]+(r[3]-r[1])/4)
	h.frame()
	if gv.dir != 1 {
		t.Fatalf("quadrant direction %d", gv.dir)
	}
	renderTo(t, a, "gani-split")
}
