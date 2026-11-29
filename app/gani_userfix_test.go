package app

import (
	"testing"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/assets"
	"github.com/MorenoLand/GScript.Suite2/gani"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestSingleDirectionDeadGani(t *testing.T) {
	data, err := assets.Read("ganis/dead.gani")
	if err != nil {
		t.Fatal(err)
	}
	a := New(nil)
	if err := a.openGani("dead.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	an, gv, _ := a.activeGani()
	if an == nil || !an.SingleDir {
		t.Fatalf("dead.gani single=%v", an != nil && an.SingleDir)
	}
	if gv.dir != 0 {
		t.Fatalf("single-direction view dir %d want 0", gv.dir)
	}
	img := gani.RenderImage(an, 0, ganiEffectiveDir(an, gv.dir), 1)
	if b := img.Bounds(); b.Empty() || b.Dx() < 2 || b.Dy() < 2 {
		t.Fatalf("dead.gani frame 0 rendered empty: %v", b)
	}
	renderToSize(t, a, "gani-dead", 1000, 700)
}

func TestGaniCanvasPans(t *testing.T) {
	a := New(nil)
	data, err := assets.Read("ganis/walk.gani")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.openGani("walk.gani", data, ""); err != nil {
		t.Fatal(err)
	}
	_, gv, _ := a.activeGani()
	h := newSmokeHarness(t, a)
	h.frame()
	v, ok := ui.DebugRects()["gani.canvas"]
	if !ok {
		t.Fatal("gani canvas not marked")
	}
	gv.panX, gv.panY = 0, 0
	cx, cy := (v[0]+v[2])/2, (v[1]+v[3])/2
	h.dragButton(cx, cy, cx-40, cy-30, pointer.ButtonSecondary)
	if gv.panX != -40 || gv.panY != -30 {
		t.Fatalf("gani pan %d,%d want -40,-30", gv.panX, gv.panY)
	}
	h.dragButton(cx, cy, cx+20, cy+10, pointer.ButtonTertiary)
	if gv.panX != -20 || gv.panY != -20 {
		t.Fatalf("gani tertiary pan %d,%d want -20,-20", gv.panX, gv.panY)
	}
}

func TestSecondaryTileSwap(t *testing.T) {
	a := New(nil)
	ed := a.activeLevel()
	ed.Primary, ed.Secondary = 5, 9
	a.swapSelectedTiles(ed)
	if ed.Primary != 9 || ed.Secondary != 5 || ed.Selected != 9 {
		t.Fatalf("swap %d/%d selected %d", ed.Primary, ed.Secondary, ed.Selected)
	}
	a.swapSelectedTiles(ed)
	if ed.Primary != 5 || ed.Secondary != 9 || ed.Selected != 5 {
		t.Fatalf("swap back %d/%d selected %d", ed.Primary, ed.Secondary, ed.Selected)
	}
}
