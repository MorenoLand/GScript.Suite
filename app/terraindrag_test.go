package app

import (
	"image"
	"testing"

	"gioui.org/io/pointer"

	"github.com/MorenoLand/GScript.Suite2/level"
	"github.com/MorenoLand/GScript.Suite2/levelfmt"
)

func TestTerrainControlDrag(t *testing.T) {
	text := "GRMAP001\nWIDTH 2\nHEIGHT 2\nGENSEED 5\nGENHEIGHT 3\nGENCHAOS 0.5\nLEVELNAMES\n\"a.nw\",\"b.nw\",\n\"c.nw\",\"d.nw\",\nLEVELNAMESEND\n"
	ed, err := level.NewGMap([]byte(text), "t.gmap", func(level.GMapCell) *levelfmt.Level { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if ed.Terrain() == nil {
		t.Skipf("terrain %v %v", ed.GMap.HasTerrain, ed.GMap.Ready())
	}
	a := New(nil)
	a.addLevelTab(ed)
	h := newSmokeHarness(t, a)
	h.frame()
	ed.Tool, ed.Zoom, ed.CenterPending, ed.PanX, ed.PanY = level.ToolTerrain, 2, false, 40, 160
	h.frame()
	before := ed.GMap.Sample(8, 8)
	at := a.canvasRect.Min.Add(image.Pt(40+8*32, 160+int((8-max(0, before))*32)))
	h.dragButton(at.X, at.Y, at.X, at.Y-64, pointer.ButtonPrimary)
	h.frame()
	if after := ed.GMap.Sample(8, 8); after < before+1.9 || after > before+2.1 {
		t.Fatalf("height %v to %v", before, after)
	}
	ed.Undo()
	if ed.GMap.Sample(8, 8) != before {
		t.Fatal("undo kept the height")
	}
	ed.Tool, ed.Layer = level.ToolSelect, 0
	a.selection = level.Selection{Active: true, X1: 1, Y1: 1, X2: 2, Y2: 2}
	a.deleteSelection()
	if len(ed.Holes) != 4 {
		t.Fatalf("holes %d", len(ed.Holes))
	}
	h.frame()
	ed.Tool = level.ToolTerrain
	h.frame()
	renderTo(t, a, "terrain")
}
