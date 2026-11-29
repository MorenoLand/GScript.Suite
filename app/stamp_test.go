package app

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestTileStampFloatsAndSnaps(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	ed := a.activeLevel()
	a.tilesetZoom, a.tilesetScroll, a.tilesetHScroll = 1, 0, 0
	h.frame()
	if _, ok := ui.DebugRects()["canvasTerrain"]; ok {
		t.Fatal("terrain control shown without terrain")
	}
	v := ui.DebugRects()["tileset.palette"]
	arm := func() {
		h.now = h.now.Add(time.Second)
		h.dragButton(v[0]+2*16+8, v[1]+2*16+8, v[0]+4*16+8, v[1]+3*16+8, pointer.ButtonPrimary)
		if !a.stampArmed || a.paletteSel.Dx() != 3 || a.paletteSel.Dy() != 2 {
			t.Fatalf("arm %v %v", a.stampArmed, a.paletteSel)
		}
	}
	tile := 16 * max(1, ed.Zoom)
	at := func(x, y int) image.Point { return a.canvasRect.Min.Add(image.Pt(ed.PanX+x*tile+3, ed.PanY+y*tile+5)) }
	drag := func(p, q image.Point) {
		h.now = h.now.Add(time.Second)
		h.dragButton(p.X, p.Y, q.X, q.Y, pointer.ButtonPrimary)
		h.frame()
	}
	ed.Tool = level.ToolSelect
	arm()
	cols := ed.Tileset.Bounds().Dx() / 16
	sx, sy := (a.canvasRect.Dx()/2-ed.PanX)/tile, (a.canvasRect.Dy()/2-ed.PanY)/tile
	before := ed.Level.GetTile(ed.Layer, sx, sy)
	h.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(at(sx, sy).X), float32(at(sx, sy).Y))})
	h.frame()
	h.frame()
	renderTo(t, a, "stamp-preview")
	drag(at(sx, sy), at(sx, sy))
	if a.floatEd != ed || a.stampArmed || ed.Dirty || a.selection.X1 != sx || a.selection.Y1 != sy || a.selection.X2 != sx+2 || a.selection.Y2 != sy+1 {
		t.Fatalf("float %v armed %v dirty %v sel %+v", a.floatEd == ed, a.stampArmed, ed.Dirty, a.selection)
	}
	drag(at(sx+1, sy), at(sx+5, sy+2))
	if a.floatEd != ed || ed.Dirty || a.selection.X1 != sx+4 || a.selection.Y1 != sy+2 {
		t.Fatalf("move dirty %v sel %+v", ed.Dirty, a.selection)
	}
	renderTo(t, a, "stamp-floating")
	drag(at(sx-3, sy-3), at(sx-3, sy-3))
	if a.floatEd != nil || !ed.Dirty || ed.Level.GetTile(ed.Layer, sx+6, sy+3) != ed.Selected+2+cols || ed.Level.GetTile(ed.Layer, sx, sy) != before {
		t.Fatalf("commit float %v tile %d", a.floatEd != nil, ed.Level.GetTile(ed.Layer, sx+6, sy+3))
	}
	arm()
	ed.Tool = level.ToolDraw
	drag(at(sx-6, sy+6), at(sx+6, sy+6))
	if !a.stampArmed || a.floatEd != nil || ed.Level.GetTile(ed.Layer, sx-6, sy+6) != ed.Selected || ed.Level.GetTile(ed.Layer, sx+6, sy+6) != ed.Selected {
		t.Fatalf("drag stamp armed %v", a.stampArmed)
	}
	ed.TilesetType = 5
	h.frame()
	if _, ok := ui.DebugRects()["canvasTerrain"]; !ok {
		t.Fatal("terrain control missing for type 5")
	}
	renderTo(t, a, "stamp-terrain")
}
