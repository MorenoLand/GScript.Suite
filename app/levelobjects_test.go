package app

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestLevelObjectBounds(t *testing.T) {
	for kind, size := range []image.Point{{44, 66}, {44, 66}, {44, 64}, {44, 50}, {52, 66}, {24, 26}, {32, 34}, {44, 66}, {44, 65}, {44, 56}} {
		_, src, ok := level.Baddy(kind)
		if !ok || src.Dx() != size.X || kind != 7 && src.Dy() != size.Y {
			t.Fatalf("baddy %d %v %v", kind, src, ok)
		}
	}
	if _, src, ok := level.Opponent(level.OpponentCharacter); !ok || src.Size() != image.Pt(32, 44) {
		t.Fatalf("character %v %v", src, ok)
	}
	for _, c := range []struct {
		o    levelfmt.Object
		want image.Point
	}{
		{levelfmt.Object{Type: levelfmt.ObjSign}, image.Pt(32, 16)},
		{levelfmt.Object{Type: levelfmt.ObjLink, Width: 5, Height: 1}, image.Pt(80, 16)},
		{levelfmt.Object{Type: levelfmt.ObjChest}, image.Pt(32, 32)},
		{levelfmt.Object{Type: levelfmt.ObjNPC}, image.Pt(48, 48)},
	} {
		if got := objectPixelBounds(c.o).Size(); got != c.want {
			t.Fatalf("%v bounds %v want %v", c.o.Type, got, c.want)
		}
	}
	character := objectPixelBounds(levelfmt.Object{Type: levelfmt.ObjNPC, Code: characterScript})
	if character.Dx() < 32 || character.Dy() < 40 {
		t.Fatalf("character bounds %v", character)
	}
}

func TestPaletteSelectionPullOutAndZoom(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	ed := a.activeLevel()
	a.tilesetZoom, a.tilesetScroll, a.tilesetHScroll = 1, 0, 0
	h.frame()
	v := ui.DebugRects()["tileset.palette"]
	x, y := v[0]+2*16+8, v[1]+2*16+8
	h.dragButton(x, y, x+16, y+16, pointer.ButtonPrimary)
	canvas := a.canvasRect
	h.dragButton(canvas.Min.X+200, canvas.Min.Y+200, canvas.Min.X+200, canvas.Min.Y+200, pointer.ButtonPrimary)
	if a.stampArmed || ed.BrushW != 2 || ed.BrushH != 2 {
		t.Fatalf("first placement armed %v brush %dx%d", a.stampArmed, ed.BrushW, ed.BrushH)
	}
	h.dragButton(x, y, x, y, pointer.ButtonPrimary)
	if !a.stampArmed || ed.BrushW != 2 || ed.BrushH != 2 {
		t.Fatalf("selection click armed %v brush %dx%d", a.stampArmed, ed.BrushW, ed.BrushH)
	}
	for _, want := range []float64{2, 3, 4, 6, 8, 8} {
		a.stepTilesetZoom(-1)
		if a.tilesetZoom != want {
			t.Fatalf("zoom in %v want %v", a.tilesetZoom, want)
		}
	}
	a.tilesetZoom = 2.5
	if a.stepTilesetZoom(1); a.tilesetZoom != 2 {
		t.Fatalf("zoom out %v want 2", a.tilesetZoom)
	}
	h.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(float32(x), float32(y)), Scroll: f32.Pt(0, 100), Modifiers: key.ModShift})
	h.frame()
	if a.tilesetScroll != 100 {
		t.Fatalf("shift wheel scroll %d", a.tilesetScroll)
	}
}

func TestBuiltInClickPlaces(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	ed := a.activeLevel()
	a.rightTab = 2
	h.frame()
	h.frame()
	g := ui.DebugRects()["builtin.group"]
	before := len(ed.Level.Objects)
	h.dragButton(g[0]+175, g[1]+240, g[0]+175, g[1]+240, pointer.ButtonPrimary)
	if a.pendingBuiltin != "placeLink" {
		t.Fatalf("pending %q status %q", a.pendingBuiltin, a.status)
	}
	canvas := a.canvasRect
	h.dragButton(canvas.Min.X+200, canvas.Min.Y+200, canvas.Min.X+200, canvas.Min.Y+200, pointer.ButtonPrimary)
	if len(ed.Level.Objects) != before+1 || ed.Level.Objects[before].Type != levelfmt.ObjLink || ed.Level.Objects[before].Width != 2 || !a.showObject || a.pendingBuiltin != "" {
		t.Fatalf("objects %d dialog %v pending %q", len(ed.Level.Objects)-before, a.showObject, a.pendingBuiltin)
	}
}

func TestLevelObjectsRender(t *testing.T) {
	a := New(nil)
	ed := a.activeLevel()
	for i, id := range []string{"placeBaddy", "placeNPC", "placeCharacter", "placeChest", "placeSign", "placeLink"} {
		o, ok := a.pendingObject(id, 1+i%3*6, 3+i/3*7)
		if !ok {
			t.Fatalf("pending %s", id)
		}
		ed.AddObject(o)
	}
	ed.PanX, ed.PanY, ed.Zoom, ed.CenterPending = 0, 0, 2, false
	a.rightTab, a.selectedObject, a.selectedObjects = 2, 5, map[int]bool{5: true, 2: true}
	renderTo(t, a, "level-objects")
}
