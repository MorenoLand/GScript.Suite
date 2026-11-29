package app

import (
	"image"
	"testing"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/ui"
)

func TestLevelCanvasCursor(t *testing.T) {
	a := New(nil)
	ed := a.activeLevel()
	ed.Zoom = 1
	ed.PanX = 0
	ed.PanY = 0
	canvas := image.Rect(0, 0, 400, 400)
	ed.Tool = level.ToolDraw
	if got := a.levelCanvasCursor(ed, canvas, ui.ClickInfo{}); got != pointer.CursorDefault {
		t.Fatalf("draw cursor %v", got)
	}
	ed.Tool = level.ToolSelect
	a.selection = level.Selection{Active: true, X1: 2, Y1: 2, X2: 4, Y2: 4}
	if got := a.levelCanvasCursor(ed, canvas, ui.ClickInfo{Position: image.Pt(3*16+8, 3*16+8)}); got != pointer.CursorAllScroll {
		t.Fatalf("inside selection cursor %v", got)
	}
	if got := a.levelCanvasCursor(ed, canvas, ui.ClickInfo{Position: image.Pt(2*16, 2*16)}); got != pointer.CursorNorthWestSouthEastResize {
		t.Fatalf("nw handle cursor %v", got)
	}
	if got := a.levelCanvasCursor(ed, canvas, ui.ClickInfo{Position: image.Pt(300, 300)}); got != pointer.CursorDefault {
		t.Fatalf("empty select cursor %v", got)
	}
	a.panning = true
	if got := a.levelCanvasCursor(ed, canvas, ui.ClickInfo{}); got != pointer.CursorGrabbing {
		t.Fatalf("pan cursor %v", got)
	}
	a.panning = false
	a.linkPick = &linkPickState{drag: true}
	if got := a.levelCanvasCursor(ed, canvas, ui.ClickInfo{}); got != pointer.CursorCrosshair {
		t.Fatalf("link drag cursor %v", got)
	}
}
