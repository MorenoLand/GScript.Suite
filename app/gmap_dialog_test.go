package app

import (
	"image"
	"testing"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestGmapDialogMatchesLiveDOM(t *testing.T) {
	a := New(nil)
	a.showGmap = true
	renderToSize(t, a, "gmap-dialog", 960, 700)
	r := ui.DebugRects()
	get := func(name string) image.Rectangle {
		v, ok := r[name]
		if !ok {
			t.Fatalf("%s not marked", name)
		}
		return image.Rect(v[0], v[1], v[2], v[3])
	}
	dlg := get("gmap.dialog")
	if dlg.Dx() != 420 || dlg.Dy() != 366 {
		t.Fatalf("dialog %v", dlg)
	}
	title := get("gmap.title")
	if title.Min != dlg.Min.Add(image.Pt(1, 1)) || title.Dy() != 34 || title.Max.X != dlg.Max.X-1 {
		t.Fatalf("title %v dialog %v", title, dlg)
	}
	bx, by := dlg.Min.X+15, dlg.Min.Y+49
	prefix, tileset := get("gmPrefix"), get("gmTileset")
	if prefix.Min != image.Pt(bx, by+21) || prefix.Dx() != 252 || prefix.Dy() != 22 {
		t.Fatalf("prefix %v", prefix)
	}
	if tileset.Min != image.Pt(bx+264, by+21) || tileset.Dx() != 120 {
		t.Fatalf("tileset %v", tileset)
	}
	for i, id := range []string{"gmW", "gmH", "gmCX", "gmCY"} {
		got := get(id)
		if got.Min != image.Pt(bx+i*100, by+74) || got.Dx() != 80 || got.Dy() != 22 {
			t.Fatalf("%s %v", id, got)
		}
	}
	links, terrain := get("gmLinks"), get("gmTerrain")
	if links.Min != image.Pt(bx, by+106) || terrain.Min != image.Pt(bx+120, by+106) || links.Dy() != 18 {
		t.Fatalf("check rows links %v terrain %v", links, terrain)
	}
	tpl := get("gmTemplate")
	if tpl.Min != image.Pt(bx, by+183) || tpl.Dx() != 242 || tpl.Dy() != 22 {
		t.Fatalf("template %v", tpl)
	}
	gen, closeR := get("gmGenerate"), get("gmCancel")
	if gen.Min != image.Pt(bx+237, dlg.Min.Y+329) || gen.Dx() != 83 || gen.Dy() != 22 {
		t.Fatalf("generate %v", gen)
	}
	if closeR.Min != image.Pt(bx+328, dlg.Min.Y+329) || closeR.Dx() != 62 {
		t.Fatalf("close %v", closeR)
	}
	h := newSmokeHarness(t, a)
	h.frame()
	h.frame()
	r = ui.DebugRects()
	before := get("gmap.title")
	at := before.Min.Add(image.Pt(100, 17))
	h.dragButton(at.X, at.Y, at.X+60, at.Y+40, pointer.ButtonPrimary)
	h.frame()
	h.frame()
	r = ui.DebugRects()
	if moved := get("gmap.title").Min.Sub(before.Min); moved != image.Pt(60, 40) {
		t.Fatalf("dialog moved %v", moved)
	}
}
