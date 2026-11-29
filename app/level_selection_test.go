package app

import (
	"image"
	"testing"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestLevelSelectionClearsOnOutsideClick(t *testing.T) {
	a := New(nil)
	ed := level.New()
	ed.CenterView(900, 620)
	a.addLevelTab(ed)
	h := newSmokeHarness(t, a)
	ed.Tool = level.ToolSelect
	h.frame()
	v, ok := ui.DebugRects()["canvas"]
	if !ok {
		t.Fatal("level canvas not marked")
	}
	canvas := image.Rect(v[0], v[1], v[2], v[3])
	cx, cy := canvas.Min.X+canvas.Dx()/2, canvas.Min.Y+canvas.Dy()/2
	z := max(1, ed.Zoom)
	h.dragButton(cx, cy, cx+3*16*z, cy+2*16*z, pointer.ButtonPrimary)
	if !a.selection.Active {
		t.Fatal("drag selection inactive")
	}
	h.click(cx+8*16*z, cy+8*16*z)
	if a.selection.Active {
		t.Fatalf("click outside kept the old selection %v", a.selection)
	}
	renderToSize(t, a, "level-selection-outside-click", 1000, 700)
	h.dragButton(cx+8*16*z, cy+8*16*z, cx+10*16*z, cy+9*16*z, pointer.ButtonPrimary)
	x1, y1, x2, y2 := a.selection.Normalized()
	nx1, ny1, ok1 := ed.SelectedTileCoords(cx+8*16*z-canvas.Min.X, cy+8*16*z-canvas.Min.Y)
	nx2, ny2, ok2 := ed.SelectedTileCoords(cx+10*16*z-canvas.Min.X, cy+9*16*z-canvas.Min.Y)
	if !ok1 || !ok2 || x1 != min(nx1, nx2) || y1 != min(ny1, ny2) || x2 != max(nx1, nx2) || y2 != max(ny1, ny2) {
		t.Fatalf("new selection %d,%d..%d,%d want %d,%d..%d,%d", x1, y1, x2, y2, min(nx1, nx2), min(ny1, ny2), max(nx1, nx2), max(ny1, ny2))
	}
}

func TestSelectionMoveUsesPrimaryTile(t *testing.T) {
	a := New(nil)
	ed := level.New()
	a.addLevelTab(ed)
	ed.Primary, ed.Selected = 9, 3
	for y := 2; y <= 5; y++ {
		for x := 2; x <= 5; x++ {
			ed.Level.SetTile(ed.Layer, x, y, 5)
		}
	}
	a.selection = level.Selection{Active: true, X1: 2, Y1: 2, X2: 5, Y2: 5}
	a.captureMoveTiles(ed)
	a.moveSelX1, a.moveSelY1, a.moveSelX2, a.moveSelY2 = 2, 2, 5, 5
	a.selection = level.Selection{Active: true, X1: 10, Y1: 9, X2: 13, Y2: 12}
	a.finalizeSelectionMove(ed)
	for y := 2; y <= 5; y++ {
		for x := 2; x <= 5; x++ {
			if got := ed.Level.GetTile(ed.Layer, x, y); got != 9 {
				t.Fatalf("backfill at %d,%d = %d want primary 9", x, y, got)
			}
		}
	}
	for y := 9; y <= 12; y++ {
		for x := 10; x <= 13; x++ {
			if got := ed.Level.GetTile(ed.Layer, x, y); got != 5 {
				t.Fatalf("moved tile at %d,%d = %d want 5", x, y, got)
			}
		}
	}
}

func TestPaletteSingleClickKeepsPrimary(t *testing.T) {
	a := New(nil)
	h := newSmokeHarness(t, a)
	ed := a.activeLevel()
	ed.Primary, ed.Selected = 3, 3
	a.tilesetZoom = 1
	a.tilesetScroll, a.tilesetHScroll = 0, 0
	h.frame()
	v, ok := ui.DebugRects()["tileset.palette"]
	if !ok {
		t.Fatal("tileset palette not marked")
	}
	cols := max(1, ed.Tileset.Bounds().Dx()/16)
	x, y := v[0]+2*16+8, v[1]+1*16+8
	h.dragButton(x, y, x, y, pointer.ButtonPrimary)
	if ed.Primary != 3 {
		t.Fatalf("single click changed primary to %d", ed.Primary)
	}
	if ed.Selected != 1*cols+2 {
		t.Fatalf("single click paint tile %d want %d", ed.Selected, 1*cols+2)
	}
	h.dragButton(x, y, x, y, pointer.ButtonPrimary)
	h.dragButton(x, y, x, y, pointer.ButtonPrimary)
	if ed.Primary != 1*cols+2 {
		t.Fatalf("double click primary %d want %d", ed.Primary, 1*cols+2)
	}
}
