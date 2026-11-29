package app

import (
	"testing"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

func TestLevelDragAndRightDuplicate(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	h.frame()
	ed := a.activeLevel()
	ed.Tool = level.ToolSelect
	ed.AddObject(levelfmt.Object{Type: levelfmt.ObjNPC, X: 25, Y: 28, Code: "join marker;"})
	h.frame()
	at := func(tx, ty int) (int, int) {
		p := objectScreenRect(ed, levelfmt.Object{Type: levelfmt.ObjSign, X: float64(tx), Y: float64(ty)}, a.canvasRect, ed.Zoom).Min
		return p.X + 4, p.Y + 4
	}
	x0, y0 := at(25, 28)
	x1, y1 := at(32, 33)
	h.dragButton(x0, y0, x1, y1, pointer.ButtonPrimary)
	h.frame()
	if o := ed.Level.Objects[0]; o.X != 32 || o.Y != 33 || !a.selectedObjects[0] || a.selection.Active {
		t.Fatalf("drag %v,%v selected %v selection %v", o.X, o.Y, a.selectedObjects, a.selection)
	}
	h.dragButton(x1, y1, x1, y1, pointer.ButtonSecondary)
	if a.pendingBuiltin != "clone" || len(ed.Level.Objects) != 1 {
		t.Fatalf("clone not armed %q", a.pendingBuiltin)
	}
	x2, y2 := at(38, 28)
	h.click(x2, y2)
	h.frame()
	if len(ed.Level.Objects) != 2 || ed.Level.Objects[1].Code != "join marker;" || ed.Level.Objects[1].X != 38 {
		t.Fatalf("copy %+v", ed.Level.Objects)
	}
	ed.Level.SetTile(ed.Layer, 24, 38, 77)
	a.selection = level.Selection{Active: true, X1: 24, Y1: 38, X2: 24, Y2: 38}
	sx, sy := at(24, 38)
	dx, dy := at(29, 39)
	h.dragButton(sx, sy, dx, dy, pointer.ButtonSecondary)
	h.frame()
	a.commitFloatingStamp()
	if ed.Level.GetTile(ed.Layer, 24, 38) != 77 || ed.Level.GetTile(ed.Layer, 29, 39) != 77 {
		t.Fatalf("tiles %d %d", ed.Level.GetTile(ed.Layer, 24, 38), ed.Level.GetTile(ed.Layer, 29, 39))
	}
	ed.Tool = level.ToolDraw
	h.frame()
	h.dragButton(sx, sy, sx, sy, pointer.ButtonSecondary)
	if ed.Primary != 77 || ed.Level.GetTile(ed.Layer, 24, 38) != 77 {
		t.Fatalf("pick %d tile %d", ed.Primary, ed.Level.GetTile(ed.Layer, 24, 38))
	}
}
