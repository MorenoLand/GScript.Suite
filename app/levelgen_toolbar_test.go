package app

import (
	"image"
	"testing"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestLevelGenToolbarMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.openUtility(KindLevelGen, "Level Generator")
	renderToSize(t, a, "levelgen-toolbar", 960, 700)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	root := get("levelgen.root")
	w := get("levelgen:lgW")
	if w.Min != image.Pt(root.Min.X+70, root.Min.Y+8) || w.Dx() != 48 || w.Dy() != 20 {
		t.Fatalf("width spin %v root %v", w, root)
	}
	up := get("levelgen:lgWUp")
	dn := get("levelgen:lgWDown")
	if up.Min != image.Pt(root.Min.X+104, root.Min.Y+8) || up.Dx() != 14 || up.Dy() != 10 || dn.Min.Y != root.Min.Y+18 {
		t.Fatalf("width arrows up %v down %v", up, dn)
	}
	h := get("levelgen:lgH")
	if h.Min.X != root.Min.X+138 || h.Dx() != 48 {
		t.Fatalf("height spin %v", h)
	}
	buttons := []struct {
		id string
		x  int
	}{{"lgNew", 195}, {"lgExample", 274}, {"lgLoad", 349}, {"lgSave", 441}, {"lgGenerate", 534}, {"lgGrid", 651}, {"lgInfo", 704}}
	y := root.Min.Y + 6
	for _, b := range buttons {
		got := get("levelgen:" + b.id)
		if got.Min != image.Pt(root.Min.X+b.x, y) || got.Dy() != 24 {
			t.Fatalf("%s %v want x %d y %d", b.id, got, root.Min.X+b.x, y)
		}
	}
	levels := get("levelgen:levels")
	if levels.Min != image.Pt(root.Min.X+772, y) || levels.Dx() != 73 {
		t.Fatalf("levels %v", levels)
	}
	zout, zin := get("levelgen:lgZoomOut"), get("levelgen:lgZoomIn")
	if zout.Min != image.Pt(root.Min.X+851, y) || zout.Dx() != 63 {
		t.Fatalf("zoom out %v", zout)
	}
	if zin.Min != image.Pt(root.Min.X+920, y) || zin.Dx() != 64 {
		t.Fatalf("zoom in %v", zin)
	}
	pal := get("levelgen.palette")
	if pal.Min.Y != root.Min.Y+47 || pal.Dy() != 41 {
		t.Fatalf("palette row %v", pal)
	}
	sw0 := get("lgpal:0")
	if sw0.Min != image.Pt(root.Min.X+62, root.Min.Y+55) || sw0.Dx() != 28 || sw0.Dy() != 24 {
		t.Fatalf("first swatch %v", sw0)
	}
	sw11 := get("lgpal:11")
	if sw11.Min.X != root.Min.X+414 || sw11.Max.Y != root.Min.Y+79 {
		t.Fatalf("last swatch %v", sw11)
	}
	cv := get("levelgen.canvas")
	if cv.Min.Y != root.Min.Y+88 {
		t.Fatalf("canvas %v", cv)
	}
	grid := get("levelgen.grid")
	if grid.Min != image.Pt(cv.Min.X+20, cv.Min.Y+20) {
		t.Fatalf("grid %v canvas %v", grid, cv)
	}
}
