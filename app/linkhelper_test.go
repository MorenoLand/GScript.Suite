package app

import (
	"image"
	"testing"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func linkHelperApp(t *testing.T) (*App, *level.Editor) {
	t.Helper()
	a := New(nil)
	ed := a.activeLevel()
	if ed == nil {
		t.Fatal("no level")
	}
	ed.Level.Objects = []levelfmt.Object{
		{Type: levelfmt.ObjLink, X: 5, Y: 5, Width: 2, Height: 2, NextLevel: "old.nw", NextX: "1", NextY: "2"},
		{Type: levelfmt.ObjLink, X: 10, Y: 10, Width: 1, Height: 1, NextLevel: "other.nw", NextX: "7", NextY: "8"},
	}
	a.objIndex = 0
	a.beginLinkHelper()
	if a.linkPick == nil || a.showObject {
		t.Fatal("link helper did not open")
	}
	return a, ed
}

func TestLinkHelperBannerAndConfirm(t *testing.T) {
	a, ed := linkHelperApp(t)
	renderToSize(t, a, "link-helper-banner", 1000, 700)
	r := ui.DebugRects()
	banner := rectOf(r, "linkBanner")
	if banner.Dx() != 1000 || banner.Dy() != 59 || banner.Max.Y != 700 {
		t.Fatalf("banner %v", banner)
	}
	play, cancel := rectOf(r, "link.banner.linkPlayMode"), rectOf(r, "link.banner.linkBannerCancel")
	if play.Dx() != 93 || play.Dy() != 37 || cancel.Dx() != 67 || cancel.Dy() != 22 || cancel.Max.X != 982 {
		t.Fatalf("play %v cancel %v", play, cancel)
	}
	canvas := rectOf(r, "canvas")
	tilePos := func(tx, ty int) image.Point {
		z := max(1, ed.Zoom)
		return image.Pt(ed.PanX+tx*16*z+8, ed.PanY+ty*16*z+8)
	}
	a.handleLinkPickCanvas(ed, canvas, ui.ClickInfo{Started: true, Button: pointer.ButtonPrimary, Position: tilePos(30, 30)})
	if a.linkPick == nil {
		t.Fatal("link pick cleared")
	}
	if !a.linkPick.drag || a.linkPick.sx != 30 || a.linkPick.sy != 30 {
		t.Fatalf("drag not started: drag=%v sx=%d sy=%d", a.linkPick.drag, a.linkPick.sx, a.linkPick.sy)
	}
	renderToSize(t, a, "link-helper-drag", 1000, 700)
	r = ui.DebugRects()
	dr := rectOf(r, "link.dragRect")
	z := max(1, ed.Zoom)
	t.Logf("drag rect=%v canvas=%v pan=%d,%d zoom=%d", dr, canvas, ed.PanX, ed.PanY, z)
	if dr.Dx() != 16*z || dr.Dy() != 16*z || dr.Min.X != canvas.Min.X+ed.PanX+30*16*z || dr.Min.Y != canvas.Min.Y+ed.PanY+30*16*z {
		t.Fatalf("drag rect %v canvas %v pan %v,%v", dr, canvas, ed.PanX, ed.PanY)
	}
	a.handleLinkPickCanvas(ed, canvas, ui.ClickInfo{Dragging: true, Released: true, Button: pointer.ButtonPrimary, Position: tilePos(32, 31)})
	if a.linkPick == nil {
		t.Fatal("link pick cleared after drag")
	}
	if !a.linkPick.confirm || a.linkPick.kind != linkNew || a.linkPick.sizeW != 3 || a.linkPick.sizeH != 2 || a.linkPick.nextLevel != ed.Name {
		t.Fatalf("confirm wrong: confirm=%v kind=%d size=%dx%d level=%q", a.linkPick.confirm, a.linkPick.kind, a.linkPick.sizeW, a.linkPick.sizeH, a.linkPick.nextLevel)
	}
	renderToSize(t, a, "link-helper-confirm", 1000, 700)
	r = ui.DebugRects()
	panel := rectOf(r, "linkConfirm")
	if panel.Dx() != 300 || panel.Dy() != 190 || panel.Max.Y != 646 {
		t.Fatalf("panel %v", panel)
	}
	if rectOf(r, "link.confirm.size").Empty() {
		t.Fatal("missing size row")
	}
	retry, cancel2, accept := rectOf(r, "link.confirm.Retry"), rectOf(r, "link.confirm.Cancel"), rectOf(r, "link.confirm.Accept")
	if retry.Dx() != 60 || cancel2.Dx() != 63 || accept.Dx() != 67 || accept.Max.X != panel.Max.X-16 {
		t.Fatalf("buttons retry %v cancel %v accept %v panel %v", retry, cancel2, accept, panel)
	}
	a.linkPick.nextLevel = "dest.nw"
	a.linkPick.nextX = "12"
	a.linkPick.nextY = "14"
	a.acceptLinkPick()
	if a.linkPick != nil || !a.showObject || a.objIndex != 0 {
		t.Fatalf("accept left open=%v showObject=%v idx=%d", a.linkPick != nil, a.showObject, a.objIndex)
	}
	o := ed.Level.Objects[0]
	if o.NextLevel != "dest.nw" || o.NextX != "12" || o.NextY != "14" || !ed.Dirty {
		t.Fatalf("accepted object %+v dirty %v", o, ed.Dirty)
	}
}

func TestLinkHelperExistingAndPin(t *testing.T) {
	a, ed := linkHelperApp(t)
	a.showObject = false
	canvas := image.Rect(200, 90, 1000, 660)
	z := max(1, ed.Zoom)
	pos := image.Pt(ed.PanX+5*16*z+8, ed.PanY+5*16*z+8)
	a.handleLinkPickCanvas(ed, canvas, ui.ClickInfo{Started: true, Button: pointer.ButtonPrimary, Position: pos})
	if a.linkPick == nil {
		t.Fatal("link pick cleared on existing link")
	}
	if !a.linkPick.confirm || a.linkPick.kind != linkExisting || a.linkPick.nextLevel != "old.nw" {
		t.Fatalf("existing hit confirm=%v kind=%d next=%q", a.linkPick.confirm, a.linkPick.kind, a.linkPick.nextLevel)
	}
	renderToSize(t, a, "link-helper-existing", 1000, 700)
	if p := rectOf(ui.DebugRects(), "linkConfirm"); p.Dy() != 166 {
		t.Fatalf("existing panel %v", p)
	}
	a.showLinkConfirm(linkPin, "house1.graal", "3", "4", 1, 1)
	renderToSize(t, a, "link-helper-pin", 1000, 700)
	r := ui.DebugRects()
	if p := rectOf(r, "linkConfirm"); p.Dy() != 166 {
		t.Fatalf("pin panel %v", p)
	}
	if !rectOf(r, "link.confirm.size").Empty() {
		t.Fatal("pin panel must not show size")
	}
}
