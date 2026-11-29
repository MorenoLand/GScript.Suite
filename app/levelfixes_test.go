package app

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestObjectDragSnapAndDoubleClick(t *testing.T) {
	a := New(nil)
	ed := a.activeLevel()
	ed.Level.Objects = append(ed.Level.Objects, levelfmt.Object{Type: levelfmt.ObjLink, X: 30, Y: 30, Width: 2, Height: 2, NextLevel: "a.nw"})
	h := newSmokeHarness(t, a)
	r := objectScreenRect(ed, ed.Level.Objects[0], a.canvasRect, ed.Zoom)
	p := r.Min.Add(image.Pt(r.Dx()/2, r.Dy()/2))
	at := func(kind pointer.Kind, q image.Point, buttons pointer.Buttons) {
		h.r.Queue(pointer.Event{Kind: kind, Position: f32.Pt(float32(q.X), float32(q.Y)), Buttons: buttons})
		h.frame()
	}
	at(pointer.Move, p, 0)
	at(pointer.Press, p, pointer.ButtonPrimary)
	at(pointer.Move, p.Add(image.Pt(2, 1)), pointer.ButtonPrimary)
	at(pointer.Release, p.Add(image.Pt(2, 1)), 0)
	if o := ed.Level.Objects[0]; o.X != 30 || o.Y != 30 || ed.Dirty {
		t.Fatalf("click moved object to %v,%v", o.X, o.Y)
	}
	h.now = h.now.Add(time.Second)
	ed.Snap = true
	q := p.Add(image.Pt(16*ed.Zoom*3+7, 5))
	at(pointer.Press, p, pointer.ButtonPrimary)
	at(pointer.Move, q, pointer.ButtonPrimary)
	at(pointer.Release, q, 0)
	if o := ed.Level.Objects[0]; o.X != float64(int(o.X)) || o.Y != float64(int(o.Y)) || o.X < 32 {
		t.Fatalf("snap drag %v,%v", o.X, o.Y)
	}
	r = objectScreenRect(ed, ed.Level.Objects[0], a.canvasRect, ed.Zoom)
	p = r.Min.Add(image.Pt(r.Dx()/2, r.Dy()/2))
	h.now = h.now.Add(time.Second)
	h.click(p.X, p.Y)
	h.click(p.X, p.Y)
	h.frame()
	if !a.showObject || a.objIndex != 0 {
		t.Fatalf("link editor %v index %d", a.showObject, a.objIndex)
	}
}

func TestPaletteReselectAndTooltipPosition(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	a.tilesetZoom, a.tilesetScroll, a.tilesetHScroll = 1, 0, 0
	h.frame()
	v := ui.DebugRects()["tileset.palette"]
	at := func(col, row int) (int, int) { return v[0] + col*16 + 8, v[1] + row*16 + 8 }
	drag := func(c0, r0, c1, r1 int) {
		x0, y0 := at(c0, r0)
		x1, y1 := at(c1, r1)
		h.now = h.now.Add(time.Second)
		h.dragButton(x0, y0, x1, y1, pointer.ButtonPrimary)
	}
	drag(1, 1, 4, 4)
	drag(2, 2, 6, 3)
	if a.paletteSel != image.Rect(2, 2, 7, 4) || !a.stampArmed {
		t.Fatalf("reselect %v armed %v", a.paletteSel, a.stampArmed)
	}
	x, y := at(3, 2)
	c := a.canvasRect.Min.Add(image.Pt(200, 200))
	h.now = h.now.Add(time.Second)
	h.dragButton(x, y, c.X, c.Y, pointer.ButtonPrimary)
	if ed := a.activeLevel(); a.paletteSel != image.Rect(2, 2, 7, 4) || !ed.Dirty || ed.BrushW != 5 || ed.BrushH != 2 {
		t.Fatalf("pull out %v dirty %v brush %dx%d", a.paletteSel, ed.Dirty, ed.BrushW, ed.BrushH)
	}
	r := ui.DebugRects()["titlebar:tbReference"]
	p := image.Pt((r[0]+r[2])/2, (r[1]+r[3])/2)
	h.r.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Pt(float32(p.X), float32(p.Y))})
	h.frame()
	h.frame()
	if tip, ok := ui.DebugRects()["tooltip"]; !ok || tip[0] > p.X+40 || tip[2] < p.X-40 || tip[1] > p.Y+40 {
		t.Fatalf("tooltip %v pointer %v", tip, p)
	}
}

func TestScreenshotDialogAndPanels(t *testing.T) {
	a := New(nil)
	a.exportScreenshot()
	renderTo(t, a, "screenshot-dialog")
	if _, ok := ui.DebugRects()["screenshot.dialog"]; !ok || !a.shot.npcs || a.shot.links {
		t.Fatalf("dialog %+v", a.shot)
	}
	a.shot.open = false
	for tab, name := range map[int]string{2: "builtin-panel", 3: "layers-panel"} {
		a.rightTab = tab
		renderTo(t, a, name)
	}
}
