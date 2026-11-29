package app

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/levelfmt"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestLevelObjectClipboard(t *testing.T) {
	a := New(nil)
	ed := a.activeLevel()
	if ed == nil {
		t.Fatal("no level")
	}
	ed.Level.AddObject(levelfmt.Object{Type: "npc", X: 5, Y: 5})
	ed.Level.AddObject(levelfmt.Object{Type: "sign", X: 8, Y: 5})
	a.selectedObjects = map[int]bool{0: true, 1: true}
	a.selectedObject = 0
	a.copySelection(false)
	if len(a.objClipboard) != 2 || a.objClipOX != 5 || a.objClipOY != 5 {
		t.Fatalf("clipboard %d origin %v,%v", len(a.objClipboard), a.objClipOX, a.objClipOY)
	}
	a.hoverTileX, a.hoverTileY = 10, 10
	a.pasteSelection()
	if len(ed.Level.Objects) != 4 {
		t.Fatalf("objects after paste %d", len(ed.Level.Objects))
	}
	if ed.Level.Objects[2].X != 10 || ed.Level.Objects[2].Y != 10 || ed.Level.Objects[3].X != 13 || ed.Level.Objects[3].Y != 10 {
		t.Fatalf("pasted %v,%v %v,%v", ed.Level.Objects[2].X, ed.Level.Objects[2].Y, ed.Level.Objects[3].X, ed.Level.Objects[3].Y)
	}
	a.selectedObjects = map[int]bool{2: true, 3: true}
	a.selectedObject = 2
	a.copySelection(true)
	if len(ed.Level.Objects) != 2 {
		t.Fatalf("objects after cut %d", len(ed.Level.Objects))
	}
	a.selectedObjects = map[int]bool{0: true}
	a.selectedObject = 0
	a.deleteSelection()
	if len(ed.Level.Objects) != 1 {
		t.Fatalf("objects after delete %d", len(ed.Level.Objects))
	}
}

func TestLevelObjectSelectionColors(t *testing.T) {
	a := New(nil)
	ed := a.activeLevel()
	if ed == nil {
		t.Fatal("no level")
	}
	ed.PanX, ed.PanY = 80, 80
	ed.CenterPending = false
	ed.Level.AddObject(levelfmt.Object{Type: "npc", X: 5, Y: 5})
	ed.Level.AddObject(levelfmt.Object{Type: "sign", X: 8, Y: 5})
	if len(ed.Level.Objects) < 2 {
		t.Fatalf("objects %d", len(ed.Level.Objects))
	}
	h := newSmokeHarness(t, a)
	v, _ := ui.DebugRects()["canvas"]
	canvas := image.Rect(v[0], v[1], v[2], v[3])
	z := max(1, ed.Zoom)
	at := func(tx, ty int) f32.Point {
		return f32.Pt(float32(canvas.Min.X+ed.PanX+tx*16*z+8*z), float32(canvas.Min.Y+ed.PanY+ty*16*z+8*z))
	}
	h.click(int(at(5, 5).X), int(at(5, 5).Y))
	if len(a.selectedObjects) != 1 {
		t.Fatalf("first selection %v", a.selectedObjects)
	}
	p := at(8, 5)
	h.r.Queue(pointer.Event{Kind: pointer.Move, Position: p},
		pointer.Event{Kind: pointer.Press, Position: p, Buttons: pointer.ButtonPrimary, Modifiers: key.ModShift},
		pointer.Event{Kind: pointer.Release, Position: p, Buttons: pointer.ButtonPrimary, Modifiers: key.ModShift})
	h.frame()
	h.frame()
	if len(a.selectedObjects) != 2 {
		t.Fatalf("shift selection %v", a.selectedObjects)
	}
	start := at(5, 5)
	end := f32.Pt(start.X+2*16*float32(z), start.Y+1*16*float32(z))
	h.dragButton(int(start.X), int(start.Y), int(end.X), int(end.Y), pointer.ButtonPrimary)
	if ed.Level.Objects[0].X != 7 || ed.Level.Objects[0].Y != 6 {
		t.Fatalf("object0 %v,%v", ed.Level.Objects[0].X, ed.Level.Objects[0].Y)
	}
	if ed.Level.Objects[1].X != 10 || ed.Level.Objects[1].Y != 6 {
		t.Fatalf("object1 %v,%v", ed.Level.Objects[1].X, ed.Level.Objects[1].Y)
	}
	a.selectedObject = 0
	renderTo(t, a, "level-object-selection")
}
